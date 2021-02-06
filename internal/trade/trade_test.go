package trade

import (
	"fmt"
	"testing"
)

type Memory map[string][]byte

func (m Memory) Get(k string) ([]byte, error) { return m[k], nil }
func (m Memory) Put(k string, b []byte) error { m[k] = b; return nil }
func TestPaths(t *testing.T) {
	for _, path := range []string{"clean", "waive", "reject"} {
		t.Run(path, func(t *testing.T) {
			m := Memory{}
			v := int64(0)
			step := func(actor, op string) Entry {
				c := Command{Op: op, Version: v, ID: "LC-1", Token: fmt.Sprintf("request-%d", v)}
				if op == "open" {
					c.Amount = 15005
					c.Quantity = 40
				}
				if op == "ship" {
					c.Quantity = 40
					c.Bill = "BL-1"
					if path != "clean" {
						c.Quantity = 39
					}
				}
				for _, other := range []string{"carrier", "adviser", "issuer", "importer", "exporter", "unknown"} {
					if actor == other || op == "approve" && (other == "issuer" || other == "adviser") {
						continue
					}
					if _, e := Apply(m, other, c); e == nil {
						t.Fatal(op, other)
					}
				}
				r, e := Apply(m, actor, c)
				if e != nil {
					t.Fatal(op, e)
				}
				if repeat, e := Apply(m, actor, c); e != nil || repeat != r {
					t.Fatal("retry")
				}
				c.Amount++
				if _, e := Apply(m, actor, c); e != ErrReplay {
					t.Fatal("replay")
				}
				c.Amount--
				c.Token = "different"
				if _, e := Apply(m, actor, c); e != ErrConflict {
					t.Fatal("stale")
				}
				v++
				return r
			}
			step("importer", "open")
			step("issuer", "issue")
			step("adviser", "confirm")
			if step("carrier", "ship").Holder != "exporter" {
				t.Fail()
			}
			r := step("exporter", "present")
			if r.Holder != "adviser" {
				t.Fail()
			}
			deny := func(actor, op string) {
				if _, e := Apply(m, actor, Command{ID: "LC-1", Op: op, Version: v, Token: "denied-01"}); e == nil {
					t.Fatal(op)
				}
			}
			if path != "clean" {
				deny("adviser", "approve")
				deny("issuer", "settle")
				r = step("importer", path)
				if path == "reject" {
					if r.Phase != "Rejected" || r.Holder != "exporter" {
						t.Fail()
					}
					deny("issuer", "approve")
					return
				}
				if !r.Waived || r.Actual != 39 {
					t.Fail()
				}
			}
			step("issuer", "approve")
			deny("issuer", "approve")
			deny("issuer", "settle")
			step("adviser", "approve")
			r = step("issuer", "settle")
			if r.Phase != "Settled" || r.Amount != 15005 || r.Holder != "importer" || !r.Issuer || !r.Adviser {
				t.Fatal(r)
			}
			deny("issuer", "settle")
		})
	}
}
func TestInvalid(t *testing.T) {
	for _, raw := range []string{"{", `{"Actor":"issuer"}`, `{"Amount":1.5}`, `{}{}`} {
		if _, e := Parse([]byte(raw)); e == nil {
			t.Fatal(raw)
		}
	}
	for _, n := range []int64{-1, 0, 1_000_000_001} {
		if _, e := Apply(Memory{}, "importer", Command{ID: "LC-1", Token: "invalid-00", Op: "open", Amount: n, Quantity: 1}); e == nil {
			t.Fatal(n)
		}
	}
}
