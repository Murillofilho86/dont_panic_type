// Package stats turns the saved sessions into numbers for charts: progress by
// day, a trend, and the keys and words that cause most errors. It only reads;
// nothing here is stored.
package stats

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"

	"dont-panic-type/internal/store"
)

const (
	// DefaultTop is how many weak keys and words a report lists.
	DefaultTop = 10
	week       = 7 * 24 * time.Hour
)

// Weak is a key or word with the number of errors made on it.
type Weak struct {
	Name   string `json:"name"`
	Errors int    `json:"errors"`
}

// Day is the average of the counted sessions of one calendar day.
type Day struct {
	Date     string  `json:"date"` // YYYY-MM-DD, in the zone the session was saved with
	Sessions int     `json:"sessions"`
	WPM      float64 `json:"wpm"`
	Accuracy float64 `json:"accuracy"`
	Seconds  float64 `json:"seconds"`
}

// Trend compares the last 7 days with the 7 days before. A positive number
// means the typist improved.
type Trend struct {
	WPM      float64 `json:"wpm"`
	Accuracy float64 `json:"accuracy"`
}

// Report is what GET /api/stats answers. Sessions and Seconds cover every
// session, and the rest only the counted ones.
type Report struct {
	Sessions    int     `json:"sessions"`
	Seconds     float64 `json:"seconds"`
	Counted     int     `json:"counted"`
	AvgWPM      float64 `json:"avgWpm"`
	BestWPM     float64 `json:"bestWpm"`
	AvgAccuracy float64 `json:"avgAccuracy"`
	Trend       *Trend  `json:"trend"` // null without a level, and until both weeks have a session
	Daily       []Day   `json:"daily"`
	WeakKeys    []Weak  `json:"weakKeys"`
	WeakWords   []Weak  `json:"weakWords"`
}

// Options chooses what a report covers.
type Options struct {
	Days  int       // only the last Days days; 0 means every session
	Top   int       // weak keys and words to list; 0 means DefaultTop
	Level string    // a level of prose, Code, or "" for all prose
	Now   time.Time // the present; the zero value means time.Now()
}

// Code is the kind of a session on source code, and the Level that selects them.
const Code = "code"

// counted returns the full-text sessions of a level that are not drills. Those
// are the ones that can be compared. web/js/progress.js has the same rule.
func counted(sessions []store.Session, level string) []store.Session {
	var out []store.Session
	for _, s := range sessions {
		full := s.Stage == "" || s.Stage == "full"
		prose := s.Kind != Code && (level == "" || s.Level == level)
		if full && s.Kind != "drill" && (prose || s.Kind == Code && level == Code) {
			out = append(out, s)
		}
	}
	return out
}

// Build summarises sessions. Sessions with a date that cannot be read count in
// the totals, but not in the daily series, the trend or a window of days.
func Build(sessions []store.Session, o Options) Report {
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	if o.Top <= 0 {
		o.Top = DefaultTop
	}
	r := Report{Daily: []Day{}, WeakKeys: []Weak{}, WeakWords: []Weak{}}
	if o.Level != "" { // different levels do not compare
		r.Trend = trend(counted(sessions, o.Level), o.Now)
	}

	selected := inWindow(sessions, o.Days, o.Now)
	r.Sessions = len(selected)
	for _, s := range selected {
		r.Seconds += s.Seconds
	}
	selected = counted(selected, o.Level)
	r.Counted = len(selected)
	var wpm, acc float64
	days := map[string]*Day{}
	for _, s := range selected {
		wpm += s.WPM
		acc += s.Accuracy
		r.BestWPM = max(r.BestWPM, s.WPM)
		t, err := time.Parse(time.RFC3339, s.Date)
		if err != nil {
			continue
		}
		key := t.Format("2006-01-02")
		d := days[key]
		if d == nil {
			d = &Day{Date: key}
			days[key] = d
		}
		d.Sessions++
		d.WPM += s.WPM
		d.Accuracy += s.Accuracy
		d.Seconds += s.Seconds
	}
	if r.Counted > 0 {
		r.AvgWPM = round1(wpm / float64(r.Counted))
		r.AvgAccuracy = round1(acc / float64(r.Counted))
	}
	r.Seconds = round1(r.Seconds)
	r.BestWPM = round1(r.BestWPM)
	for _, d := range days {
		d.WPM = round1(d.WPM / float64(d.Sessions))
		d.Accuracy = round1(d.Accuracy / float64(d.Sessions))
		d.Seconds = round1(d.Seconds)
		r.Daily = append(r.Daily, *d)
	}
	slices.SortFunc(r.Daily, func(a, b Day) int { return strings.Compare(a.Date, b.Date) })

	r.WeakKeys = Top(Count(selected, func(s store.Session) map[string]int { return s.Keys }), o.Top, nil)
	r.WeakWords = Top(Count(selected, func(s store.Session) map[string]int { return s.Words }), o.Top, nil)
	return r
}

// inWindow returns the sessions of the last days days, or all of them if days is 0.
func inWindow(sessions []store.Session, days int, now time.Time) []store.Session {
	if days <= 0 {
		return sessions
	}
	from := now.AddDate(0, 0, -days)
	var out []store.Session
	for _, s := range sessions {
		if t, err := time.Parse(time.RFC3339, s.Date); err == nil && t.After(from) && !t.After(now) {
			out = append(out, s)
		}
	}
	return out
}

func trend(sessions []store.Session, now time.Time) *Trend {
	var last, before []store.Session
	for _, s := range sessions {
		t, err := time.Parse(time.RFC3339, s.Date)
		switch {
		case err != nil || t.After(now):
		case t.After(now.Add(-week)):
			last = append(last, s)
		case t.After(now.Add(-2 * week)):
			before = append(before, s)
		}
	}
	if len(last) == 0 || len(before) == 0 {
		return nil
	}
	l, b := average(last), average(before)
	return &Trend{WPM: round1(l.WPM - b.WPM), Accuracy: round1(l.Accuracy - b.Accuracy)}
}

func average(sessions []store.Session) (a struct{ WPM, Accuracy float64 }) {
	for _, s := range sessions {
		a.WPM += s.WPM
		a.Accuracy += s.Accuracy
	}
	n := float64(len(sessions))
	a.WPM, a.Accuracy = a.WPM/n, a.Accuracy/n
	return a
}

// Recent returns the last n sessions, which say more about the present than
// the whole history does.
func Recent(sessions []store.Session, n int) []store.Session {
	return sessions[max(0, len(sessions)-n):]
}

// Count adds up the errors that pick returns for each session.
func Count(sessions []store.Session, pick func(store.Session) map[string]int) map[string]int {
	total := map[string]int{}
	for _, s := range sessions {
		for name, n := range pick(s) {
			if n > 0 {
				total[name] += n
			}
		}
	}
	return total
}

// Top lists the n entries with most errors, ties in alphabetical order. keep, if
// not nil, drops the names it rejects before counting.
func Top(counts map[string]int, n int, keep func(string) bool) []Weak {
	out := []Weak{}
	for name, errs := range counts {
		if name != "" && errs > 0 && (keep == nil || keep(name)) {
			out = append(out, Weak{name, errs})
		}
	}
	slices.SortFunc(out, func(a, b Weak) int {
		return cmp.Or(cmp.Compare(b.Errors, a.Errors), strings.Compare(a.Name, b.Name))
	})
	return out[:min(len(out), n)]
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }
