package main

import (
	"encoding/json"
	"example.local/quay/internal/ledger"
	"example.local/quay/internal/trade"
	"fmt"
	"os"
	"runtime"
	"sort"
	"time"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	dir, e := os.MkdirTemp(".runtime", "bench-")
	check(e)
	l, e := ledger.Open(dir + "/ledger.db")
	check(e)
	defer l.Close()
	samples := map[string][]int64{}
	for i := 1; i <= 1000; i++ {
		id := fmt.Sprintf("LC-%04d", i)
		v := int64(0)
		act := func(a, o string) {
			c := trade.Command{ID: id, Token: fmt.Sprintf("%s-step-%d", id, v), Version: v, Op: o}
			if o == "open" {
				c.Amount = 250050
				c.Quantity = 100
			}
			if o == "ship" {
				c.Bill = "BL-" + id
				c.Quantity = 100
				if i%2 == 0 {
					c.Quantity--
				}
			}
			t := time.Now()
			r, e := l.Do(a, c)
			check(e)
			samples[o] = append(samples[o], time.Since(t).Microseconds())
			v++
			if r.Version != v {
				panic("version")
			}
		}
		act("importer", "open")
		act("issuer", "issue")
		act("adviser", "confirm")
		act("carrier", "ship")
		act("exporter", "present")
		if i%2 == 0 {
			act("importer", "waive")
		}
		act("adviser", "approve")
		act("issuer", "approve")
		act("issuer", "settle")
	}
	for i := 0; i < 50; i++ {
		t := time.Now()
		files, e := l.List()
		check(e)
		samples["portfolio"] = append(samples["portfolio"], time.Since(t).Microseconds())
		if len(files) != 1000 {
			panic("count")
		}
		for _, f := range files {
			if f.Phase != "Settled" || f.Holder != "importer" || f.Amount != 250050 {
				panic("report")
			}
		}
	}
	data, e := json.Marshal(map[string]any{"samples_us": samples, "cpu": os.Getenv("PROCESSOR_IDENTIFIER"), "cores": runtime.NumCPU(), "os": runtime.GOOS, "go": runtime.Version()})
	check(e)
	check(os.WriteFile(dir+"/raw.json", data, 0600))
	fmt.Println(dir)
	for k, s := range samples {
		sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
		n := len(s)
		fmt.Println(k, n, s[n/2-1], s[(n*95+99)/100-1], s[(n*99+99)/100-1])
	}
}
