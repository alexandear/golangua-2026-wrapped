// Command golangua-2026-wrapped serves the GolangUA 2026 year-in-review page.
package main

import (
	"cmp"
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

//go:embed web/index.html
var page []byte

//go:embed web/gopher.txt
var gopher string

var (
	httpAddr = flag.String("http", "localhost:8080", "HTTP service address")
	open     = flag.Bool("open", false, "open the page in the browser")
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: golangua-2026-wrapped [flags]")
	flag.PrintDefaults()
}

func main() {
	// the flag package calls Usage for errors too, but only -help prints the gopher
	flag.CommandLine.Usage = func() {}
	flag.CommandLine.Init(os.Args[0], flag.ContinueOnError)
	if err := flag.CommandLine.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, gopher)
		}
		usage()
		os.Exit(2)
	}
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "Unexpected arguments.")
		usage()
		os.Exit(2)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})

	ctx := context.Background()
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", *httpAddr)
	if err != nil {
		slog.Error("cannot listen", "err", err)
		os.Exit(1)
	}
	host, _, _ := net.SplitHostPort(*httpAddr) // Listen has already validated it
	port := ln.Addr().(*net.TCPAddr).Port
	url := "http://" + net.JoinHostPort(cmp.Or(host, "localhost"), strconv.Itoa(port))

	slog.Info("running", "port", port, "url", url)
	if *open {
		go func() {
			if err := openBrowser(ctx, url); err != nil {
				slog.Error("cannot open the browser", "err", err)
			}
		}()
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	slog.Error("cannot serve", "err", srv.Serve(ln))
	os.Exit(1)
}

func openBrowser(ctx context.Context, url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.CommandContext(ctx, "open", url).Run()
	case "windows":
		return exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", url).Run()
	default:
		return exec.CommandContext(ctx, "xdg-open", url).Run()
	}
}
