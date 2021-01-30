// Package trade defines deterministic rules shared by the demo and Fabric.
package trade

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

type Command struct {
	ID, Token, Op, Bill       string
	Version, Amount, Quantity int64
}
type Trade struct {
	ID, Phase, Bill, Holder           string
	Version, Amount, Expected, Actual int64
	Waived, Issuer, Adviser           bool
}
type Entry struct {
	Actor, Op string
	Trade
}
type State interface {
	Get(string) ([]byte, error)
	Put(string, []byte) error
}

var ErrInvalid = errors.New("invalid instruction")
var ErrConflict = errors.New("stale version or invalid transition")
var ErrReplay = errors.New("receipt conflict")
var ErrData = errors.New("store unavailable")
var code = regexp.MustCompile("^[A-Z][A-Z0-9-]{1,30}$")
var token = regexp.MustCompile("^[a-zA-Z0-9-]{8,64}$")

func Role(a string) bool {
	switch a {
	case "importer", "exporter", "carrier", "issuer", "adviser":
		return true
	}
	return false
}
func Parse(b []byte) (Command, error) {
	var c Command
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if !json.Valid(b) || dec.Decode(&c) != nil {
		return c, ErrInvalid
	}
	return c, nil
}
func transition(t Trade, a string, c Command) (Trade, error) {
	if c.Version != t.Version {
		return t, ErrConflict
	}
	if c.Op != "open" && c.Amount != 0 || c.Op != "ship" && c.Bill != "" || c.Op != "open" && c.Op != "ship" && c.Quantity != 0 {
		return t, ErrInvalid
	}
	switch {
	case t.Phase == "" && a == "importer" && c.Op == "open":
		if c.Amount <= 0 || c.Amount > 1_000_000_000 || c.Quantity <= 0 || c.Quantity > 100_000 {
			return t, ErrInvalid
		}
		t = Trade{ID: c.ID, Phase: "Requested", Amount: c.Amount, Expected: c.Quantity}
	case t.Phase == "Requested" && a == "issuer" && c.Op == "issue":
		t.Phase = "Issued"
	case t.Phase == "Issued" && a == "adviser" && c.Op == "confirm":
		t.Phase = "Confirmed"
	case t.Phase == "Confirmed" && a == "carrier" && c.Op == "ship":
		if !code.MatchString(c.Bill) || c.Quantity <= 0 || c.Quantity > 100_000 {
			return t, ErrInvalid
		}
		t.Phase = "Shipped"
		t.Bill = c.Bill
		t.Actual = c.Quantity
		t.Holder = "exporter"
	case t.Phase == "Shipped" && t.Holder == "exporter" && a == t.Holder && c.Op == "present":
		t.Holder = "adviser"
		t.Phase = "Presented"
		if t.Expected != t.Actual {
			t.Phase = "Discrepancy"
		}
	case t.Phase == "Discrepancy" && a == "importer" && c.Op == "waive":
		t.Phase = "Presented"
		t.Waived = true
	case t.Phase == "Discrepancy" && a == "importer" && c.Op == "reject":
		t.Phase = "Rejected"
		t.Holder = "exporter"
	case t.Phase == "Presented" && c.Op == "approve" && t.Holder == "adviser":
		if a == "issuer" && !t.Issuer {
			t.Issuer = true
		} else if a == "adviser" && !t.Adviser {
			t.Adviser = true
		} else {
			return t, ErrConflict
		}
		if t.Issuer && t.Adviser {
			t.Phase = "Approved"
		}
	case t.Phase == "Approved" && a == "issuer" && c.Op == "settle" && t.Issuer && t.Adviser && t.Holder == "adviser":
		t.Phase = "Settled"
		t.Holder = "importer"
	default:
		return t, ErrConflict
	}
	t.Version++
	return t, nil
}

// CheckHistory replays the recorded actor and operation against the same
// transition rules as Apply. Only opening and shipping introduce new terms.
func CheckHistory(final Trade, history []Entry) error {
	if !code.MatchString(final.ID) || len(history) == 0 || int64(len(history)) != final.Version {
		return ErrData
	}
	var prior Trade
	for _, event := range history {
		c := Command{ID: final.ID, Op: event.Op, Version: prior.Version}
		switch c.Op {
		case "open":
			c.Amount = event.Amount
			c.Quantity = event.Expected
		case "ship":
			c.Bill = event.Bill
			c.Quantity = event.Actual
		}
		next, e := transition(prior, event.Actor, c)
		if e != nil || next != event.Trade {
			return ErrData
		}
		prior = next
	}
	if prior != final {
		return ErrData
	}
	return nil
}

type receipt struct {
	Command Command
	Result  Entry
}

func Apply(s State, a string, c Command) (Entry, error) {
	var none Entry
	if !Role(a) || !code.MatchString(c.ID) || !token.MatchString(c.Token) {
		return none, ErrInvalid
	}
	rk := "receipt/" + a + "/" + c.Token
	prev, e := s.Get(rk)
	if e != nil {
		return none, e
	}
	if prev != nil {
		var r receipt
		if json.Unmarshal(prev, &r) != nil {
			return none, ErrData
		}
		if r.Command != c {
			return none, ErrReplay
		}
		return r.Result, nil
	}
	k := "trade/" + c.ID
	b, e := s.Get(k)
	if e != nil {
		return none, e
	}
	var t Trade
	if b != nil && (json.Unmarshal(b, &t) != nil || t.ID != c.ID || t.Version < 1) {
		return none, ErrData
	}
	next, e := transition(t, a, c)
	if e != nil {
		return none, e
	}
	if c.Op == "ship" {
		key := "bill/" + c.Bill
		owner, e := s.Get(key)
		if e != nil {
			return none, e
		}
		if owner != nil {
			return none, ErrConflict
		}
		if e = s.Put(key, []byte(c.ID)); e != nil {
			return none, e
		}
	}
	entry := Entry{a, c.Op, next}
	for _, item := range []struct {
		k string
		v any
	}{{k, next}, {"event/" + c.ID + "/" + string(rune('0'+next.Version)), entry}, {rk, receipt{c, entry}}} {
		raw, e := json.Marshal(item.v)
		if e != nil {
			return none, e
		}
		if e = s.Put(item.k, raw); e != nil {
			return none, e
		}
	}
	return entry, nil
}
