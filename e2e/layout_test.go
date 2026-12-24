//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Answers of the fake tools, shaped like the real ones.
func hyprctl(keymap string) string {
	return `{"mice":[],"keyboards":[{"name":"power-button","main":false,"active_keymap":"German"},` +
		`{"name":"keyboard","main":true,"active_keymap":"` + keymap + `"}]}`
}

func setxkbmap(layout, variant string) string {
	return "rules:      evdev\nmodel:      pc105\nlayout:     " + layout + "\nvariant:    " + variant + "\n"
}

func localectl(layout string) string {
	return "System Locale: LANG=en_US.UTF-8\n    VC Keymap: us\n   X11 Layout: " + layout + "\n    X11 Model: pc105\n"
}

// fake replaces the answers of the fake tools; a tool not listed is unavailable.
func fake(t *testing.T, xdg string, tools map[string]string) {
	t.Helper()
	dir := fakeSystem(xdg)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, answer := range tools {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(answer), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	keymapUS    = "English (US)"
	keymapIntl  = "English (US, intl., with dead keys)"
	keymapABNT2 = "Portuguese (Brazil)"
)

func TestLayoutAPI(t *testing.T) {
	x11 := []string{"XDG_SESSION_TYPE=x11", "WAYLAND_DISPLAY=", "DISPLAY=:99"}
	startx := []string{"XDG_SESSION_TYPE=tty", "WAYLAND_DISPLAY=", "DISPLAY=:99"}
	tests := []struct {
		name  string
		env   []string
		tools map[string]string
		want  string
	}{
		{"hyprland US", nil, map[string]string{"hyprctl": hyprctl(keymapUS)}, `"us","source":"hyprland"`},
		{"hyprland US intl", nil, map[string]string{"hyprctl": hyprctl(keymapIntl)}, `"us-intl","source":"hyprland"`},
		{"hyprland ABNT2", nil, map[string]string{"hyprctl": hyprctl(keymapABNT2)}, `"abnt2","source":"hyprland"`},
		{"hyprland before localectl", nil, map[string]string{"hyprctl": hyprctl(keymapABNT2), "localectl": localectl("us")},
			`"abnt2","source":"hyprland"`},
		{"x11", x11, map[string]string{"setxkbmap": setxkbmap("us", "intl"), "localectl": localectl("br")},
			`"us-intl","source":"x11"`},
		{"startx", startx, map[string]string{"setxkbmap": setxkbmap("br", "abnt2")}, `"abnt2","source":"x11"`},
		{"wayland ignores setxkbmap", nil, map[string]string{"setxkbmap": setxkbmap("us", ""), "localectl": localectl("br")},
			`"abnt2","source":"localectl"`},
		{"hyprctl without Hyprland", nil, map[string]string{
			"hyprctl": "HYPRLAND_INSTANCE_SIGNATURE not set! (is hyprland running?)\n", "localectl": localectl("us")},
			`"us","source":"localectl"`},
		{"a hanging tool is given up", nil, map[string]string{"hyprctl.hang": "", "localectl": localectl("br")},
			`"abnt2","source":"localectl"`},
		{"unsupported decides", nil, map[string]string{"hyprctl": hyprctl("German"), "localectl": localectl("us")},
			`"","source":"hyprland"`},
		{"unsupported localectl", nil, map[string]string{"localectl": localectl("fr")}, `"","source":"localectl"`},
		{"no tool", nil, nil, `"","source":""`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			xdg := t.TempDir()
			fake(t, xdg, tt.tools)
			a := startEnv(t, xdg, tt.env)
			began := time.Now()
			got := a.do(t, "GET", "/api/layout", "", 200)
			if want := `{"layout":` + tt.want + "}\n"; got != want {
				t.Errorf("got %s, want %s", got, want)
			}
			if d := time.Since(began); d > 4*time.Second {
				t.Errorf("answered after %v", d)
			}
		})
	}
	a := start(t, t.TempDir())
	if res := a.send(t, "GET", "/api/layout", "", "evil.example", ""); res.status != 403 {
		t.Errorf("foreign host: status %d", res.status)
	}
	a.do(t, "POST", "/api/layout", "", 405)
}

// How a character is typed: the highlighted keys, the fingers that light up and
// whether it is a dead key. Taken from the XKB us, us(intl) and br symbols.
type stroke struct {
	char    byte
	keys    string
	fingers string
	dead    bool
}

const strokeText = `A ,"?/{~;`

var (
	strokesUS = []stroke{
		{'A', "KeyA ShiftRight", "lp rp", false},
		{' ', "Space", "rt", false},
		{',', "Comma", "rm", false},
		{'"', "Quote ShiftLeft", "lp rp", false},
		{'?', "Slash ShiftLeft", "lp rp", false},
		{'/', "Slash", "rp", false},
		{'{', "BracketLeft ShiftLeft", "lp rp", false},
		{'~', "Backquote ShiftRight", "lp rp", false},
		{';', "Semicolon", "rp", false},
	}
	strokesIntl = withDead(strokesUS, '"', '~')
	strokesABNT = []stroke{
		{'A', "KeyA ShiftRight", "lp rp", false},
		{' ', "Space", "rt", false},
		{',', "Comma", "rm", false},
		{'"', "Backquote ShiftRight", "lp rp", false},
		{'?', "IntlRo ShiftLeft", "lp rp", false},
		{'/', "IntlRo", "rp", false},
		{'{', "BracketRight ShiftLeft", "lp rp", false},
		{'~', "Quote", "rp", true},
		{';', "Slash", "rp", false},
	}
)

func withDead(strokes []stroke, dead ...byte) []stroke {
	out := slices.Clone(strokes)
	for i := range out {
		out[i].dead = slices.Contains(dead, out[i].char)
	}
	return out
}

func sorted(words string) string {
	s := strings.Fields(words)
	slices.Sort(s)
	return strings.Join(s, " ")
}

const (
	nextKeys      = `[...document.querySelectorAll('#keys .next')].map((k) => k.dataset.code).sort().join(' ')`
	activeFingers = `[...document.querySelectorAll('#hands .finger.active')].map((f) => f.dataset.finger).sort().join(' ')`
	// covers reports whether the finger is drawn over the lower half of the key,
	// where its tip rests: the hands are aligned with the keys on screen. A thumb may
	// rest anywhere along the space bar; other keys must be covered near the centre.
	covers = `((finger, code) => {
		const key = document.querySelector('#keys [data-code="' + code + '"]').getBoundingClientRect();
		const svg = document.getElementById('hands').getBoundingClientRect();
		const path = document.querySelector('#hands [data-finger="' + finger + '"]');
		const across = code === 'Space' ? Array.from({ length: 41 }, (_, i) => i / 40) : [0.5];
		return across.some((x) => path.isPointInFill(
			new DOMPoint(key.x + key.width * x - svg.x, key.y + key.height * 0.7 - svg.y)));
	})`
)

// Which finger presses each of the keys above.
var fingerOf = map[string]string{
	"KeyA": "lp", "ShiftLeft": "lp", "ShiftRight": "rp", "Comma": "rm", "Quote": "rp", "Slash": "rp",
	"BracketLeft": "rp", "BracketRight": "rp", "Backquote": "lp", "Semicolon": "rp", "IntlRo": "rp", "Space": "rt",
}

var homeKeys = map[string]string{
	"lp": "KeyA", "lr": "KeyS", "lm": "KeyD", "li": "KeyF", "ri": "KeyJ", "rm": "KeyK", "rr": "KeyL", "rp": "Semicolon",
}

// still turns transitions off, so that the hands are where they are headed.
func (b *browser) still() {
	b.t.Helper()
	b.call("Emulation.setEmulatedMedia",
		map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}}, nil)
}

func (b *browser) value(expression string) string {
	b.t.Helper()
	var s string
	b.eval(expression, &s)
	return s
}

func TestKeyboardHighlight(t *testing.T) {
	b := newPracticeBrowser(t)
	b.still()
	for _, l := range []struct {
		layout, keymap, name string
		strokes              []stroke
	}{
		{"us", keymapUS, "US", strokesUS},
		{"us-intl", keymapIntl, "US International", strokesIntl},
		{"abnt2", keymapABNT2, "ABNT2", strokesABNT},
	} {
		t.Run(l.layout, func(t *testing.T) {
			b.t = t
			xdg := t.TempDir()
			fake(t, xdg, map[string]string{"hyprctl": hyprctl(l.keymap)})
			a := open(t, b, xdg)
			defer a.stop()
			b.status("layout-status", l.name+" layout, detected by Hyprland.")
			b.ownText(l.layout, strokeText)
			b.practising(l.layout)
			b.status("layout-status", l.name+" layout, detected by Hyprland.")
			if got := b.text("#practice-text"); got != strokeText {
				t.Fatalf("practice text = %q", got)
			}
			// The hands are drawn on the first frame in which the keyboard is visible.
			b.wait(activeFingers + ` !== ''`)
			for _, s := range l.strokes {
				if got := b.value(nextKeys); got != sorted(s.keys) {
					t.Errorf("%c: highlighted %q, want %q", s.char, got, sorted(s.keys))
				}
				if got := b.value(activeFingers); got != s.fingers {
					t.Errorf("%c: active fingers %q, want %q", s.char, got, s.fingers)
				}
				for _, code := range strings.Fields(s.keys) {
					b.check(fmt.Sprintf(`%s(%q, %q)`, covers, fingerOf[code], code), fmt.Sprintf("%c: finger over %s", s.char, code))
				}
				if s.char == ' ' { // only a thumb works, so both hands are at rest
					for finger, code := range homeKeys {
						b.check(fmt.Sprintf(`%s(%q, %q)`, covers, finger, code), "resting "+finger+" over "+code)
					}
				}
				if s.char != ' ' && s.char != 'A' { // the keycap shows what is to be typed
					code := strings.Fields(s.keys)[0]
					b.check(fmt.Sprintf(`document.querySelector('#keys [data-code=%q]').textContent.includes(%q)`,
						code, string(s.char)), fmt.Sprintf("%c printed on %s", s.char, code))
				}
				hint := ""
				if s.dead {
					hint = string(s.char) + " is a dead key: press the key, then Space."
				}
				if got := b.text("#dead-hint"); got != hint {
					t.Errorf("%c: hint = %q, want %q", s.char, got, hint)
				}
				b.typeText(string(s.char))
			}
			b.saved()
			if got := sessions(t, xdg); len(got) != 1 || got[0].Layout != l.layout {
				t.Errorf("sessions = %+v, want layout %q", got, l.layout)
			}
			b.noErrors()
		})
	}
}

// chooseLayout picks an option of the selector, as the user would.
func (b *browser) chooseLayout(value string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`{ const s = document.getElementById('layout'); s.value = %q;
		s.dispatchEvent(new Event('change', { bubbles: true })); }`, value), nil)
}

const handsShown = `getComputedStyle(document.getElementById('hands')).display !== 'none'`

func (b *browser) settings(choice string, hands bool, status string) {
	b.t.Helper()
	b.status("layout-status", status)
	b.check(fmt.Sprintf(`document.getElementById('layout').value === %q`, choice), "selector shows "+choice)
	b.check(fmt.Sprintf(`document.getElementById('hands-toggle').checked === %t`, hands), "hands toggle")
}

const (
	hasKey  = `Boolean(document.querySelector('#keys [data-code="%s"]'))`
	noneMsg = "No supported layout detected, using US. Choose yours in the list."
)

func TestLayoutSettings(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	fake(t, xdg, map[string]string{"hyprctl": hyprctl(keymapABNT2)})
	first := open(t, b, xdg)

	b.settings("auto", true, "ABNT2 layout, detected by Hyprland.")
	b.ownText("Settings", "{a")
	b.practising("Settings")
	b.check(fmt.Sprintf(hasKey, "IntlRo"), "ABNT2 keyboard")
	b.check(handsShown, "hands are on by default")

	b.click("#hands-toggle")
	b.check("!("+handsShown+")", "hands turned off")
	b.check(`document.querySelector('#keys .next')`, "the key is still highlighted")
	b.chooseLayout("us-intl")
	b.settings("us-intl", false, "US International layout, chosen by you.")
	b.check("!("+fmt.Sprintf(hasKey, "IntlRo")+")", "US keyboard")
	b.check(nextKeys+` === 'BracketLeft ShiftLeft'`, "the highlight follows the choice")
	b.check(`document.cookie.includes('dpt-layout=us-intl') && document.cookie.includes('dpt-hands=off')`, "cookies")
	var jar struct {
		Cookies []struct {
			Name    string
			Session bool
		}
	}
	b.call("Network.getCookies", nil, &jar)
	if len(jar.Cookies) != 2 || jar.Cookies[0].Session || jar.Cookies[1].Session {
		t.Errorf("cookies do not outlive the browser: %+v", jar.Cookies)
	}

	// The first app still holds its port, so the second one cannot get it.
	second := open(t, b, xdg)
	if second.url == first.url {
		t.Fatalf("same port: %s", second.url)
	}
	first.stop()
	b.settings("us-intl", false, "US International layout, chosen by you.")
	b.ownText("Manual", "ab")
	b.practising("Manual")
	b.check("!("+handsShown+")", "hands stay off")
	b.typeText("ab")
	b.saved()
	if got := sessions(t, xdg); len(got) != 1 || got[0].Layout != "us-intl" {
		t.Errorf("sessions = %+v, want the chosen layout", got)
	}

	b.ownText("Again", "{a")
	b.practising("Again")
	b.chooseLayout("auto")
	b.settings("auto", false, "ABNT2 layout, detected by Hyprland.")
	b.click("#hands-toggle")
	b.check(handsShown, "hands turned on")
	third := open(t, b, xdg)
	second.stop()
	b.settings("auto", true, "ABNT2 layout, detected by Hyprland.")

	// Automatic looks again when a text is loaded.
	fake(t, xdg, map[string]string{"localectl": localectl("us")})
	b.ownText("Other layout", "ab")
	b.practising("Other layout")
	b.status("layout-status", "US layout, detected by localectl.")
	b.check("!("+fmt.Sprintf(hasKey, "IntlRo")+")", "US keyboard")

	// Unsupported, then nothing at all: US, and the user is told.
	for i, tools := range []map[string]string{{"hyprctl": hyprctl("German")}, nil} {
		fake(t, xdg, tools)
		b.ownText("Fallback", "ab")
		b.practising("Fallback")
		b.status("layout-status", noneMsg)
		b.check(`document.getElementById('layout-status').classList.contains('warning')`, "the fallback is a warning")
		b.typeText("ab")
		b.saved()
		if got := sessions(t, xdg); len(got) != i+2 || got[len(got)-1].Layout != "us" {
			t.Errorf("sessions = %+v, want layout us", got)
		}
	}

	// The browser is the last resort.
	m, _ := json.Marshal(map[string]string{"KeyQ": "q", "Semicolon": "ç", "Backslash": "]"})
	b.eval(fmt.Sprintf(`sessionStorage.setItem('layoutMap', %q)`, m), nil)
	b.reload()
	b.status("layout-status", "ABNT2 layout, detected by the browser.")
	b.check(`!document.getElementById('layout-status').classList.contains('warning')`, "no warning")
	b.check(fmt.Sprintf(hasKey, "IntlRo"), "ABNT2 keyboard")
	b.noErrors()
	third.stop()
}

// The next key may not exist on the keyboard being switched to.
func TestSwitchingAwayFromAnABNT2Key(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	fake(t, xdg, map[string]string{"hyprctl": hyprctl(keymapABNT2)})
	a := open(t, b, xdg)
	b.status("layout-status", "ABNT2 layout, detected by Hyprland.")
	for _, text := range []string{"/a", `\a`} { // IntlRo and IntlBackslash
		b.chooseLayout("abnt2")
		b.ownText("Switch", text)
		b.practising("Switch")
		b.wait(activeFingers + ` !== ''`)
		b.chooseLayout("us")
		b.check(`!document.querySelector('#keys [data-code="IntlRo"]')`, "US keyboard")
		want := map[string]string{"/a": "Slash", `\a`: "Backslash"}[text]
		if got := b.value(nextKeys); got != want {
			t.Errorf("%s after switching to US: highlighted %q, want %q", text, got, want)
		}
		b.noErrors()
	}
	a.stop()
}

// br(nodeadkeys) types ~ ^ ` at once, so there is nothing to press Space after.
func TestNoDeadKeyHintWithoutDeadKeys(t *testing.T) {
	b := newPracticeBrowser(t)
	xdg := t.TempDir()
	fake(t, xdg, map[string]string{"hyprctl": hyprctl("Portuguese (Brazil, no dead keys)")})
	a := open(t, b, xdg)
	b.wait(`document.getElementById('layout-status').textContent.includes('detected by Hyprland') ||
		document.getElementById('layout-status').classList.contains('warning')`)
	b.ownText("No dead keys", "~a")
	b.practising("No dead keys")
	if got := b.text("#dead-hint"); got != "" {
		t.Errorf("hint for ~ with no dead keys: %q", got)
	}
	b.noErrors()
	a.stop()
}

func TestLayoutViewport(t *testing.T) {
	b := newPracticeBrowser(t)
	b.still()
	xdg := t.TempDir()
	a := open(t, b, xdg)
	b.ownText(strings.Repeat("Long title ", 30), "~"+strings.Repeat(" several words of a long text", 30))
	b.practising("")
	for _, size := range []struct{ w, h int }{{900, 650}, {1366, 650}, {900, 900}} {
		b.call("Emulation.setDeviceMetricsOverride",
			map[string]any{"width": size.w, "height": size.h, "deviceScaleFactor": 1, "mobile": false}, nil)
		for _, layout := range []string{"auto", "us", "us-intl", "abnt2"} { // auto: the long warning
			what := fmt.Sprintf("%dx%d %s", size.w, size.h, layout)
			b.chooseLayout(layout)
			if layout == "auto" {
				b.status("layout-status", noneMsg)
			}
			b.eval(`(window.scrollTo(0, 0), true)`, nil)
			b.checkWidth(what)
			if size.w == 1366 { // so does a recall stage
				b.choose("stage", "letters")
				b.check(`document.getElementById('keyboard').getBoundingClientRect().bottom <= innerHeight`, what+": First letters fits")
				b.check(`(() => { const ask = document.getElementById('predict').getBoundingClientRect();
					const stage = document.getElementById('stage').getBoundingClientRect();
					return ask.height > 0 && ask.right < stage.left && ask.top < stage.bottom && ask.bottom > stage.top; })()`,
					what+": the question is beside the controls")
				b.checkWidth(what + ", First letters")
				b.choose("stage", "full")
			}
			if size.w == 1366 { // code shows more lines, and has to fit too
				b.check(`(() => { const view = document.getElementById('practice-text');
					view.classList.add('code');
					const fits = document.getElementById('keyboard').getBoundingClientRect().bottom <= innerHeight;
					view.classList.remove('code');
					return fits; })()`, what+": code fits")
			}
			if size.w == 1366 {
				var bottom float64
				b.eval(`document.getElementById('keyboard').getBoundingClientRect().bottom`, &bottom)
				if bottom > float64(size.h) {
					t.Errorf("%s: the keyboard ends at %.0fpx", what, bottom)
				}
				b.check(`document.getElementById('typing-area').getBoundingClientRect().top >= 0`, what+": text visible")
			}
			// Every keycap shows its whole caption.
			b.check(`[...document.querySelectorAll('#keys .key')].every((k) =>
				k.scrollWidth <= k.clientWidth && k.scrollHeight <= k.clientHeight)`, what+": captions fit")
		}
	}
	b.noErrors()

	// Control: a violation of the policy would have been reported above.
	b.eval(`{ const s = document.createElement('script'); s.textContent = '1'; document.body.append(s); }`, nil)
	b.eval(`1`, nil)
	if !strings.Contains(strings.Join(b.errors, "\n"), "Content Security Policy") {
		t.Errorf("CSP violations are not reported: %q", b.errors)
	}
	b.errors = nil
	a.stop()
}
