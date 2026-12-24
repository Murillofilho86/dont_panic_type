//go:build e2e

// Package e2e_test builds the real binary and runs it against a temporary XDG_DATA_HOME.
package e2e_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const csp = "default-src 'self'; style-src 'self' 'unsafe-inline'"

var binary, fakeBin string

// fakeTool stands in for a detection command, so that no test depends on the
// host. It prints $FAKE_SYSTEM/<name> if a test wrote it and fails otherwise.
// With $FAKE_SYSTEM/<name>.hang it never answers. %[1]s is the name, %[2]s the
// only arguments it accepts.
const fakeTool = `#!/bin/sh
[ "$*" = "%[2]s" ] || exit 2
if [ -f "$FAKE_SYSTEM/%[1]s.hang" ]; then exec sleep 10; fi
[ -f "$FAKE_SYSTEM/%[1]s" ] || exit 1
exec cat "$FAKE_SYSTEM/%[1]s"
`

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "dont-panic-type-e2e-")
	if err != nil {
		log.Fatal(err)
	}
	binary = filepath.Join(dir, "dont-panic-type")
	build := exec.Command("go", "build", "-trimpath", "-o", binary, "./cmd/dont-panic-type")
	build.Dir = ".."
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		log.Fatalf("build: %v\n%s", err, out)
	}
	fakeBin = filepath.Join(dir, "fake-bin")
	if err := os.Mkdir(fakeBin, 0o700); err != nil {
		log.Fatal(err)
	}
	for name, args := range map[string]string{"hyprctl": "devices -j", "setxkbmap": "-query", "localectl": "status"} {
		script := fmt.Sprintf(fakeTool, name, args)
		if err := os.WriteFile(filepath.Join(fakeBin, name), []byte(script), 0o700); err != nil {
			log.Fatal(err)
		}
	}
	cleanup, err := isolate(dir)
	if err != nil {
		os.RemoveAll(dir)
		log.Fatal(err)
	}
	code := m.Run()
	if n := cleanup(); n > 0 {
		log.Printf("%d requests reached the Claude API stand-in of runs that have no credentials", n)
		code = 1
	}
	os.RemoveAll(dir)
	os.Exit(code)
}

// The binary must never see the user's credentials, profile or endpoint: it
// could call the real API, which costs money.
var (
	emptyHome, emptyConfig string
	noAPI                  string // loopback URL, the default ANTHROPIC_BASE_URL
)

// isolate prepares what every run of the binary gets instead of the user's
// account. The returned function reports how many requests reached noAPI.
func isolate(dir string) (func() int64, error) {
	emptyHome, emptyConfig = filepath.Join(dir, "home"), filepath.Join(dir, "anthropic-config")
	for _, d := range []string{emptyHome, emptyConfig} {
		if err := os.Mkdir(d, 0o700); err != nil {
			return nil, err
		}
	}
	var requests atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	noAPI = srv.URL
	return func() int64 { srv.Close(); return requests.Load() }, nil
}

// cleanEnv drops everything that could lead the binary to a real API: the keys
// and addresses of every provider, and proxies.
func cleanEnv(environ []string) []string {
	var out []string
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "ANTHROPIC_") || strings.HasPrefix(name, "LLM_") ||
			strings.HasPrefix(name, "OPENCODE_") || strings.HasPrefix(name, "OPENROUTER_") ||
			strings.HasSuffix(strings.ToUpper(name), "_PROXY") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// command runs the binary so that it cannot reach the user's real data or Claude
// account, nor ask the real desktop about the keyboard. It has no credentials and
// the session is Wayland unless env says so.
func command(ctx context.Context, xdg string, env []string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = append(cleanEnv(os.Environ()), "XDG_DATA_HOME="+xdg,
		"HOME="+emptyHome, "XDG_CONFIG_HOME="+emptyHome, "XDG_STATE_HOME="+emptyHome,
		"ANTHROPIC_CONFIG_DIR="+emptyConfig, "ANTHROPIC_BASE_URL="+noAPI,
		"PATH="+fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"), "FAKE_SYSTEM="+fakeSystem(xdg),
		"XDG_SESSION_TYPE=wayland", "WAYLAND_DISPLAY=wayland-e2e", "DISPLAY=", "HYPRLAND_INSTANCE_SIGNATURE=")
	cmd.Env = append(cmd.Env, env...)
	return cmd
}

// fakeSystem is where the fake tools of the app using xdg find their answers.
func fakeSystem(xdg string) string { return filepath.Join(xdg, "fake-system") }

type app struct {
	url       string
	stderr    bytes.Buffer // read it only after stop
	stdout    []byte       // what followed the URL; read it only after stop
	stop      func()       // kills the app
	interrupt func() error // like Ctrl+C, then waits for the exit
}

func start(t *testing.T, xdg string, args ...string) *app {
	t.Helper()
	return startEnv(t, xdg, nil, args...)
}

func startEnv(t *testing.T, xdg string, env []string, args ...string) *app {
	t.Helper()
	a := &app{}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := command(ctx, xdg, env, append([]string{"-no-open", "-addr", "127.0.0.1:0"}, args...)...)
	cmd.Stderr = &a.stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	out := bufio.NewReader(stdout)
	stopped := false
	wait := func() error {
		stopped = true
		a.stdout, _ = io.ReadAll(out)
		return cmd.Wait()
	}
	a.stop = func() {
		if !stopped {
			cancel()
			_ = wait() // killed on purpose
		}
	}
	a.interrupt = func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return err
		}
		kill := time.AfterFunc(10*time.Second, cancel)
		defer kill.Stop()
		return wait()
	}
	t.Cleanup(a.stop)

	timeout := time.AfterFunc(10*time.Second, cancel)
	defer timeout.Stop()
	line, err := out.ReadString('\n')
	if err != nil {
		a.stop()
		t.Fatalf("no URL printed: %v\n%s", err, a.stderr.String())
	}
	a.url = strings.TrimSpace(line)
	if !strings.HasPrefix(a.url, "http://127.0.0.1:") {
		t.Fatalf("printed %q, want a loopback URL", a.url)
	}
	return a
}

type response struct {
	status int
	header http.Header
	body   string
}

// send performs one request. host and header override what the UI would send.
func (a *app) send(t *testing.T, method, path, body, host, header string) response {
	t.Helper()
	req, err := http.NewRequest(method, a.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	if header != "" {
		req.Header.Set("X-Dont-Panic-Type", header)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Header.Get("Content-Security-Policy"); got != csp {
		t.Errorf("%s %s: CSP = %q", method, path, got)
	}
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("%s %s: CORS header %q", method, path, got)
	}
	return response{res.StatusCode, res.Header, string(b)}
}

// do sends a request the way the UI does and checks the status.
func (a *app) do(t *testing.T, method, path, body string, want int) string {
	t.Helper()
	res := a.send(t, method, path, body, "", "1")
	if res.status != want {
		t.Fatalf("%s %s: status %d, want %d, body %q", method, path, res.status, want, res.body)
	}
	if want >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal([]byte(res.body), &e); err != nil || e.Error == "" {
			t.Errorf("%s %s: error body %q", method, path, res.body)
		}
	}
	return res.body
}

func checkMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("mode of %s = %o, want %o", path, got, want)
	}
}

func TestAPIAndPersistence(t *testing.T) {
	xdg := t.TempDir()
	dir := filepath.Join(xdg, "dont-panic-type")
	file := filepath.Join(dir, "data.json")
	a := start(t, xdg)

	checkMode(t, dir, 0o700)
	empty := `{"cv":"","texts":[],"sessions":[]}` + "\n"
	if got := a.do(t, "GET", "/api/data", "", 200); got != empty {
		t.Errorf("empty data = %q", got)
	}

	const secret = "SECRET-RESUME-MARKER"
	a.do(t, "PUT", "/api/cv", `{"cv":"`+secret+`"}`, 204)
	a.do(t, "PUT", "/api/cv", `{}`, 400)
	a.do(t, "PUT", "/api/cv", `{"cv":"`+strings.Repeat("a", 20001)+`"}`, 400)
	a.do(t, "PUT", "/api/cv", `{"cv":"`+strings.Repeat("a", 1<<20)+`"}`, 413)

	var saved, gone struct {
		ID      string `json:"id"`
		Created string `json:"created"`
	}
	for _, v := range []any{&saved, &gone} {
		body := a.do(t, "POST", "/api/texts", `{"title":"T","kind":"own","body":"B"}`, 201)
		if err := json.Unmarshal([]byte(body), v); err != nil {
			t.Fatal(err)
		}
	}
	a.do(t, "POST", "/api/texts", `{"title":" ","body":"B"}`, 400)
	a.do(t, "DELETE", "/api/texts/"+gone.ID, "", 204)
	a.do(t, "DELETE", "/api/texts/"+gone.ID, "", 404)

	session := `{"date":"2026-01-02T03:04:05Z","title":"T","layout":"abnt2","wpm":42.5,` +
		`"accuracy":96.1,"seconds":120,"keys":{"p":3},"words":{"example":2}}`
	a.do(t, "POST", "/api/sessions", session, 201) // as an older version would
	full := strings.Replace(session, `"layout"`, `"textId":"t1","kind":"topic","level":"beginner","stage":"gaps","asked":22,"recalled":18,"layout"`, 1)
	full = strings.TrimSuffix(full, "}") + `,"keyStats":{"p":{"typed":9,"missed":3,"ms":1810,"timed":4}}}`
	a.do(t, "POST", "/api/sessions", full, 201)
	a.do(t, "POST", "/api/sessions", `{"date":"yesterday"}`, 400)
	a.do(t, "GET", "/api/unknown", "", 404)

	want := `{"cv":"` + secret + `","texts":[{"id":"` + saved.ID + `","title":"T","kind":"own","body":"B","created":"` + saved.Created + `"}],` +
		`"sessions":[` + session + `,` + full + `]}` + "\n"
	if got := a.do(t, "GET", "/api/data", "", 200); got != want {
		t.Errorf("data = %s\nwant %s", got, want)
	}
	checkMode(t, file, 0o600)

	a.stop()
	if strings.Contains(a.stderr.String(), secret) {
		t.Errorf("the résumé was logged:\n%s", a.stderr.String())
	}

	// Loose modes left by someone else are tightened on the next start.
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	b := start(t, xdg)
	if got := b.do(t, "GET", "/api/data", "", 200); got != want {
		t.Errorf("after restart = %s\nwant %s", got, want)
	}
	checkMode(t, dir, 0o700)
	checkMode(t, file, 0o600)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("extra files in the data directory: %v", entries)
	}
}

func TestRequestGuard(t *testing.T) {
	a := start(t, t.TempDir())
	port := a.url[strings.LastIndex(a.url, ":")+1:]
	tests := []struct {
		name, method, path, host, header string
		want                             int
	}{
		{"localhost", "GET", "/api/data", "localhost:" + port, "", 200},
		{"foreign host on API", "GET", "/api/data", "evil.example:" + port, "", 403},
		{"foreign host on page", "GET", "/", "evil.example", "", 403},
		{"foreign host with header", "PUT", "/api/cv", "evil.example:" + port, "1", 403},
		{"wrong port", "GET", "/api/data", "127.0.0.1:1", "", 403},
		{"PUT without header", "PUT", "/api/cv", "", "", 403},
		{"POST without header", "POST", "/api/texts", "", "", 403},
		{"DELETE without header", "DELETE", "/api/texts/x", "", "", 403},
		{"wrong header value", "POST", "/api/sessions", "", "0", 403},
		{"preflight", "OPTIONS", "/api/cv", "", "", 403},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"cv":"x","title":"T","body":"B"}`
			if res := a.send(t, tt.method, tt.path, body, tt.host, tt.header); res.status != tt.want {
				t.Errorf("status = %d, want %d", res.status, tt.want)
			}
		})
	}
	want := `{"cv":"","texts":[],"sessions":[]}` + "\n"
	if got := a.do(t, "GET", "/api/data", "", 200); got != want {
		t.Errorf("a rejected request changed the data: %s", got)
	}
}

func TestStaticAssets(t *testing.T) {
	a := start(t, t.TempDir())
	type asset struct{ path, contentType, file string }
	tests := []asset{
		{"/", "text/html; charset=utf-8", "index.html"},
		{"/css/style.css", "text/css; charset=utf-8", "css/style.css"},
	}
	scripts, err := filepath.Glob("../web/js/*.js")
	if err != nil || len(scripts) == 0 {
		t.Fatalf("scripts = %v, %v", scripts, err)
	}
	for _, script := range scripts {
		file := "js/" + filepath.Base(script)
		tests = append(tests, asset{"/" + file, "text/javascript; charset=utf-8", file})
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			res := a.send(t, "GET", tt.path, "", "", "")
			if res.status != 200 {
				t.Fatalf("status = %d", res.status)
			}
			if got := res.header.Get("Content-Type"); got != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.contentType)
			}
			want, err := os.ReadFile(filepath.Join("..", "web", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			if res.body != string(want) {
				t.Error("served content differs from the source file")
			}
		})
	}
	for _, path := range []string{"/test/logic.test.mjs", "/embed.go", "/../go.mod", "/data.json"} {
		if res := a.send(t, "GET", path, "", "", ""); res.status == 200 {
			t.Errorf("%s is served", path)
		}
	}
}

func TestCorruptDataFileStopsTheApp(t *testing.T) {
	xdg := t.TempDir()
	file := filepath.Join(xdg, "dont-panic-type", "data.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`{"cv":"trunc`), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := command(ctx, xdg, nil, "-no-open", "-addr", "127.0.0.1:0").CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("err = %v, want exit status 1; output %s", err, out)
	}
	if !strings.Contains(string(out), "corrupt data file "+file) {
		t.Errorf("output = %s", out)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != `{"cv":"trunc` {
		t.Errorf("file changed: %q, %v", got, err)
	}
}

func TestDataFileCorruptedWhileRunning(t *testing.T) {
	xdg := t.TempDir()
	a := start(t, xdg)
	file := filepath.Join(xdg, "dont-panic-type", "data.json")
	if err := os.WriteFile(file, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.do(t, "GET", "/api/data", "", 500)
	a.do(t, "PUT", "/api/cv", `{"cv":"x"}`, 500)
	a.do(t, "POST", "/api/texts", `{"title":"T","body":"B"}`, 500)
	a.do(t, "DELETE", "/api/texts/x", "", 500)
	a.do(t, "POST", "/api/sessions", `{}`, 500)
	if got, err := os.ReadFile(file); err != nil || string(got) != "broken" {
		t.Errorf("file changed: %q, %v", got, err)
	}
}

func TestAddrFlag(t *testing.T) {
	first := start(t, t.TempDir())
	busy := strings.TrimPrefix(first.url, "http://")
	second := start(t, t.TempDir(), "-addr", busy)
	if second.url == first.url {
		t.Errorf("both instances use %s", first.url)
	}
	second.do(t, "GET", "/api/data", "", 200)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := command(ctx, t.TempDir(), nil, "-no-open", "-addr", "0.0.0.0:0").CombinedOutput()
	if err == nil || ctx.Err() != nil {
		t.Errorf("a non-loopback address was accepted: %v %s", err, out)
	}
}
