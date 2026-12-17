package system

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// colorLine matches `name = "#rrggbb"`, with either quote or none, and an
// optional comment. It is the pattern of the Omarchy shell (Commons/Color.qml).
// Nothing else is accepted, so no other file content can reach the page's CSS.
var colorLine = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+)\s*=\s*(?:"(#[0-9A-Fa-f]{6})"|'(#[0-9A-Fa-f]{6})'|(#[0-9A-Fa-f]{6}))\s*(?:#.*)?$`)

// themeTokens lists, for each CSS token, the colors.toml names that can give
// it, the first one found winning. The order is that of omarchy-theme-color,
// which accepts short names and ANSI colorN palettes besides the semantic ones.
var themeTokens = []struct {
	token string
	names []string
}{
	{"background", []string{"background", "bg", "color0"}},
	{"dark-background", []string{"dark_background", "dark_bg"}},
	{"darker-background", []string{"darker_background", "darker_bg"}},
	{"lighter-background", []string{"lighter_background", "lighter_bg", "background", "bg", "color0"}},
	{"foreground", []string{"foreground", "fg", "color7"}},
	{"bright-foreground", []string{"bright_foreground", "bright_fg", "color15", "foreground", "fg", "color7"}},
	{"muted", []string{"muted", "color8", "dark_foreground", "dark_fg", "foreground", "fg", "color7"}},
	{"accent", []string{"accent", "color4", "blue"}},
	{"magenta", []string{"magenta", "color5", "purple"}},
	{"green", []string{"green", "color2"}},
	{"yellow", []string{"yellow", "color3"}},
	{"red", []string{"red", "color1"}},
}

// Theme returns the colors of the active Omarchy theme, keyed by CSS token name
// without "--". It is empty, never nil, if there is no theme to read.
func Theme() map[string]string {
	home, err := os.UserHomeDir()
	if err != nil {
		return map[string]string{}
	}
	// Omarchy uses this path under HOME, whatever XDG_STATE_HOME says.
	file, err := os.ReadFile(filepath.Join(home, ".local/state/omarchy/current/theme/colors.toml"))
	if err != nil {
		return map[string]string{}
	}
	return themeColors(file)
}

// themeColors maps the contents of colors.toml to the CSS tokens.
func themeColors(file []byte) map[string]string {
	found := map[string]string{}
	for _, line := range strings.Split(string(file), "\n") {
		if m := colorLine.FindStringSubmatch(line); m != nil {
			found[m[1]] = m[2] + m[3] + m[4] // only one of the three matched
		}
	}
	colors := map[string]string{}
	for _, t := range themeTokens {
		for _, name := range t.names {
			if color, ok := found[name]; ok {
				colors[t.token] = color
				break
			}
		}
	}
	// As Omarchy does, shade the background for the panels a theme leaves out,
	// so that they never keep the default colors under another theme's text.
	if bg, ok := colors["background"]; ok {
		// Omarchy's 25% and 50% suit dark themes. On a light one they turn the
		// panels grey under dark text, so shade it much less.
		dark, darker := uint64(25), uint64(50)
		if isLight(bg) {
			dark, darker = 5, 10
		}
		if colors["dark-background"] == "" {
			colors["dark-background"] = darken(bg, dark)
		}
		if colors["darker-background"] == "" {
			colors["darker-background"] = darken(bg, darker)
		}
	}
	return colors
}

// isLight reports whether a valid #rrggbb color is closer to white than black.
func isLight(color string) bool {
	rgb, _ := strconv.ParseUint(color[1:], 16, 32) // cannot fail: colorLine checked it
	return 299*(rgb>>16&0xff)+587*(rgb>>8&0xff)+114*(rgb&0xff) > 128*1000
}

// darken mixes percent of black into a valid #rrggbb color.
func darken(color string, percent uint64) string {
	rgb, _ := strconv.ParseUint(color[1:], 16, 32) // cannot fail: colorLine checked it
	mix := func(shift int) uint64 {
		return ((rgb>>shift&0xff)*(100-percent) + 50) / 100
	}
	return fmt.Sprintf("#%02x%02x%02x", mix(16), mix(8), mix(0))
}
