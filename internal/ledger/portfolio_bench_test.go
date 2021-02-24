package ledger

import (
	"example.local/quay/internal/trade"
	"fmt"
	"path/filepath"
	"testing"
)

func BenchmarkCases(b *testing.B) {
	l, e := Open(filepath.Join(b.TempDir(), "benchmark.db"))
	if e != nil {
		b.Fatal(e)
	}
	defer l.Close()
	for i := 0; i < 50; i++ {
		id := fmt.Sprintf("LC-%03d", i)
		for v, op := range []string{"open", "issue", "confirm"} {
			c := trade.Command{Token: fmt.Sprintf("bench-%s-%d", id, v), ID: id, Version: int64(v), Op: op}
			if v == 0 {
				c.Amount = 5000
				c.Quantity = 100
			}
			if _, e = l.Do([]string{"importer", "issuer", "adviser"}[v], c); e != nil {
				b.Fatal(e)
			}
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		files, e := l.List()
		if e != nil || len(files) != 50 {
			b.Fatal(e)
		}
	}
}
