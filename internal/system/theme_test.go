package system

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// tokyoNight is an excerpt of Omarchy's tokyo-night/colors.toml.
const tokyoNight = `mode = "dark"

accent = "#7aa2f7"
selection = "#292e42"
muted = "#414868"

splash_accent = "#a8cd76"

background = "#1a1b26"
dark_background = "#13141c"
darker_background = "#0e0e14"
lighter_background = "#24283b"

foreground = "#a9b1d6"
dark_foreground = "#565f89"
bright_foreground = "#c0caf5"

red = "#f7768e"
yellow = "#e0af68"
green = "#9ece6a"
blue = "#7aa2f7"
magenta = "#ad8ee6"
bright_red = "#ff7a93"
`

var tokyoNightColors = map[string]string{
	"background":         "#1a1b26",
	"dark-background":    "#13141c",
	"darker-background":  "#0e0e14",
	"lighter-background": "#24283b",
	"foreground":         "#a9b1d6",
	"bright-foreground":  "#c0caf5",
	"muted":              "#414868",
	"accent":             "#7aa2f7",
	"magenta":            "#ad8ee6",
	"green":              "#9ece6a",
	"yellow":             "#e0af68",
	"red":                "#f7768e",
}

func TestThemeColors(t *testing.T) {
	tests := []struct {
		name string
		file string
		want map[string]string
	}{
		{"tokyo-night", tokyoNight, tokyoNightColors},
		{"empty", "", map[string]string{}},
		{"not a theme", "mode = \"dark\"\n[section]\ngold = \"#d9b56d\"\n", map[string]string{}},
		{"quotes, spaces, comments and CRLF",
			"  red='#AbCdEf'  # hot\r\ngreen = #00ff00\r\nyellow\t=\t\"#123456\"#x\r\n",
			map[string]string{"red": "#AbCdEf", "green": "#00ff00", "yellow": "#123456"}},
		{"commented out", "# red = \"#ff0000\"\n", map[string]string{}},
		{"invalid values", `
red = "red"
green = "#0f0"
yellow = "#12345g"
magenta = "#1234567"
accent = "rgb(1,2,3)"
muted = "#123456; } body { display: none"
foreground = "#123456") url(x)
background = "#123456'
`, map[string]string{}},
		{"last definition wins", "red = \"#111111\"\nred = \"#222222\"\n", map[string]string{"red": "#222222"}},
		{"invalid value falls back", "red = \"crimson\"\ncolor1 = \"#ff0000\"\n", map[string]string{"red": "#ff0000"}},
		{"semantic name beats ANSI name", "color1 = \"#111111\"\nred = \"#222222\"\n", map[string]string{"red": "#222222"}},
		{"only a background", `background = "#c86420"`, map[string]string{
			"background":         "#c86420",
			"dark-background":    "#964b18", // 25% black
			"darker-background":  "#643210", // 50% black
			"lighter-background": "#c86420",
		}},
		{"only a foreground", `foreground = "#eeeeee"`, map[string]string{
			"foreground":        "#eeeeee",
			"bright-foreground": "#eeeeee",
			"muted":             "#eeeeee",
		}},
		{"short names", `
bg = "#000000"
dark_bg = "#010101"
darker_bg = "#020202"
lighter_bg = "#030303"
fg = "#040404"
bright_fg = "#050505"
dark_fg = "#060606"
purple = "#070707"
`, map[string]string{
			"background":         "#000000",
			"dark-background":    "#010101",
			"darker-background":  "#020202",
			"lighter-background": "#030303",
			"foreground":         "#040404",
			"bright-foreground":  "#050505",
			"muted":              "#060606",
			"magenta":            "#070707",
		}},
		// The keys omarchy-theme-colors-from-alacritty writes.
		{"ANSI palette", `
accent = "#000004"
selection = "#cccccc"
background = "#ffffff"
foreground = "#000000"
color0 = "#ffffff"
color1 = "#000001"
color2 = "#000002"
color3 = "#000003"
color4 = "#000004"
color5 = "#000005"
color7 = "#000000"
color8 = "#000008"
color15 = "#000015"
`, map[string]string{
			"background":         "#ffffff",
			"dark-background":    "#f2f2f2", // a light theme is shaded less
			"darker-background":  "#e6e6e6",
			"lighter-background": "#ffffff",
			"foreground":         "#000000",
			"bright-foreground":  "#000015",
			"muted":              "#000008",
			"accent":             "#000004",
			"magenta":            "#000005",
			"green":              "#000002",
			"yellow":             "#000003",
			"red":                "#000001",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := themeColors([]byte(tt.file))
			if got == nil || !maps.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// TestThemeFile checks the path, and that the file is read on every call.
func TestThemeFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dir := filepath.Join(home, ".local/state/omarchy/current/theme")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, file string
		want       map[string]string
	}{
		{"no file", "", map[string]string{}},
		{"written", `red = "#ff0000"`, map[string]string{"red": "#ff0000"}},
		{"changed", `red = "#00ff00"`, map[string]string{"red": "#00ff00"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.file != "" {
				if err := os.WriteFile(filepath.Join(dir, "colors.toml"), []byte(tt.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := Theme(); got == nil || !maps.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
