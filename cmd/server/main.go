package main

import (
	"encoding/json"
	"errors"
	"example.local/quay/internal/ledger"
	"example.local/quay/internal/trade"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

func api(l *ledger.Ledger, host string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Host != host || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) {
			w.WriteHeader(403)
			return
		}
		if r.Method == "GET" {
			if path := map[string]string{"/": "ui/index.html", "/app.js": ".runtime/app.js", "/app.css": "ui/app.css"}[r.URL.Path]; path != "" {
				http.ServeFile(w, r, path)
				return
			}
		}
		actor := r.Header.Get("X-Synthetic-Role")
		if r.Method != "POST" || !trade.Role(actor) || r.Header.Get("Content-Type") != "application/json" {
			w.WriteHeader(403)
			return
		}
		data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if e != nil {
			w.WriteHeader(413)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		var value any
		switch r.URL.Path {
		case "/history":
			if string(data) != "{}" {
				w.WriteHeader(400)
				return
			}
			value, e = l.List()
		case "/act":
			c, err := trade.Parse(data)
			if err != nil {
				w.WriteHeader(400)
				return
			}
			value, e = l.Do(actor, c)
		default:
			w.WriteHeader(404)
			return
		}
		if errors.Is(e, trade.ErrReplay) || errors.Is(e, trade.ErrConflict) {
			w.WriteHeader(409)
			return
		}
		if errors.Is(e, trade.ErrInvalid) {
			w.WriteHeader(422)
			return
		}
		if e != nil {
			w.WriteHeader(503)
			return
		}
		json.NewEncoder(w).Encode(value)
	})
}
func run() error {
	root := ".runtime/quay.db"
	addr := "127.0.0.1:8791"
	if os.Getenv("QUAY_TEST") == "1" {
		var err error
		d, err := os.MkdirTemp(".runtime", "server-")
		if err != nil {
			return err
		}
		root = d + "/quay.db"
		addr = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	l, err := ledger.Open(root)
	if err != nil {
		return err
	}
	defer l.Close()
	host := ln.Addr().String()
	srv := http.Server{Handler: api(l, host), ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
	fmt.Println("http://" + host)
	return srv.Serve(ln)
}
func main() {
	if run() != nil {
		fmt.Fprintln(os.Stderr, "Quay unavailable. Check storage and local port.")
		os.Exit(1)
	}
}
