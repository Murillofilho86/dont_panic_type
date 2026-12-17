package main

import (
	"io/fs"
	"net"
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
