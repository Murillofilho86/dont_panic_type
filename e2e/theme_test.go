//go:build e2e

package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// catppuccin-latte, as shipped by Omarchy, with a gold that must be ignored.
const latte = `mode = "light"
accent = "#1e66f5"
background = "#eff1f5"
dark_background = "#e3e4e8"
darker_background = "#d7d8dc"
lighter_background = "#dce0e8"
foreground = "#4c4f69"
bright_foreground = "#4c4f69"
muted = "#acb0be"
red = "#d20f39"
yellow = "#df8e1d"
green = "#40a02b"
magenta = "#ea76cb"
gold = "#000000"
`

const hostile = `background = "#000000; } body { display: none"
foreground = "url(http://evil.example/x)"
accent = "</style><script>alert(1)</script>"
red = "expression(alert(1))"
green = "#fff"
yellow = "#12345678"
muted = "var(--gold)"
`

// themeHome is a fake HOME with an Omarchy theme directory.
type themeHome struct{ dir, file string }

func newThemeHome(t *testing.T) themeHome {
	t.Helper()
	home := t.TempDir()
	theme := filepath.Join(home, ".local/state/omarchy/current/theme")
	if err := os.MkdirAll(theme, 0o700); err != nil {
		t.Fatal(err)
	}
	return themeHome{home, filepath.Join(theme, "colors.toml")}
}

// write replaces colors.toml; "" removes it.
func (h themeHome) write(t *testing.T, content string) {
	t.Helper()
	if err := os.RemoveAll(h.file); err != nil {
		t.Fatal(err)
	}
	if content != "" {
		if err := os.WriteFile(h.file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestThemeAPI(t *testing.T) {
	h := newThemeHome(t)
	a := startEnv(t, t.TempDir(), []string{"HOME=" + h.dir})
	get := func(name, want string) {
		t.Helper()
		if got := a.do(t, "GET", "/api/theme", "", 200); got != want+"\n" {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	const none = `{"colors":{}}`
	get("no file", none)
	h.write(t, latte)
	get("full", `{"colors":{"accent":"#1e66f5","background":"#eff1f5","bright-foreground":"#4c4f69",`+
		`"dark-background":"#e3e4e8","darker-background":"#d7d8dc","foreground":"#4c4f69","green":"#40a02b",`+
		`"lighter-background":"#dce0e8","magenta":"#ea76cb","muted":"#acb0be","red":"#d20f39","yellow":"#df8e1d"}}`)
	h.write(t, "accent = \"#ff8800\"\n")
	get("partial", `{"colors":{"accent":"#ff8800"}}`)
	h.write(t, hostile)
	get("hostile", none)
	h.write(t, "\x00\xff\xfe[[[=\n\"\n"+strings.Repeat("x", 1<<20))
	get("binary and huge", none)
	h.write(t, "")
	if err := os.Mkdir(h.file, 0o700); err != nil {
		t.Fatal(err)
	}
	get("a directory", none)

	// The theme may be a link to a theme directory.
	real := t.TempDir()
	if err := os.WriteFile(filepath.Join(real, "colors.toml"), []byte(`red = "#010203"`), 0o600); err != nil {
		t.Fatal(err)
	}
	theme := filepath.Dir(h.file)
	if err := os.RemoveAll(theme); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, theme); err != nil {
		t.Fatal(err)
	}
	get("linked theme", `{"colors":{"red":"#010203"}}`)

	if res := a.send(t, "GET", "/api/theme", "", "evil.example", ""); res.status != 403 {
		t.Errorf("foreign host: status %d", res.status)
	}
	a.do(t, "POST", "/api/theme", "", 405)
}

// faint lists the visible texts below the WCAG AA contrast of 4.5.
const faint = `(() => {
	const parse = (c) => c.match(/[\d.]+/g).map(Number);
	const lum = (c) => c.slice(0, 3).map((v) => v / 255)
		.map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
		.reduce((sum, v, i) => sum + v * [0.2126, 0.7152, 0.0722][i], 0);
	const background = (e) => {
		for (; e; e = e.parentElement) {
			const c = parse(getComputedStyle(e).backgroundColor);
			if (c.length < 4 || c[3] > 0) return c;
		}
	};
	return [...document.querySelectorAll('body *')].filter((e) => e.checkVisibility()
		&& !e.closest(':disabled, .visually-hidden, .hands, option, textarea')
		&& [...e.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim()))
	.flatMap((e) => {
		const style = getComputedStyle(e);
		const [a, b] = [lum(parse(e instanceof SVGElement ? style.fill : style.color)), lum(background(e))];
		const ratio = (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
		return ratio < 4.5 ? [e.tagName + '#' + e.id + '.' + e.getAttribute('class') + ' ' + ratio.toFixed(2)] : [];
	});
})()`

func (b *browser) readable(where string) {
	b.t.Helper()
	if got := b.list(faint); len(got) > 0 {
		b.t.Errorf("%s: hard to read: %v", where, got[:min(len(got), 12)])
	}
}

const (
	themeVars = `document.documentElement.style.cssText`
	pageColor = `getComputedStyle(document.body).backgroundColor`
)

func TestBrowserTheme(t *testing.T) {
	b := newPracticeBrowser(t)
	b.still()
	h := newThemeHome(t)
	h.write(t, latte)
	xdg := t.TempDir()
	seed(t, xdg, history())
	a := startEnv(t, xdg, []string{"HOME=" + h.dir})
	b.call("Page.navigate", map[string]any{"url": a.url}, nil)
	b.loaded()
	focus := func(content string) {
		t.Helper()
		h.write(t, content)
		b.eval(`window.dispatchEvent(new Event('focus'))`, nil)
	}
	gold := func() {
		t.Helper()
		b.check(`getComputedStyle(document.documentElement).getPropertyValue('--gold').trim() === '#d9b56d'`, "gold stays")
	}

	// A theme present at load is applied.
	b.wait(pageColor + ` === 'rgb(239, 241, 245)'`)
	b.check(`document.documentElement.style.colorScheme === 'light'`, "light scheme")
	gold()
	b.readable("light Texts")
	b.ownText("Light", "a{b c")
	b.practising("Light")
	b.typeText("ax")
	b.readable("light Practice with a wrong key")
	b.typeText("{b c")
	b.saved()
	b.readable("light Result")
	b.progressPage()
	b.dots(30)
	b.readable("light Progress")
	b.eval(`document.getElementById('chart').focus()`, nil)
	b.readable("light Progress with tooltip")

	// Changes are picked up on focus only.
	h.write(t, "accent = \"#ff8800\"\n")
	b.check(pageColor+` === 'rgb(239, 241, 245)'`, "nothing changes without focus")
	focus("accent = \"#ff8800\"\n")
	b.wait(pageColor + ` === 'rgb(26, 27, 38)'`)
	b.check(`document.documentElement.style.getPropertyValue('--accent') === '#ff8800'`, "partial theme")
	b.check(`!document.documentElement.style.getPropertyValue('--background')`, "old overrides are removed")
	gold()

	focus(latte)
	b.wait(pageColor + ` === 'rgb(239, 241, 245)'`)
	focus(hostile)
	b.wait(themeVars + ` === ''`)
	b.check(`getComputedStyle(document.body).display !== 'none'`, "no injected CSS")
	focus(latte)
	b.wait(pageColor + ` === 'rgb(239, 241, 245)'`)
	focus("")
	b.wait(themeVars + ` === ''`)
	b.check(pageColor+` === 'rgb(26, 27, 38)'`, "default colors again")
	gold()
	b.readable("default Progress")
	b.click(`a[data-page="texts"]`)
	b.readable("default Texts")
	b.noErrors()
}
