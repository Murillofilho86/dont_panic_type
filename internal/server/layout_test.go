package server

import (
	"context"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"dont-panic-type/internal/system"
)

func noLayout(context.Context) system.Layout { return system.Layout{} }

func TestGetLayout(t *testing.T) {
	tests := []struct {
		name   string
		layout system.Layout
		want   string
	}{
		{"detected", system.Layout{Layout: "abnt2", Source: "hyprland"}, `{"layout":"abnt2","source":"hyprland"}`},
		{"unsupported", system.Layout{Source: "localectl"}, `{"layout":"","source":"localectl"}`},
		{"undetected", system.Layout{}, `{"layout":"","source":""}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The store is never reached by this route.
			h := New(nil, fstest.MapFS{}, port, func(context.Context) system.Layout { return tt.layout }, nil)
			r := httptest.NewRequest("GET", "http://127.0.0.1:4242/api/layout", nil)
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
