package system

import (
	"context"
	"testing"
)

func TestNoDeadKeysIsReportedAsABNT2(t *testing.T) {
	tests := []struct{ command, output string }{
		{"hyprctl", `{"keyboards":[{"main":true,"active_keymap":"Portuguese (Brazil, no dead keys)"}]}`},
		{"localectl", "X11 Layout: br\nX11 Variant: nodeadkeys\n"},
	}
	for _, tt := range tests {
		run := func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == tt.command {
				return []byte(tt.output), nil
			}
			return nil, context.Canceled
		}
		got := detectLayout(context.Background(), run, func(string) string { return "" })
		if got.Layout != abnt2 || !got.NoDeadKeys {
			t.Errorf("%s: got %+v, want abnt2 with no dead keys", tt.command, got)
		}
	}
}
