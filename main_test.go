package main

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// runMain makes the test binary behave as the server.
const runMain = "GOLANGUA_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMain) != "" {
		main()
		return
	}
	m.Run()
}

// server returns a command that runs main in a separate process.
func server(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, args...)
	cmd.Env = append(os.Environ(), runMain+"=1")
	return cmd
}

func TestUsage(t *testing.T) {
	tests := map[string]struct {
		arg, wantPrefix string
	}{
		"help":                {"-help", gopher + "\nusage: "},
		"short help":          {"-h", gopher + "\nusage: "},
		"unknown flag":        {"-unknown", "flag provided but not defined: -unknown\nusage: "},
		"unexpected argument": {"unexpected", "Unexpected arguments.\nusage: "},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cmd := server(t, tt.arg)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			cmd.Run()

			if code := cmd.ProcessState.ExitCode(); code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			usage, ok := strings.CutPrefix(stderr.String(), tt.wantPrefix)
			if !ok {
				t.Errorf("output does not start with %q:\n%s", tt.wantPrefix, stderr.String())
			}
			for _, want := range []string{"-http", `"localhost:8080"`, "-open"} {
				if !strings.Contains(usage, want) {
					t.Errorf("usage does not mention %s:\n%s", want, usage)
				}
			}
		})
	}
}

func TestServe(t *testing.T) {
	url := start(t, nil)
	tests := map[string]struct {
		method, path string
		wantStatus   int
	}{
		"page":         {http.MethodGet, "/", http.StatusOK},
		"unknown path": {http.MethodGet, "/unknown", http.StatusNotFound},
		"wrong method": {http.MethodPost, "/", http.StatusMethodNotAllowed},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tt.method, url+tt.path, http.NoBody)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			if got, want := resp.Header.Get("Content-Type"), "text/html; charset=utf-8"; got != want {
				t.Errorf("Content-Type = %q, want %q", got, want)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(body, page) {
				t.Error("body differs from web/index.html")
			}
		})
	}
}

func TestAddressInUse(t *testing.T) {
	addr := strings.TrimPrefix(start(t, nil), "http://")
	cmd := server(t, "-http", addr)
	out, _ := cmd.CombinedOutput()
	if code := cmd.ProcessState.ExitCode(); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(string(out), "ERROR cannot listen") {
		t.Errorf("unexpected output: %s", out)
	}
}

func TestOpen(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake browser command is a shell script")
	}
	dir := t.TempDir()
	opened := filepath.Join(dir, "opened")
	script := []byte("#!/bin/sh\necho \"$1\" > \"$OPENED\"\n")
	for _, name := range []string{"open", "xdg-open"} {
		if err := os.WriteFile(filepath.Join(dir, name), script, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	url := start(t, []string{"PATH=" + dir, "OPENED=" + opened}, "-open")
	var got string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		b, _ := os.ReadFile(opened)
		if got = strings.TrimSpace(string(b)); got == url {
			return
		}
	}
	t.Errorf("opened %q, want %q", got, url)
}

var runningLog = regexp.MustCompile(`INFO running port=\d+ url=(http://localhost:\d+)$`)

// start runs the server on a free port until the test ends and returns its URL.
func start(t *testing.T, env []string, args ...string) string {
	t.Helper()
	cmd := server(t, append(args, "-http", "localhost:0")...)
	cmd.Env = append(cmd.Env, env...)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout = cmd.Stderr // the log line must come first in the whole output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Wait() })

	line, err := bufio.NewReader(stderr).ReadString('\n')
	if err != nil {
		t.Fatalf("read the log: %v", err)
	}
	m := runningLog.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		t.Fatalf("unexpected log line: %q", line)
	}
	return m[1]
}
