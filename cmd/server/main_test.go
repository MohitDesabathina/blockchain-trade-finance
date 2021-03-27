package main

import (
	"example.local/quay/internal/ledger"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	os.MkdirAll("../../.runtime", 0700)
	d, e := os.MkdirTemp("../../.runtime", "http-")
	if e != nil {
		t.Fatal(e)
	}
	l, e := ledger.Open(d + "/trade.db")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	h := api(l, "127.0.0.1:8791")
	call := func(role, path, data, origin string, want int) string {
		r := httptest.NewRequest("POST", "http://127.0.0.1:8791/"+path, strings.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Synthetic-Role", role)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, want)
		}
		return w.Body.String()
	}
	c := `{"Token":"lookup-01","Op":"open","ID":"LC-1","Amount":500,"Quantity":8}`
	call("importer", "act", c, "https://invalid.local", 403)
	call("issuer", "act", "{", "", 400)
	call("importer", "act", strings.Repeat("a", 5000), "", 413)
	call("carrier", "act", c, "", 409)
	call("importer", "act", c, "", 200)
	call("importer", "act", c, "", 200)
	call("admin", "history", "{}", "", 403)
	if !strings.Contains(call("issuer", "history", "{}", "", 200), "Requested") {
		t.Fail()
	}
}
