package system

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// hyprDevices follows the template of `hyprctl devices -j`: the main keyboard
// is not the first one, and the others carry a different keymap.
func hyprDevices(mainKeymap string) string {
	const keyboard = `    {
        "address": "0x%x",
        "name": "%s",
        "rules": "",
        "model": "",
        "layout": "us,br",
        "variant": "",
        "options": "compose:caps",
        "active_layout_index": 0,
        "active_keymap": "%s",
        "capsLock": false,
        "numLock": false,
        "main": %t
    }`
	return `{
"mice": [
    {
        "address": "0x1",
        "name": "some-mouse",
        "defaultSpeed": 0.00000,
        "scrollFactor": -1.00
    }
],
"keyboards": [
` + fmt.Sprintf(keyboard, 2, "power-button", "English (UK)", false) + ",\n" +
		fmt.Sprintf(keyboard, 3, "at-translated-set-2-keyboard", mainKeymap, true) + `
],
"tablets": [],
"touch": [],
"switches": []
}
`
}

func setxkbmap(layout, variant string) string {
	s := "rules:      evdev\nmodel:      pc105\nlayout:     " + layout + "\n"
	if variant != "" {
		s += "variant:    " + variant + "\n"
	}
	return s + "options:    compose:caps\n"
}

func localectl(layout, variant string) string {
	s := "System Locale: LANG=en_US.UTF-8\n    VC Keymap: us\n   X11 Layout: " + layout + "\n    X11 Model: pc105+inet\n"
	if variant != "" {
		s += "  X11 Variant: " + variant + "\n"
	}
	return s + "  X11 Options: terminate:ctrl_alt_bksp\n"
}

func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestParse(t *testing.T) {
	tests := []struct {
		name   string
		parse  func([]byte) (string, bool)
		out    string
		layout string
		ok     bool
	}{
		{"hyprland US", parseHyprland, hyprDevices("English (US)"), "us", true},
		{"hyprland US intl", parseHyprland, hyprDevices("English (US, intl., with dead keys)"), "us-intl", true},
		{"hyprland ABNT2", parseHyprland, hyprDevices("Portuguese (Brazil)"), "abnt2", true},
		{"hyprland ABNT2 no dead keys", parseHyprland, hyprDevices("Portuguese (Brazil, no dead keys)"), abnt2NoDead, true},
		{"hyprland AltGr intl", parseHyprland, hyprDevices("English (intl., with AltGr dead keys)"), "", true},
		{"hyprland Dvorak", parseHyprland, hyprDevices("English (Dvorak)"), "", true},
		{"hyprland empty keymap", parseHyprland, hyprDevices(""), "", false},
		{"hyprland no main keyboard", parseHyprland, `{"keyboards":[{"active_keymap":"English (US)","main":false}]}`, "", false},
		{"hyprland no keyboards", parseHyprland, `{"keyboards":[]}`, "", false},
		{"hyprland not JSON", parseHyprland, "HYPRLAND_INSTANCE_SIGNATURE not set! (is hyprland running?)\n", "", false},

		{"x11 US", parseSetxkbmap, setxkbmap("us", ""), "us", true},
		{"x11 US intl", parseSetxkbmap, setxkbmap("us", "intl"), "us-intl", true},
		{"x11 ABNT2", parseSetxkbmap, setxkbmap("br", "abnt2"), "abnt2", true},
		{"x11 first of two", parseSetxkbmap, setxkbmap("br,us", ",intl"), "abnt2", true},
		{"x11 variant of the first", parseSetxkbmap, setxkbmap("us,br", "intl,"), "us-intl", true},
		{"x11 unsupported", parseSetxkbmap, setxkbmap("de", ""), "", true},
		{"x11 unsupported variant", parseSetxkbmap, setxkbmap("us", "dvorak"), "", true},
		{"x11 empty", parseSetxkbmap, "", "", false},

		{"localectl US", parseLocalectl, localectl("us", ""), "us", true},
		{"localectl US intl", parseLocalectl, localectl("us", "intl"), "us-intl", true},
		{"localectl ABNT2", parseLocalectl, localectl("br", ""), "abnt2", true},
		{"localectl unset variant", parseLocalectl, localectl("br", "(unset)"), "abnt2", true},
		{"localectl unsupported", parseLocalectl, localectl("fr", ""), "", true},
		{"localectl unset layout", parseLocalectl, localectl("(unset)", ""), "", false},
		{"localectl n/a layout", parseLocalectl, localectl("n/a", ""), "", false},
		{"localectl no X11 lines", parseLocalectl, "System Locale: LANG=en_US.UTF-8\n    VC Keymap: us\n", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layout, ok := tt.parse([]byte(tt.out))
			if layout != tt.layout || ok != tt.ok {
				t.Errorf("got %q, %v; want %q, %v", layout, ok, tt.layout, tt.ok)
			}
		})
	}
}

func TestDetectLayout(t *testing.T) {
	const (
		hypr  = "hyprctl devices -j"
		x11   = "setxkbmap -query"
		local = "localectl status"
	)
	x11Env := map[string]string{"XDG_SESSION_TYPE": "x11", "DISPLAY": ":0"}
	wayland := map[string]string{"XDG_SESSION_TYPE": "wayland", "DISPLAY": ":0", "WAYLAND_DISPLAY": "wayland-1"}

	tests := []struct {
		name  string
		env   map[string]string
		tools map[string]string // a command not listed here fails
		want  Layout
		calls []string
	}{
		{
			"hyprland wins", wayland,
			map[string]string{hypr: hyprDevices("Portuguese (Brazil)"), local: localectl("us", "")},
			Layout{"abnt2", "hyprland", false}, []string{hypr},
		},
		{
			"unsupported answer still decides", wayland,
			map[string]string{hypr: hyprDevices("German"), local: localectl("us", "")},
			Layout{"", "hyprland", false}, []string{hypr},
		},
		{
			"x11 session", x11Env,
			map[string]string{x11: setxkbmap("us", "intl"), local: localectl("us", "")},
			Layout{"us-intl", "x11", false}, []string{hypr, x11},
		},
		{
			"wayland skips setxkbmap", wayland,
			map[string]string{x11: setxkbmap("de", ""), local: localectl("br", "")},
			Layout{"abnt2", "localectl", false}, []string{hypr, local},
		},
		{
			"unusable output is skipped", x11Env,
			map[string]string{hypr: "not json", x11: "", local: localectl("us", "")},
			Layout{"us", "localectl", false}, []string{hypr, x11, local},
		},
		{
			"nothing answers", x11Env, nil,
			Layout{}, []string{hypr, x11, local},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
				if _, ok := ctx.Deadline(); !ok {
					t.Errorf("%s runs without a timeout", name)
				}
				command := strings.Join(append([]string{name}, args...), " ")
				calls = append(calls, command)
				out, ok := tt.tools[command]
				if !ok {
					return nil, errors.New("not available")
				}
				return []byte(out), nil
			}
			if got := detectLayout(context.Background(), run, env(tt.env)); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if !reflect.DeepEqual(calls, tt.calls) {
				t.Errorf("ran %q, want %q", calls, tt.calls)
			}
		})
	}
}

func TestIsX11(t *testing.T) {
	tests := []struct {
		name, session, display, wayland string
		want                            bool
	}{
		{"x11", "x11", ":0", "", true},
		{"wayland with XWayland", "wayland", ":0", "wayland-1", false},
		{"wayland without its variables", "wayland", ":0", "", false},
		{"startx", "tty", ":0", "", true},
		{"unset type", "", ":0", "", true},
		{"unset type under wayland", "", ":0", "wayland-1", false},
		{"console", "tty", "", "", false},
	}
	for _, tt := range tests {
		vars := map[string]string{"XDG_SESSION_TYPE": tt.session, "DISPLAY": tt.display, "WAYLAND_DISPLAY": tt.wayland}
		if got := isX11(env(vars)); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
