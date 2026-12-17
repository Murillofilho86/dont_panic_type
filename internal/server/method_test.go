package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestWrongMethodAnswersJSON(t *testing.T) {
	// The store is never reached by these requests.
	h := New(nil, fstest.MapFS{}, 7777, noLayout, nil)
	tests := []struct {
		method, path string
		status       int
	}{
		{"POST", "/api/cv", http.StatusMethodNotAllowed},
		{"POST", "/api/layout", http.StatusMethodNotAllowed},
		{"POST", "/api/theme", http.StatusMethodNotAllowed},
		{"DELETE", "/api/data", http.StatusMethodNotAllowed},
		{"POST", "/api/texts/x", http.StatusMethodNotAllowed},
		{"POST", "/api/status", http.StatusMethodNotAllowed},
		{"GET", "/api/generate", http.StatusMethodNotAllowed},
		{"DELETE", "/api/texts/", http.StatusNotFound},
		{"POST", "/api/nope", http.StatusNotFound},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(tt.method, "http://127.0.0.1:7777"+tt.path, nil)
		r.Header.Set(guardHeader, "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var body map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["error"] == "" || w.Code != tt.status {
			t.Errorf("%s %s = %d %q, want %d with a JSON error", tt.method, tt.path, w.Code, w.Body, tt.status)
		}
	}
}
