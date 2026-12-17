// Command dont-panic-type runs the local typing trainer.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"syscall"
	"time"

	"dont-panic-type/internal/server"
	"dont-panic-type/internal/store"
	"dont-panic-type/internal/system"
	"dont-panic-type/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7777", "loopback address; a random port is used if busy")
	noOpen := flag.Bool("no-open", false, "do not open the browser")
	flag.Parse()
	if err := run(*addr, !*noOpen); err != nil {
		log.Fatalf("dont-panic-type: %v", err)
	}
}

func run(addr string, open bool) error {
	dir, err := store.DefaultDir()
	if err != nil {
		return err
	}
	st, err := store.Open(dir)
	if err != nil {
		return err
	}
	ln, err := listen(addr)
	if err != nil {
		return err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	fmt.Println(url)
	if open {
		openBrowser(url)
	}
	srv := &http.Server{
		Handler:           server.New(st, web.Files, port, system.DetectLayout),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.Serve(ln)
}

// listen binds addr on the IPv4 loopback, falling back to a random port if busy.
// Only the two host names accepted by the server's Host guard are allowed.
func listen(addr string) (net.Listener, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("invalid -addr: %w", err)
	}
	if host != "127.0.0.1" && host != "localhost" {
		return nil, fmt.Errorf("invalid -addr %q: the host must be 127.0.0.1 or localhost", addr)
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", port))
	if errors.Is(err, syscall.EADDRINUSE) {
		ln, err = net.Listen("tcp4", "127.0.0.1:0")
	}
	return ln, err
}

// openBrowser is best effort: the URL has already been printed.
func openBrowser(url string) {
	cmd := exec.Command("xdg-open", url)
	// Own process group, so Ctrl+C on the app does not also close the browser.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		log.Printf("cannot open the browser: %v", err)
		return
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("cannot open the browser: %v", err)
		}
	}()
}
