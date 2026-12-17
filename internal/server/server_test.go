package server

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"dont-panic-type/internal/store"
)

const port = 4242

var static = fstest.MapFS{
	"index.html":  {Data: []byte("<!doctype html><title>index</title>")},
	"css/app.css": {Data: []byte("body{}")},
	"js/app.js":   {Data: []byte("export {}")},
}

func newHandler(t *testing.T) (http.Handler, *store.Store, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return New(st, static, port, noLayout, &fakeGen{}), st, dir
}

// do sends a request the way the UI would.
func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:4242"
	r.Header.Set("X-Dont-Panic-Type", "1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func data(t *testing.T, st *store.Store) *store.Data {
	t.Helper()
	d, err := st.Data()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func checkError(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["error"] == "" {
		t.Errorf("error body = %q", w.Body)
	}
}

func TestGuard(t *testing.T) {
	tests := []struct {
		name, method, host, header string
		want                       int
	}{
		{"loopback IP", "GET", "127.0.0.1:4242", "", 200},
		{"localhost", "GET", "localhost:4242", "", 200},
		{"HEAD", "HEAD", "localhost:4242", "", 200},
		{"foreign host", "GET", "evil.example:4242", "", 403},
		{"wrong port", "GET", "127.0.0.1:7777", "", 403},
		{"no port", "GET", "127.0.0.1", "", 403},
		{"suffix trick", "GET", "127.0.0.1:4242.evil.example", "", 403},
		{"IPv6 loopback", "GET", "[::1]:4242", "", 403},
		{"foreign host with header", "POST", "evil.example:4242", "1", 403},
		{"POST without header", "POST", "127.0.0.1:4242", "", 403},
		{"POST wrong header", "POST", "127.0.0.1:4242", "true", 403},
		{"PUT without header", "PUT", "127.0.0.1:4242", "", 403},
		{"DELETE without header", "DELETE", "127.0.0.1:4242", "", 403},
		{"preflight", "OPTIONS", "127.0.0.1:4242", "", 403},
		{"POST with header", "POST", "localhost:4242", "1", 200},
	}
	h := guard(port, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/", nil)
			r.Host = tt.host
			if tt.header != "" {
				r.Header.Set("X-Dont-Panic-Type", tt.header)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
			if got := w.Header().Get("Content-Security-Policy"); got != "default-src 'self'; style-src 'self' 'unsafe-inline'" {
				t.Errorf("CSP = %q", got)
			}
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
				t.Errorf("CORS header sent: %q", got)
			}
		})
	}
}

func TestStaticFiles(t *testing.T) {
	tests := []struct {
		path, contentType, body string
		want                    int
	}{
		{"/", "text/html", "index", 200},
		{"/css/app.css", "text/css", "body{}", 200},
		{"/js/app.js", "text/javascript", "export {}", 200},
		{"/test/app.test.mjs", "", "", 404},
		{"/api/unknown", "application/json", "error", 404},
	}
	h, _, _ := newHandler(t)
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := do(h, "GET", tt.path, "")
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
			if !strings.HasPrefix(w.Header().Get("Content-Type"), tt.contentType) {
				t.Errorf("Content-Type = %q", w.Header().Get("Content-Type"))
			}
			if !strings.Contains(w.Body.String(), tt.body) {
				t.Errorf("body = %q", w.Body)
			}
		})
	}
}

func TestEmptyDataHasNoNulls(t *testing.T) {
	h, _, _ := newHandler(t)
	w := do(h, "GET", "/api/data", "")
	if want := `{"cv":"","texts":[],"sessions":[]}` + "\n"; w.Code != 200 || w.Body.String() != want {
		t.Errorf("got %d %q, want 200 %q", w.Code, w.Body, want)
	}
}

func TestPutCV(t *testing.T) {
	tests := []struct {
		name, body string
		want       int
		cv         string
	}{
		{"saved", `{"cv":"new"}`, 204, "new"},
		{"cleared", `{"cv":""}`, 204, ""},
		{"at the limit, counted in characters", `{"cv":"` + strings.Repeat("é", 20000) + `"}`, 204, strings.Repeat("é", 20000)},
		{"over the limit", `{"cv":"` + strings.Repeat("a", 20001) + `"}`, 400, "old"},
		{"missing field", `{}`, 400, "old"},
		{"not JSON", `cv`, 400, "old"},
		{"huge body", `{"cv":"` + strings.Repeat("a", 1<<20) + `"}`, 413, "old"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, st, _ := newHandler(t)
			if err := st.SetCV("old"); err != nil {
				t.Fatal(err)
			}
			w := do(h, "PUT", "/api/cv", tt.body)
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
			if tt.want >= 400 {
				checkError(t, w)
			}
			if got := data(t, st).CV; got != tt.cv {
				t.Errorf("cv has %d bytes, want %d", len(got), len(tt.cv))
			}
		})
	}
}

func TestPostText(t *testing.T) {
	tests := []struct {
		name, body string
		want       int
	}{
		{"saved", `{"id":"mine","title":"T","kind":"own","body":"B"}`, 201},
		{"empty title", `{"title":"","body":"B"}`, 400},
		{"blank title", `{"title":"  ","body":"B"}`, 400},
		{"empty body", `{"title":"T","body":""}`, 400},
		{"missing fields", `{}`, 400},
		{"not JSON", `{`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, st, _ := newHandler(t)
			w := do(h, "POST", "/api/texts", tt.body)
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
			texts := data(t, st).Texts
			if tt.want != 201 {
				checkError(t, w)
				if len(texts) != 0 {
					t.Errorf("rejected text was saved: %#v", texts)
				}
				return
			}
			var got store.Text
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.ID == "" || got.ID == "mine" || got.Title != "T" || got.Kind != "own" || got.Body != "B" {
				t.Errorf("response = %#v", got)
			}
			if len(texts) != 1 || texts[0] != got {
				t.Errorf("stored = %#v", texts)
			}
		})
	}
}

func TestDeleteText(t *testing.T) {
	h, st, _ := newHandler(t)
	saved, err := st.AddText(store.Text{Title: "T", Body: "B"})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, id string
		want     int
	}{
		{"unknown", "nope", 404},
		{"existing", saved.ID, 204},
		{"already deleted", saved.ID, 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(h, "DELETE", "/api/texts/"+tt.id, "")
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
			if tt.want >= 400 {
				checkError(t, w)
			}
		})
	}
}

func TestPostSession(t *testing.T) {
	tests := []struct {
		name, body string
		want       int
		date       string // empty means filled by the server
	}{
		{"client date", `{"date":"2026-01-02T03:04:05.678Z","title":"T","layout":"us","wpm":42.5,"accuracy":96.1,"seconds":120,"keys":{"p":3},"words":{"example":2}}`, 201, "2026-01-02T03:04:05.678Z"},
		{"date filled", `{"title":"T"}`, 201, ""},
		{"bad date", `{"date":"yesterday"}`, 400, ""},
		{"wrong type", `{"wpm":"fast"}`, 400, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, st, _ := newHandler(t)
			w := do(h, "POST", "/api/sessions", tt.body)
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
			sessions := data(t, st).Sessions
			if tt.want != 201 {
				checkError(t, w)
				if len(sessions) != 0 {
					t.Errorf("rejected session was saved: %#v", sessions)
				}
				return
			}
			if len(sessions) != 1 || sessions[0].Title != "T" || sessions[0].Keys == nil || sessions[0].Words == nil {
				t.Fatalf("stored = %#v", sessions)
			}
			var got store.Session
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, sessions[0]) {
				t.Errorf("response = %q, err = %v", w.Body, err)
			}
			if tt.date != "" {
				if sessions[0].Date != tt.date || sessions[0].WPM != 42.5 || sessions[0].Keys["p"] != 3 || sessions[0].Words["example"] != 2 {
					t.Errorf("stored = %#v", sessions[0])
				}
			} else if _, err := time.Parse(time.RFC3339, sessions[0].Date); err != nil {
				t.Errorf("date = %q", sessions[0].Date)
			}
		})
	}
}

func TestCorruptDataFile(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	h, _, dir := newHandler(t)
	path := filepath.Join(dir, "data.json")
	if err := os.WriteFile(path, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		method, path, body string
	}{
		{"GET", "/api/data", ""},
		{"PUT", "/api/cv", `{"cv":"x"}`},
		{"POST", "/api/texts", `{"title":"T","body":"B"}`},
		{"DELETE", "/api/texts/x", ""},
		{"POST", "/api/sessions", `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			w := do(h, tt.method, tt.path, tt.body)
			if w.Code != 500 {
				t.Fatalf("status = %d, want 500", w.Code)
			}
			checkError(t, w)
		})
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "broken" {
		t.Errorf("corrupt file changed: %q, %v", got, err)
	}
}
