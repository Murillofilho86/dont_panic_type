package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func data(t *testing.T, s *Store) *Data {
	t.Helper()
	d, err := s.Data()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func checkMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("mode of %s = %o, want %o", path, got, want)
	}
}

func TestDefaultDir(t *testing.T) {
	tests := []struct {
		name, xdg, want string
	}{
		{"XDG set", "/tmp/xdg", "/tmp/xdg/dont-panic-type"},
		{"XDG empty", "", "/home/u/.local/share/dont-panic-type"},
		{"XDG relative is ignored", "rel/dir", "/home/u/.local/share/dont-panic-type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", "/home/u")
			t.Setenv("XDG_DATA_HOME", tt.xdg)
			got, err := DefaultDir()
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("DefaultDir() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOpenEmpty(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a", "b"))
	d := data(t, s)
	if d.CV != "" || d.Texts == nil || d.Sessions == nil || len(d.Texts)+len(d.Sessions) != 0 {
		t.Errorf("unexpected empty data: %#v", d)
	}
}

func TestPersistenceAndModes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dont-panic-type")
	s := open(t, dir)

	if err := s.SetCV("my cv"); err != nil {
		t.Fatal(err)
	}
	first, err := s.AddText(Text{ID: "client", Title: "one", Kind: "own", Body: "body"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.AddText(Text{Title: "two", Body: "body"})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == "" || first.ID == "client" || first.ID == second.ID {
		t.Errorf("bad ids %q and %q", first.ID, second.ID)
	}
	if err := s.DeleteText(first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddSession(Session{Title: "run", WPM: 42.5}); err != nil {
		t.Fatal(err)
	}

	d := data(t, open(t, dir)) // as after a restart
	if d.CV != "my cv" {
		t.Errorf("cv = %q", d.CV)
	}
	if len(d.Texts) != 1 || d.Texts[0] != second {
		t.Errorf("texts = %#v", d.Texts)
	}
	if len(d.Sessions) != 1 || d.Sessions[0].WPM != 42.5 || d.Sessions[0].Keys == nil || d.Sessions[0].Words == nil {
		t.Errorf("sessions = %#v", d.Sessions)
	}

	checkMode(t, dir, 0o700)
	checkMode(t, filepath.Join(dir, "data.json"), 0o600)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}
}

func TestOpenTightensModes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	open(t, dir)
	checkMode(t, dir, 0o700)
	checkMode(t, path, 0o600)
}

func TestDeleteUnknownText(t *testing.T) {
	s := open(t, t.TempDir())
	if err := s.DeleteText("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestCorruptFile(t *testing.T) {
	tests := []struct {
		name, content string
	}{
		{"empty", ""},
		{"garbage", "not json"},
		{"truncated", `{"cv":"a`},
		{"trailing data", `{} {}`},
		{"null", "null"},
		{"array", "[]"},
		{"wrong type", `{"texts":"x"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "data.json")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Open(dir); err == nil {
				t.Error("Open succeeded on a corrupt file")
			}

			// Corruption after startup must not be overwritten either.
			s := &Store{path: path}
			if err := s.SetCV("new"); err == nil {
				t.Error("SetCV succeeded on a corrupt file")
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.content {
				t.Errorf("file was overwritten: %q", got)
			}
		})
	}
}

func TestConcurrentWrites(t *testing.T) {
	s := open(t, t.TempDir())
	const n = 20
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.AddText(Text{Title: "t", Body: "b"}); err != nil {
				t.Error(err)
			}
			if _, err := s.Data(); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := len(data(t, s).Texts); got != n {
		t.Errorf("texts = %d, want %d", got, n)
	}
}

func TestUpdateText(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	saved, err := s.AddText(Text{Title: "T", Kind: "answer", Body: "B", Level: "advanced", Input: "Why?"})
	if err != nil {
		t.Fatal(err)
	}
	want := Text{ID: saved.ID, Title: "T2", Kind: "answer", Body: "B2", Level: "advanced", Input: "Why?", Created: saved.Created}
	tests := []struct {
		name, id string
		err      error
	}{
		{"existing", saved.ID, nil},
		{"unknown", "nope", ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.UpdateText(tt.id, "T2", "B2", "own", nil)
			if !errors.Is(err, tt.err) || (err == nil && got != want) {
				t.Fatalf("UpdateText() = %#v, %v", got, err)
			}
			// Reopened, as after a restart.
			if texts := data(t, open(t, dir)).Texts; len(texts) != 1 || texts[0] != want {
				t.Errorf("stored = %#v", texts)
			}
		})
	}
}

func TestTextCreated(t *testing.T) {
	s := open(t, t.TempDir())
	saved, err := s.AddText(Text{Title: "T", Body: "B", Created: "1999-01-01T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	at, err := time.Parse(time.RFC3339, saved.Created)
	if err != nil || time.Since(at).Abs() > time.Minute {
		t.Errorf("created = %q, want the present: %v", saved.Created, err)
	}
	edited, err := s.UpdateText(saved.ID, "T2", "B2", "", nil)
	if err != nil || edited.Created != saved.Created {
		t.Errorf("an edit changed the date from %q to %q: %v", saved.Created, edited.Created, err)
	}
}

// An own text can become code and back; TestUpdateText covers a generated one.
func TestUpdateTextKind(t *testing.T) {
	s := open(t, t.TempDir())
	saved, err := s.AddText(Text{Title: "T", Kind: "own", Body: "B"})
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ kind, want string }{{"code", "code"}, {"", "code"}, {"own", "own"}} {
		if got, err := s.UpdateText(saved.ID, "T", "B", step.kind, nil); err != nil || got.Kind != step.want {
			t.Errorf("kind %q: got %q, %v; want %q", step.kind, got.Kind, err, step.want)
		}
	}
}

// ADR-1: files of older versions open as they are, and their sessions keep their
// content when a newer one is added.
func TestSessionsOfOlderVersions(t *testing.T) {
	dir := t.TempDir()
	old := `{"date":"2026-01-02T03:04:05.000Z","title":"T","layout":"abnt2","wpm":42.5,"accuracy":96.1,"seconds":120,"keys":{"p":3},"words":{}}`
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(`{"sessions":[`+old+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := open(t, dir)
	added, err := s.AddSession(Session{Title: "new", TextID: "id", Kind: "topic", Level: "beginner", Stage: "full",
		KeyStats: map[string]KeyStat{"p": {Typed: 9, Missed: 1, MS: 1810.5, Timed: 6}}})
	if err != nil {
		t.Fatal(err)
	}
	got := data(t, open(t, dir)).Sessions
	if len(got) != 2 || !reflect.DeepEqual(got[1], added) || got[1].TextID != "id" {
		t.Fatalf("sessions = %+v", got)
	}
	if raw, err := json.Marshal(got[0]); err != nil || string(raw) != old {
		t.Errorf("old session = %s, want %s", raw, old)
	}
}

// ADR-1: a session without the keyboard help is accepted, and one with it is read back.
func TestSessionKeyboard(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	without, err := s.AddSession(Session{Title: "always"})
	if err != nil {
		t.Fatal(err)
	}
	with, err := s.AddSession(Session{Title: "less help", Keyboard: "mistake"})
	if err != nil {
		t.Fatal(err)
	}
	got := data(t, open(t, dir)).Sessions
	if len(got) != 2 || got[0].Keyboard != "" || got[1].Keyboard != "mistake" ||
		!reflect.DeepEqual(got[0], without) || !reflect.DeepEqual(got[1], with) {
		t.Fatalf("sessions = %+v", got)
	}
	if raw, err := json.Marshal(got[0]); err != nil || strings.Contains(string(raw), "keyboard") {
		t.Errorf("a session without help saved %s", raw)
	}
}

func TestSessionWarmup(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	if _, err := s.AddSession(Session{Title: "cold"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddSession(Session{Title: "warm", Warmup: "plan serve"}); err != nil {
		t.Fatal(err)
	}
	got := data(t, open(t, dir)).Sessions
	if len(got) != 2 || got[0].Warmup != "" || got[1].Warmup != "plan serve" {
		t.Fatalf("sessions = %+v", got)
	}
	if raw, err := json.Marshal(got[0]); err != nil || strings.Contains(string(raw), "warmup") {
		t.Errorf("a session without a warm-up saved %s", raw)
	}
}
