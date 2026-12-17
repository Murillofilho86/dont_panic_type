// Package system detects facts about the desktop the app runs on.
package system

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Supported keyboard layouts.
const (
	us     = "us"
	usIntl = "us-intl"
	abnt2  = "abnt2"
	// abnt2NoDead is internal: it is reported as abnt2 with NoDeadKeys set.
	abnt2NoDead = "abnt2-nodeadkeys"
)

// commandTimeout bounds each detection command.
const commandTimeout = time.Second

// Layout is the configured keyboard layout and the tool that reported it.
type Layout struct {
	Layout string `json:"layout"` // empty if unsupported or undetected
	Source string `json:"source"` // empty if no tool answered
	// NoDeadKeys marks a variant whose accent keys type at once.
	NoDeadKeys bool `json:"noDeadKeys,omitempty"`
}

// runner runs a command and returns its standard output.
type runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// DetectLayout asks the desktop tools for the configured keyboard layout.
func DetectLayout(ctx context.Context) Layout {
	return detectLayout(ctx, output, os.Getenv)
}

func output(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = commandTimeout // do not wait on a pipe held by a grandchild
	return cmd.Output()
}

// detectLayout tries each source in order. A source that is missing, fails or
// reports no layout is skipped; the first one that answers decides.
func detectLayout(ctx context.Context, run runner, getenv func(string) string) Layout {
	sources := []struct {
		source  string
		enabled bool
		parse   func([]byte) (layout string, ok bool)
		command []string
	}{
		{"hyprland", true, parseHyprland, []string{"hyprctl", "devices", "-j"}},
		{"x11", isX11(getenv), parseSetxkbmap, []string{"setxkbmap", "-query"}},
		{"localectl", true, parseLocalectl, []string{"localectl", "status"}},
	}
	for _, s := range sources {
		if !s.enabled {
			continue
		}
		cmdCtx, cancel := context.WithTimeout(ctx, commandTimeout)
		out, err := run(cmdCtx, s.command[0], s.command[1:]...)
		cancel()
		if err != nil {
			continue
		}
		if layout, ok := s.parse(out); ok {
			if layout == abnt2NoDead {
				return Layout{Layout: abnt2, Source: s.source, NoDeadKeys: true}
			}
			return Layout{Layout: layout, Source: s.source}
		}
	}
	return Layout{}
}

// isX11 reports an X11 session. A Wayland session also sets DISPLAY (XWayland),
// and startx leaves XDG_SESSION_TYPE as "tty".
func isX11(getenv func(string) string) bool {
	switch getenv("XDG_SESSION_TYPE") {
	case "x11":
		return true
	case "wayland":
		return false
	}
	return getenv("DISPLAY") != "" && getenv("WAYLAND_DISPLAY") == ""
}

// parseHyprland reads the active keymap of the main keyboard.
func parseHyprland(out []byte) (string, bool) {
	var devices struct {
		Keyboards []struct {
			ActiveKeymap string `json:"active_keymap"`
			Main         bool   `json:"main"`
		} `json:"keyboards"`
	}
	if err := json.Unmarshal(out, &devices); err != nil {
		return "", false
	}
	for _, k := range devices.Keyboards {
		if k.Main && k.ActiveKeymap != "" {
			return classifyKeymap(k.ActiveKeymap), true
		}
	}
	return "", false
}

// parseSetxkbmap reads the output of setxkbmap -query.
func parseSetxkbmap(out []byte) (string, bool) {
	f := fields(out)
	return classifyXKB(f["layout"], f["variant"])
}

// parseLocalectl reads the X11 settings of localectl status.
func parseLocalectl(out []byte) (string, bool) {
	f := fields(out)
	return classifyXKB(f["X11 Layout"], f["X11 Variant"])
}

// fields splits "name: value" lines.
func fields(out []byte) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		if name, value, ok := strings.Cut(line, ":"); ok {
			m[strings.TrimSpace(name)] = strings.TrimSpace(value)
		}
	}
	return m
}

// classifyKeymap maps an XKB description, as listed in evdev.lst.
func classifyKeymap(description string) string {
	switch description {
	case "English (US)":
		return us
	case "English (US, intl., with dead keys)":
		return usIntl
	case "Portuguese (Brazil)":
		return abnt2
	case "Portuguese (Brazil, no dead keys)":
		return abnt2NoDead
	}
	return ""
}

// classifyXKB maps XKB layout and variant lists such as "us,br" and "intl,".
// The active group is unknown here, so the first one counts. ok is false when
// no layout is configured.
func classifyXKB(layouts, variants string) (string, bool) {
	layout, _, _ := strings.Cut(layouts, ",")
	variant, _, _ := strings.Cut(variants, ",")
	switch layout {
	case "", "(unset)", "n/a":
		return "", false
	}
	if variant == "(unset)" || variant == "n/a" {
		variant = ""
	}
	switch layout + "/" + variant {
	case "us/":
		return us, true
	case "us/intl":
		return usIntl, true
	case "br/", "br/abnt2":
		return abnt2, true
	case "br/nodeadkeys":
		return abnt2NoDead, true
	}
	return "", true
}
