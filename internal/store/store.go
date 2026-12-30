// Package store persists the résumé, library and sessions in one JSON file.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// ErrNotFound is returned when no text has the requested id, and ErrNoSession when
// no session matches.
var (
	ErrNotFound  = errors.New("text not found")
	ErrNoSession = errors.New("session not found")
)

// Text is a practice text saved in the library.
type Text struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Body    string `json:"body"`
	Level   string `json:"level,omitempty"`   // set on generated texts
	Input   string `json:"input,omitempty"`   // topic or question of a generated text
	Context string `json:"context,omitempty"` // what a generated text is for, if given
	Created string `json:"created,omitempty"` // RFC3339; empty on texts older than this field
	Points  string `json:"points,omitempty"`  // key points to say, one per line
	CameUp  bool   `json:"cameUp,omitempty"`  // the interview asked about it
	Plan    Plan   `json:"plan,omitzero"`
}

// Plan is where a text is in the interview plan (SPEC 3.6). The day it is due is
// calculated from it, and never saved.
type Plan struct {
	On     bool   `json:"on,omitempty"`
	Passed int    `json:"passed,omitempty"` // stages passed
	Last   string `json:"last,omitempty"`   // YYYY-MM-DD of the last review
	Retry  bool   `json:"retry,omitempty"`  // that review was not passed
}

// Session is the result of one typing session. Sessions of older versions have
// none of TextID, Kind, Level, Stage, Keyboard, Warmup and KeyStats.
type Session struct {
	Date     string `json:"date"`
	Title    string `json:"title"`
	TextID   string `json:"textId,omitempty"` // empty if the text is not in the library
	Kind     string `json:"kind,omitempty"`   // that of the text, "builtin" or "check"
	Level    string `json:"level,omitempty"`
	Stage    string `json:"stage,omitempty"`    // how much of the text was visible; empty means "full"
	Asked    int    `json:"asked,omitempty"`    // hidden words, or key points, to recall
	Recalled int    `json:"recalled,omitempty"` // those recalled
	Spoken   int    `json:"spoken,omitempty"`   // seconds the answer was then said aloud
	Natural  int    `json:"natural,omitempty"`  // how natural that sounded, 1 to 5
	Keyboard string `json:"keyboard,omitempty"` // the help of the on-screen keyboard: "mistake" or "off"; empty means always shown
	Targets  string `json:"targets,omitempty"`  // the keys a drill trained, separated by spaces
	Warmup   string `json:"warmup,omitempty"`   // the words typed as a warm-up before the text, separated by spaces
	// The goal set before a full text, one or the other, and the number the user
	// expected to recall; a pointer, because 0 is an answer.
	GoalWPM      int                `json:"goalWpm,omitempty"`
	GoalAccuracy float64            `json:"goalAccuracy,omitempty"`
	Predicted    *int               `json:"predicted,omitempty"`
	Layout       string             `json:"layout"`
	WPM          float64            `json:"wpm"`
	Accuracy     float64            `json:"accuracy"`
	Seconds      float64            `json:"seconds"`
	Keys         map[string]int     `json:"keys"`
	Words        map[string]int     `json:"words"`
	KeyStats     map[string]KeyStat `json:"keyStats,omitempty"`
}

// KeyStat is how one expected character went in a session (SPEC 2.6).
type KeyStat struct {
	Typed  int     `json:"typed"`  // times it came up
	Missed int     `json:"missed"` // times its first try was wrong
	MS     float64 `json:"ms"`     // total time of the timed strokes
	Timed  int     `json:"timed"`
}

// Data is the content of the data file.
type Data struct {
	CV            string    `json:"cv"`
	InterviewDate string    `json:"interviewDate,omitempty"` // YYYY-MM-DD
	Texts         []Text    `json:"texts"`
	Sessions      []Session `json:"sessions"`
}

// Store reads and writes the data file. It is safe for concurrent use.
// The file is read again on every operation, so a file that got corrupted
// (or was changed by another instance) is never overwritten from stale memory.
type Store struct {
	mu   sync.Mutex
	path string
}

// DefaultDir returns $XDG_DATA_HOME/dont-panic-type, with ~/.local/share as fallback.
func DefaultDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(base) { // the XDG spec says to ignore relative paths
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "dont-panic-type"), nil
}

// Open prepares the data directory and fails if the existing data file is unusable.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "data.json")}
	if _, err := s.read(); err != nil {
		return nil, err
	}
	if err := os.Chmod(s.path, 0o600); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

// Data returns everything that is stored. Slices and maps are never nil.
func (s *Store) Data() (*Data, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

// SetCV replaces the résumé.
func (s *Store) SetCV(cv string) error {
	return s.update(func(d *Data) error {
		d.CV = cv
		return nil
	})
}

// SetInterviewDate sets the date of the interview, or removes it if empty.
func (s *Store) SetInterviewDate(date string) error {
	return s.update(func(d *Data) error {
		d.InterviewDate = date
		return nil
	})
}

// AddText saves a text under a new id and returns it.
func (s *Store) AddText(t Text) (Text, error) {
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		return Text{}, err
	}
	t.ID = hex.EncodeToString(id)
	t.Created = time.Now().Format(time.RFC3339)
	err := s.update(func(d *Data) error {
		d.Texts = append(d.Texts, t)
		return nil
	})
	return t, err
}

// UpdateText replaces the title and body of a text and returns it as stored. kind
// says whether a text of the user is prose or code. It is ignored if empty, and on
// generated texts, which are the ones with a level. Nil points keep those saved.
func (s *Store) UpdateText(id, title, body, kind string, points *string) (Text, error) {
	return s.EditText(id, func(t *Text) {
		t.Title, t.Body = title, body
		if points != nil {
			t.Points = *points
		}
		if kind != "" && t.Level == "" {
			t.Kind = kind
		}
	})
}

// EditText applies change to the text with this id and returns it as stored.
func (s *Store) EditText(id string, change func(*Text)) (Text, error) {
	var saved Text
	err := s.update(func(d *Data) error {
		i := slices.IndexFunc(d.Texts, func(t Text) bool { return t.ID == id })
		if i < 0 {
			return ErrNotFound
		}
		change(&d.Texts[i])
		saved = d.Texts[i]
		return nil
	})
	return saved, err
}

// DeleteText removes a text from the library.
func (s *Store) DeleteText(id string) error {
	return s.update(func(d *Data) error {
		i := slices.IndexFunc(d.Texts, func(t Text) bool { return t.ID == id })
		if i < 0 {
			return ErrNotFound
		}
		d.Texts = slices.Delete(d.Texts, i, i+1)
		return nil
	})
}

// Speak records that the answer of a session was said aloud: for how long, and how
// natural it sounded, or 0 if not rated. A session is known by its date and text.
func (s *Store) Speak(date, textID string, seconds, natural int) error {
	return s.update(func(d *Data) error {
		for i := len(d.Sessions) - 1; i >= 0; i-- {
			if d.Sessions[i].Date == date && d.Sessions[i].TextID == textID {
				d.Sessions[i].Spoken, d.Sessions[i].Natural = seconds, natural
				return nil
			}
		}
		return ErrNoSession
	})
}

// AddSession appends a session result and returns it as stored. also changes the
// rest of the data in the same write.
func (s *Store) AddSession(session Session, also ...func(*Data)) (Session, error) {
	if session.Keys == nil {
		session.Keys = map[string]int{}
	}
	if session.Words == nil {
		session.Words = map[string]int{}
	}
	err := s.update(func(d *Data) error {
		d.Sessions = append(d.Sessions, session)
		for _, change := range also {
			change(d)
		}
		return nil
	})
	return session, err
}

func (s *Store) update(change func(*Data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.read()
	if err != nil {
		return err
	}
	if err := change(d); err != nil {
		return err
	}
	return s.write(d)
}

func (s *Store) read() (*Data, error) {
	var d *Data
	b, err := os.ReadFile(s.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		d = &Data{}
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(b, &d); err != nil {
			return nil, fmt.Errorf("corrupt data file %s: %w", s.path, err)
		}
		if d == nil {
			return nil, fmt.Errorf("corrupt data file %s: not a JSON object", s.path)
		}
	}

	if d.Texts == nil {
		d.Texts = []Text{}
	}
	if d.Sessions == nil {
		d.Sessions = []Session{}
	}
	for i := range d.Sessions {
		if d.Sessions[i].Keys == nil {
			d.Sessions[i].Keys = map[string]int{}
		}
		if d.Sessions[i].Words == nil {
			d.Sessions[i].Words = map[string]int{}
		}
	}
	return d, nil
}

// write replaces the data file atomically.
func (s *Store) write(d *Data) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(s.path), "data-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails harmlessly after the rename
	defer f.Close()

	if err := f.Chmod(0o600); err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), s.path)
}
