// Command golangua-2026-wrapped serves the GolangUA 2026 year-in-review page.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
)

//go:embed web/index.html
var page []byte

//go:embed web/gopher.txt
var gopher string

func main() {
	addr := flag.String("addr", "localhost:8080", "listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(gopher)
	log.Printf("serving on http://%s", ln.Addr())
	log.Fatal(http.Serve(ln, mux))
}
