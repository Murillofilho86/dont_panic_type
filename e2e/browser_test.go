//go:build e2e

package e2e_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// browser drives headless Chromium with the DevTools protocol over
// --remote-debugging-pipe (NUL-terminated JSON on fds 3 and 4).
type browser struct {
	t       *testing.T
	in      *os.File
	msgs    chan message
	session string
	id      int
	errors  []string // console errors, exceptions and CSP violations
}

type message struct {
	ID        int             `json:"id,omitempty"`
	SessionID string          `json:"sessionId,omitempty"`
	Method    string          `json:"method,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     json.RawMessage `json:"error,omitempty"`
}

func newBrowser(t *testing.T) *browser {
	t.Helper()
	var path string
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome-stable"} {
		if p, err := exec.LookPath(name); err == nil {
			path = p
			break
		}
	}
	if path == "" {
		t.Skip("Chromium is not installed")
	}

	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	home, err := os.MkdirTemp("", "dont-panic-type-chromium-")
	if err != nil {
		t.Fatal(err)
	}
	// --no-sandbox: Chromium's sandbox cannot start inside containers or jails, and
	// this throwaway profile only ever loads the app under test.
	cmd := exec.Command(path, "--headless=new", "--no-sandbox", "--remote-debugging-pipe", "--user-data-dir="+home,
		"--no-first-run", "--disable-gpu", "--disable-extensions", "--disable-background-networking", "about:blank")
	cmd.Env = append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+home, "XDG_CACHE_HOME="+home)
	cmd.ExtraFiles = []*os.File{toChrome, fromChrome}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // so the helpers are stopped too
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()

	b := &browser{t: t, in: in, msgs: make(chan message, 1000)}
	go func() {
		defer close(b.msgs)
		r := bufio.NewReader(out)
		for {
			raw, err := r.ReadBytes(0)
			if err != nil {
				return
			}
			var m message
			if json.Unmarshal(raw[:len(raw)-1], &m) == nil {
				b.msgs <- m
			}
		}
	}()
	t.Cleanup(func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		in.Close()
		out.Close()
		for range 50 { // helpers may still be writing to the profile
			if os.RemoveAll(home) == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	})

	var target struct {
		TargetID string `json:"targetId"`
	}
	b.call("Target.createTarget", map[string]any{"url": "about:blank"}, &target)
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	b.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached)
	b.session = attached.SessionID
	for _, domain := range []string{"Page.enable", "Runtime.enable", "Log.enable"} {
		b.call(domain, nil, nil)
	}
	// What the browser knows about the keyboard would come from the host. It knows
	// nothing here, unless a test puts a layout map in sessionStorage.
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `Object.defineProperty(navigator, 'keyboard', {
		configurable: true,
		value: { getLayoutMap: async () => new Map(Object.entries(JSON.parse(sessionStorage.getItem('layoutMap') || '{}'))) },
	})`}, nil)
	return b
}

func (b *browser) send(method string, params any) int {
	b.t.Helper()
	b.id++
	m := message{ID: b.id, SessionID: b.session, Method: method}
	var err error
	if params != nil {
		if m.Params, err = json.Marshal(params); err != nil {
			b.t.Fatal(err)
		}
	}
	raw, err := json.Marshal(m)
	if err != nil {
		b.t.Fatal(err)
	}
	if _, err := b.in.Write(append(raw, 0)); err != nil {
		b.t.Fatal(err)
	}
	return b.id
}

// call sends a command and handles events until its reply arrives.
func (b *browser) call(method string, params, result any) {
	b.t.Helper()
	id := b.send(method, params)
	timeout := time.After(20 * time.Second)
	for {
		select {
		case m, ok := <-b.msgs:
			if !ok {
				b.t.Fatalf("%s: Chromium closed the pipe", method)
			}
			if m.ID != id {
				b.event(m)
				continue
			}
			if m.Error != nil {
				b.t.Fatalf("%s: %s", method, m.Error)
			}
			if result != nil {
				if err := json.Unmarshal(m.Result, result); err != nil {
					b.t.Fatal(err)
				}
			}
			return
		case <-timeout:
			b.t.Fatalf("%s: no reply", method)
		}
	}
}

func (b *browser) event(m message) {
	b.t.Helper()
	switch m.Method {
	case "Runtime.exceptionThrown":
		b.errors = append(b.errors, "exception: "+string(m.Params))
	case "Runtime.consoleAPICalled":
		var p struct{ Type string }
		_ = json.Unmarshal(m.Params, &p)
		if p.Type == "error" || p.Type == "warning" || p.Type == "assert" {
			b.errors = append(b.errors, "console: "+string(m.Params))
		}
	case "Log.entryAdded":
		var p struct {
			Entry struct{ Level, Source, Text, URL string }
		}
		_ = json.Unmarshal(m.Params, &p)
		if e := p.Entry; e.Level == "error" || e.Source == "security" {
			b.errors = append(b.errors, fmt.Sprintf("%s: %s %s", e.Source, e.Text, e.URL))
		}
	case "Page.javascriptDialogOpening":
		var p struct{ Type, Message string }
		_ = json.Unmarshal(m.Params, &p)
		if p.Type != "confirm" { // an alert would mean injected script ran
			b.errors = append(b.errors, "unexpected dialog: "+p.Message)
		}
		b.send("Page.handleJavaScriptDialog", map[string]any{"accept": true})
	}
}

// eval runs a JavaScript expression in the page and decodes its value into out.
func (b *browser) eval(expression string, out any) {
	b.t.Helper()
	var res struct {
		Result           struct{ Value json.RawMessage }
		ExceptionDetails json.RawMessage
	}
	b.call("Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true}, &res)
	if res.ExceptionDetails != nil {
		b.t.Fatalf("%s: %s", expression, res.ExceptionDetails)
	}
	if out != nil {
		if err := json.Unmarshal(res.Result.Value, out); err != nil {
			b.t.Fatalf("%s: %v", expression, err)
		}
	}
}

// wait polls until the expression is true.
func (b *browser) wait(expression string) {
	b.t.Helper()
	var ok bool
	for range 200 {
		b.eval("Boolean("+expression+")", &ok)
		if ok {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	var page string
	b.eval("document.body.innerText", &page)
	b.t.Fatalf("timed out waiting for %s\nbrowser errors: %q\npage:\n%s", expression, b.errors, page)
}

// loaded waits for a fresh document that has finished fetching the data.
func (b *browser) loaded() {
	b.t.Helper()
	b.wait(`!window.stale && document.getElementById('cv-fields')?.disabled === false`)
}

func (b *browser) reload() {
	b.t.Helper()
	b.eval(`window.stale = true`, nil)
	b.call("Page.reload", nil, nil)
	b.loaded()
}

func (b *browser) fill(id, value string) {
	b.t.Helper()
	v, _ := json.Marshal(value)
	b.eval(fmt.Sprintf(`{ const e = document.getElementById(%q); e.value = %s;
		e.dispatchEvent(new Event('input', { bubbles: true })); }`, id, v), nil)
}

func (b *browser) click(selector string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`document.querySelector(%q).click()`, selector), nil)
}

func (b *browser) status(id, want string) {
	b.t.Helper()
	b.wait(fmt.Sprintf(`document.getElementById(%q).textContent === %q`, id, want))
}

func (b *browser) chooseFile(path string) {
	b.t.Helper()
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		}
	}
	b.call("Runtime.evaluate", map[string]any{"expression": `document.getElementById('cv-file')`}, &res)
	b.call("DOM.setFileInputFiles", map[string]any{"objectId": res.Result.ObjectID, "files": []string{path}}, nil)
}

// checkWidth fails if anything on the current page sticks out of the viewport.
func (b *browser) checkWidth(page string) {
	b.t.Helper()
	var wide []string
	b.eval(`[...document.querySelectorAll('body *')]
		.filter((e) => e.checkVisibility() && e.getBoundingClientRect().right > innerWidth + 0.5)
		.map((e) => e.tagName + '#' + e.id + '.' + e.className)
		.concat(document.documentElement.scrollWidth > innerWidth ? ['page scrolls sideways'] : [])`, &wide)
	if len(wide) > 0 {
		b.t.Errorf("%s overflows the viewport: %v", page, wide)
	}
}

func TestBrowser(t *testing.T) {
	b := newBrowser(t)
	a := start(t, t.TempDir())
	b.call("Emulation.setDeviceMetricsOverride",
		map[string]any{"width": 900, "height": 700, "deviceScaleFactor": 1, "mobile": false}, nil)
	b.call("Page.navigate", map[string]any{"url": a.url}, nil)
	b.loaded()
	b.status("library-status", "Your library is empty.")

	// Résumé: typed, then loaded from a file.
	b.fill("cv", "Typed résumé")
	b.click("#cv-form button[type=submit]")
	b.status("cv-status", "Résumé saved.")
	dir := t.TempDir()
	for name, content := range map[string]string{"cv.pdf": "no", "cv.md": "# Résumé from a file\nGo developer"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b.chooseFile(filepath.Join(dir, "cv.pdf"))
	b.status("cv-status", "Error: Choose a .txt or .md file.")
	b.chooseFile(filepath.Join(dir, "cv.md"))
	b.status("cv-status", "File loaded but not saved yet. Review it, then save.")
	b.click("#cv-form button[type=submit]")
	b.status("cv-status", "Résumé saved.")

	// Own text: validation, then markup and long words that must stay inert and wrap.
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Error: Enter a title.")
	title := `<img src=x onerror=alert(1)>` + strings.Repeat("W", 200)
	b.fill("text-title", title)
	b.fill("text-body", strings.Repeat("y", 400))
	// Saving disables the fields; the keyboard focus must come back afterwards.
	var focused bool
	b.eval(`(document.querySelector('#text-form button[type=submit]').focus(), true)`, &focused)
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Saved to the library.")
	b.wait(`document.activeElement === document.querySelector('#text-form button[type=submit]')`)

	b.reload()
	b.wait(`document.getElementById('cv').value === '# Résumé from a file\nGo developer'`)
	b.wait(`document.querySelectorAll('#library li').length === 1`)
	var got string
	b.eval(`document.querySelector('#library h3').textContent`, &got)
	if got != title {
		t.Errorf("title after reload = %q", got)
	}
	b.wait(`!document.querySelector('#library img')`)
	b.checkWidth("Texts")
	for _, page := range []string{"practice", "progress"} {
		b.click(`a[data-page="` + page + `"]`)
		b.wait(`!document.getElementById('page-` + page + `').hidden && document.getElementById('page-texts').hidden`)
		b.checkWidth(page)
	}
	b.click(`a[data-page="texts"]`)
	b.wait(`!document.getElementById('page-texts').hidden`)

	b.click("#library button")
	b.status("library-status", "Text deleted. Your library is empty.")
	b.reload()
	b.status("library-status", "Your library is empty.")

	if len(b.errors) > 0 {
		t.Errorf("browser errors:\n%s", strings.Join(b.errors, "\n"))
	}
}
