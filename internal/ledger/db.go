package ledger

import (
	"bytes"
	"encoding/json"
	"errors"
	"example.local/quay/internal/trade"
	bolt "go.etcd.io/bbolt"
	"os"
	"time"
)

var bucket = []byte("quay-v1")

type Ledger struct {
	db   *bolt.DB
	hook func() error
}
type state struct{ b *bolt.Bucket }

func (s state) Get(k string) ([]byte, error) { return s.b.Get([]byte(k)), nil }
func (s state) Put(k string, v []byte) error { return s.b.Put([]byte(k), v) }
func Open(path string) (*Ledger, error) {
	info, err := os.Stat(path)
	fresh := os.IsNotExist(err)
	if !fresh && (err != nil || info.Size() < 4096) {
		return nil, trade.ErrData
	}
	db, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 300 * time.Millisecond})
	if err != nil {
		return nil, err
	}
	if fresh {
		err = db.Update(func(tx *bolt.Tx) error { _, e := tx.CreateBucket(bucket); return e })
	} else {
		err = db.View(func(tx *bolt.Tx) error {
			if tx.Bucket(bucket) == nil {
				return trade.ErrData
			}
			var failures []error
			for e := range tx.Check() {
				failures = append(failures, e)
			}
			return errors.Join(failures...)
		})
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Ledger{db: db}, nil
}
func (l *Ledger) Close() error { return l.db.Close() }
func (l *Ledger) Do(actor string, c trade.Command) (trade.Entry, error) {
	var out trade.Entry
	err := l.db.Update(func(tx *bolt.Tx) error {
		var e error
		out, e = trade.Apply(state{tx.Bucket(bucket)}, actor, c)
		if e != nil {
			return e
		}
		if l.hook != nil {
			return l.hook()
		}
		return nil
	})
	if err != nil {
		return trade.Entry{}, err
	}
	return out, nil
}

type File struct {
	trade.Trade
	History []trade.Entry
}

func (l *Ledger) List() ([]File, error) {
	result := []File{}
	e := l.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		cur := b.Cursor()
		prefix := []byte("trade/")
		for k, v := cur.Seek(prefix); bytes.HasPrefix(k, prefix); k, v = cur.Next() {
			var f File
			if json.Unmarshal(v, &f.Trade) != nil || string(k) != "trade/"+f.ID || f.Version < 1 || f.Version > 9 {
				return trade.ErrData
			}
			f.History = make([]trade.Entry, 0, f.Version)
			for i := int64(1); i <= f.Version; i++ {
				var event trade.Entry
				if json.Unmarshal(b.Get([]byte("event/"+f.ID+"/"+string(rune('0'+i)))), &event) != nil || event.ID != f.ID || event.Version != i {
					return trade.ErrData
				}
				f.History = append(f.History, event)
			}
			if trade.CheckHistory(f.Trade, f.History) != nil || (f.Bill != "" && string(b.Get([]byte("bill/"+f.Bill))) != f.ID) {
				return trade.ErrData
			}
			result = append(result, f)
		}
		return nil
	})
	return result, e
}
