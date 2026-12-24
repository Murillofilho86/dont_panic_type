package main

import (
	"io/fs"
	"net"
	"strings"
	"testing"

	"dont-panic-type/web"
)

func TestListen(t *testing.T) {
	tests := []struct {
		addr string
		ok   bool
	}{
		{"127.0.0.1:0", true},
		{"localhost:0", true},
		{"0.0.0.0:0", false},
		{":0", false},
		{"192.168.1.10:0", false},
		{"example.com:80", false},
		{"[::1]:0", false},
		{"127.0.0.1", false},
		{"127.0.0.1:nope", false},
	}
	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			ln, err := listen(tt.addr)
			if (err == nil) != tt.ok {
				t.Fatalf("listen(%q) error = %v, want ok = %v", tt.addr, err, tt.ok)
			}
			if err != nil {
				return
			}
			defer ln.Close()
			if got := ln.Addr().(*net.TCPAddr); !got.IP.IsLoopback() || got.Port == 0 {
				t.Errorf("bound %v", got)
			}
		})
	}
}

func TestListenBusyPort(t *testing.T) {
	busy, err := listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()

	ln, err := listen(busy.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if ln.Addr().String() == busy.Addr().String() {
		t.Errorf("got the busy address %v", ln.Addr())
	}
}

func TestNewGenerator(t *testing.T) {
	tests := []struct {
		name, model string
		env         map[string]string
		wantErr     string // empty means the model is accepted
	}{
		{"defaults", "", nil, ""},
		{"Claude model", "claude-haiku-5-5", nil, ""},
		{"not a Claude model", "gpt-4", nil, "invalid -model"},
		{"bad LLM_MODEL", "", map[string]string{"LLM_MODEL": "gpt-4"}, "LLM_MODEL"},
		{"-model wins over LLM_MODEL", "claude-haiku-5-5", map[string]string{"LLM_MODEL": "gpt-4"}, ""},
		{"model of another provider", "gpt-4", map[string]string{"LLM_PROVIDER": "opencode"}, ""},
		{"OpenRouter model", "", map[string]string{"LLM_API_KEY": "sk-or-v1-fake", "LLM_MODEL": "vendor/model:free"}, ""},
		{"unknown provider", "", map[string]string{"LLM_PROVIDER": "nope"}, "unknown LLM_PROVIDER"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, name := range []string{"LLM_API_KEY", "LLM_PROVIDER", "LLM_MODEL", "LLM_BASE_URL",
				"ANTHROPIC_API_KEY", "OPENCODE_API_KEY", "OPENROUTER_API_KEY"} {
				t.Setenv(name, tt.env[name])
			}
			gen, err := newGenerator(tt.model)
			if tt.wantErr == "" {
				if err != nil || gen == nil {
					t.Fatalf("got %v, %v", gen, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestEmbeddedFiles(t *testing.T) {
	tests := []struct {
		path     string
		embedded bool
	}{
		{"index.html", true},
		{"css", true},
		{"js", true},
		{"fonts/README.txt", true},
		{"test", false},
		{"embed.go", false},
	}
	for _, tt := range tests {
		_, err := fs.Stat(web.Files, tt.path)
		if (err == nil) != tt.embedded {
			t.Errorf("%s: stat error = %v, want embedded = %v", tt.path, err, tt.embedded)
		}
	}
}
