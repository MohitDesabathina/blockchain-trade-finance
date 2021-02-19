package ledger

import (
	"errors"
	"example.local/quay/internal/trade"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func location(t *testing.T) string {
	os.MkdirAll("../../.runtime", 0700)
	d, e := os.MkdirTemp("../../.runtime", "ledger-")
	if e != nil {
		t.Fatal(e)
	}
	p, e := filepath.Abs(d + "/test.db")
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func open(t *testing.T, p string) *Ledger {
	l, e := Open(p)
	if e != nil {
		t.Fatal(e)
	}
	return l
}
func prepare(t *testing.T, l *Ledger, id string) {
	for i, op := range []string{"open", "issue", "confirm"} {
		c := trade.Command{ID: id, Op: op, Token: fmt.Sprintf("request-%s-%d", id, i), Version: int64(i)}
		if i == 0 {
			c.Quantity = 40
			c.Amount = 5020
		}
		if _, e := l.Do([]string{"importer", "issuer", "adviser"}[i], c); e != nil {
			t.Fatal(e)
		}
	}
}
func TestRejectInconsistentHistory(t *testing.T) {
	l := open(t, location(t))
	defer l.Close()
	prepare(t, l, "LC-1")
	rows, e := l.List()
	if e != nil || len(rows) != 1 {
		t.Fatal(e)
	}
	events := rows[0].History
	events[1].Actor = "carrier"
	if trade.CheckHistory(rows[0].Trade, events) != trade.ErrData {
		t.Fatal("wrong issuer accepted")
	}
	events[1].Actor = "issuer"
	events[1].Amount++
	if trade.CheckHistory(rows[0].Trade, events) != trade.ErrData {
		t.Fatal("changed terms accepted")
	}
}

func TestBill(t *testing.T) {
	p := location(t)
	l := open(t, p)
	prepare(t, l, "LC-1")
	prepare(t, l, "LC-2")
	ship := func(id string) error {
		_, e := l.Do("carrier", trade.Command{ID: id, Token: "shipment-" + id, Op: "ship", Version: 3, Bill: "BL-ONE", Quantity: 39})
		return e
	}
	l.hook = func() error { return errors.New("interrupted") }
	if ship("LC-1") == nil {
		t.Fatal("partial commit")
	}
	l.hook = nil
	ch := make(chan error, 2)
	for _, id := range []string{"LC-1", "LC-2"} {
		go func() { ch <- ship(id) }()
	}
	a, b := <-ch, <-ch
	if !(a == nil && b == trade.ErrConflict || b == nil && a == trade.ErrConflict) {
		t.Fatal(a, b)
	}
	l.Close()
	l = open(t, p)
	defer l.Close()
	list, e := l.List()
	if e != nil || len(list) != 2 || len(list[0].History)+len(list[1].History) != 7 {
		t.Fatal(list, e)
	}
}
func TestRecovery(t *testing.T) {
	if path := os.Getenv("QUAY_CHILD"); path != "" {
		l, e := Open(path)
		if e != nil {
			os.Exit(20)
		}
		l.hook = func() error { os.Exit(21); return nil }
		prepare(t, l, "LC-2")
		os.Exit(22)
	}
	p := location(t)
	l := open(t, p)
	prepare(t, l, "LC-1")
	run := func(want int) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery$")
		cmd.Env = append(os.Environ(), "QUAY_CHILD="+p)
		if e := cmd.Run(); e == nil || cmd.ProcessState.ExitCode() != want {
			t.Fatal(e)
		}
	}
	run(20)
	l.Close()
	run(21)
	l = open(t, p)
	defer l.Close()
	if files, e := l.List(); e != nil || len(files) != 1 || files[0].Version != 3 {
		t.Fatal("partial write")
	}
	prepare(t, l, "LC-2")
}
func TestCorrupt(t *testing.T) {
	p := location(t)
	if e := os.WriteFile(p, []byte("invalid"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Open(p); e == nil {
		t.Fatal("accepted damage")
	}
	if b, _ := os.ReadFile(p); string(b) != "invalid" {
		t.Fatal("modified")
	}
}
