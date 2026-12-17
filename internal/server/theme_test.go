package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestGetTheme(t *testing.T) {
	tests := []struct {
		name, file, want string
	}{
		{"no file", "", `{"colors":{}}`},
		{"nothing usable", `accent = "blue"`, `{"colors":{}}`},
		{"colors", "accent = \"#7aa2f7\"\ngold = \"#000000\"\n", `{"colors":{"accent":"#7aa2f7"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			if tt.file != "" {
				dir := filepath.Join(home, ".local/state/omarchy/current/theme")
				if err := os.MkdirAll(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "colors.toml"), []byte(tt.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			// The store is never reached by this route.
			h := New(nil, fstest.MapFS{}, port, noLayout, nil)
			r := httptest.NewRequest("GET", "http://127.0.0.1:4242/api/theme", nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 200 || w.Body.String() != tt.want+"\n" {
				t.Errorf("got %d %q, want 200 %q", w.Code, w.Body, tt.want)
			}
			if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q", got)
			}
		})
	}
}

func TestFontContentType(t *testing.T) {
	// The content is not a real font, so only the extension can give the type.
	static := fstest.MapFS{
		"fonts/a.ttf":   {Data: []byte("x")},
		"fonts/OFL.txt": {Data: []byte("x")},
	}
	h := New(nil, static, port, noLayout, nil)
	tests := []struct {
		path, want string
	}{
		{"/fonts/a.ttf", "font/ttf"},
		{"/fonts/OFL.txt", "text/plain; charset=utf-8"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			r := httptest.NewRequest("GET", "http://127.0.0.1:4242"+tt.path, nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if got := w.Header().Get("Content-Type"); w.Code != 200 || got != tt.want {
				t.Errorf("got %d %q, want 200 %q", w.Code, got, tt.want)
			}
			if got := w.Header().Get("Content-Security-Policy"); got != csp {
				t.Errorf("CSP = %q", got)
			}
		})
	}
}
