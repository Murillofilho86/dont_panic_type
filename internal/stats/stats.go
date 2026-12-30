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

	week           = 7 * 24 * time.Hour
	recentSessions = 20 // the sessions that say what is weak now
	weight         = 20 // strokes at the average rate added to each key; docs/BACKLOG.md, ADR-4
	minTimed       = 20 // timed strokes before the speed of a key means something
	maxSlow        = 5
	drillWindow    = 5 // counted sessions compared before and after a drill
)

// WeakKey is a key with how often it came up and how often its first try was
// wrong. Score ranks it.
type WeakKey struct {
	Name   string  `json:"name"`
	Typed  int     `json:"typed"`
	Missed int     `json:"missed"`
	Score  float64 `json:"score"`
}

// SlowKey is a key with its average time in milliseconds.
type SlowKey struct {
	Name string  `json:"name"`
	MS   float64 `json:"ms"`
}

// WeakWord is a word with the number of errors made on it.
type WeakWord struct {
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

// Drilled is a key that a drill trained, with the percent of times its first try
// was wrong before the last such drill and after it.
type Drilled struct {
	Name    string   `json:"name"`
	Before  *float64 `json:"before"`  // null if the key did not come up
	After   *float64 `json:"after"`   // null until there are five sessions, or if it did not come up
	Missing int      `json:"missing"` // sessions still to type until there are five
}

// Report is what GET /api/stats answers. Sessions and Seconds cover every
// session, Drilled all prose, and the rest only the counted ones.
type Report struct {
	Sessions    int        `json:"sessions"`
	Seconds     float64    `json:"seconds"`
	Counted     int        `json:"counted"`
	AvgWPM      float64    `json:"avgWpm"`
	BestWPM     float64    `json:"bestWpm"`
	AvgAccuracy float64    `json:"avgAccuracy"`
	Trend       *Trend     `json:"trend"` // null without a level, and until both weeks have a session
	Daily       []Day      `json:"daily"`
	WeakKeys    []WeakKey  `json:"weakKeys"`
	SlowKeys    []SlowKey  `json:"slowKeys"`
	AvgKeyMS    float64    `json:"avgKeyMs"` // average time of a key, to compare the slow ones with
	WeakWords   []WeakWord `json:"weakWords"`
	Drilled     []Drilled  `json:"drilled"` // the key drilled last first
}

// Options chooses what a report covers.
type Options struct {
	Days  int    // only the last Days days; 0 means every session
	Top   int    // weak keys and words to list; 0 means DefaultTop
	Level string // a level of prose, Code, or "" for all prose
	// Keyboard is the help the sessions of the averages, the chart and the trend were typed
	// with: one of Helps, or "" for any. Weak keys and words ignore it.
	Keyboard string
	Now      time.Time // the present; the zero value means time.Now()
}

// Code is the kind of a session on source code, and the Level that selects them.
const Code = "code"

// Helps are the values of Options.Keyboard. Always is the help of a session that has none
// saved. The others are those of Session.Keyboard.
var Helps = []string{"always", "mistake", "off"}

// withHelp returns the sessions typed with a help of the keyboard; all of them if help is "".
func withHelp(sessions []store.Session, help string) []store.Session {
	if help == "" {
		return sessions
	}
	var out []store.Session
	for _, s := range sessions {
		if s.Keyboard == help || help == "always" && s.Keyboard == "" {
			out = append(out, s)
		}
	}
	return out
}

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
	r := Report{Daily: []Day{}}
	if o.Level != "" { // different levels do not compare
		r.Trend = trend(withHelp(counted(sessions, o.Level), o.Keyboard), o.Now)
	}

	selected := inWindow(sessions, o.Days, o.Now)
	r.Sessions = len(selected)
	for _, s := range selected {
		r.Seconds += s.Seconds
	}
	selected = counted(selected, o.Level)
	compared := withHelp(selected, o.Keyboard)
	r.Counted = len(compared)
	var wpm, acc float64
	days := map[string]*Day{}
	for _, s := range compared {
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

	recent := Recent(selected, o.Level)
	r.WeakKeys = WeakKeys(recent, o.Top, nil)
	r.SlowKeys, r.AvgKeyMS = slowKeys(recent)
	r.WeakWords = WeakWords(recent, o.Top, nil)
	r.Drilled = drills(sessions)
	r.Drilled = r.Drilled[:min(len(r.Drilled), o.Top)]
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

// Recent returns the last 20 counted sessions of a level, oldest first. They say
// more about the present than the whole history does.
func Recent(sessions []store.Session, level string) []store.Session {
	list := counted(sessions, level)
	slices.SortStableFunc(list, byDate)
	return list[max(0, len(list)-recentSessions):]
}

func byDate(a, b store.Session) int {
	at := func(s store.Session) time.Time {
		t, _ := time.Parse(time.RFC3339, s.Date) // an unreadable date counts as the oldest
		return t
	}
	return at(a).Compare(at(b))
}

// drills compares each drilled key over the five counted sessions of prose before
// its last drill and the five after it. Sessions without KeyStats say nothing.
func drills(sessions []store.Session) []Drilled {
	sessions = slices.Clone(sessions)
	slices.SortStableFunc(sessions, byDate)
	var compared []store.Session // counted, oldest first
	at := map[string]int{}       // how many of them came before the last drill of a key
	var order []string           // the keys, the one drilled last first
	for _, s := range sessions {
		if s.Kind == "drill" {
			targets := strings.Fields(s.Targets)
			order = append(targets, slices.DeleteFunc(order, func(key string) bool { return slices.Contains(targets, key) })...)
			for _, key := range targets {
				at[key] = len(compared)
			}
		} else if len(s.KeyStats) > 0 && len(counted([]store.Session{s}, "")) > 0 {
			compared = append(compared, s)
		}
	}
	out := []Drilled{}
	for _, key := range order {
		i := at[key]
		after := compared[i:min(i+drillWindow, len(compared))]
		d := Drilled{Name: key, Before: missPercent(compared[max(0, i-drillWindow):i], key), Missing: drillWindow - len(after)}
		if d.Missing == 0 {
			d.After = missPercent(after, key)
		}
		out = append(out, d)
	}
	return out
}

// missPercent is nil if the key did not come up.
func missPercent(sessions []store.Session, key string) *float64 {
	k := keyTotals(sessions)[key]
	if k.Typed == 0 {
		return nil
	}
	percent := round1(100 * float64(k.Missed) / float64(k.Typed))
	return &percent
}

// DrillDue reports whether a drill is worth offering today: none was typed yet,
// and a key other than Space is missed more often than the average of all keys.
func DrillDue(sessions []store.Session, now time.Time) bool {
	today := now.Format(time.DateOnly)
	if slices.ContainsFunc(sessions, func(s store.Session) bool {
		t, err := time.Parse(time.RFC3339, s.Date)
		return err == nil && s.Kind == "drill" && t.Format(time.DateOnly) == today
	}) {
		return false
	}
	total := keyTotals(Recent(sessions, ""))
	var typed, missed int
	for _, k := range total {
		typed += k.Typed
		missed += k.Missed
	}
	for name, k := range total {
		// missed/typed of the key above that of all keys, without dividing
		if len(name) == 1 && name > " " && name <= "~" && k.Missed*typed > missed*k.Typed {
			return true
		}
	}
	return false
}

func keyTotals(sessions []store.Session) map[string]store.KeyStat {
	total := map[string]store.KeyStat{}
	for _, s := range sessions {
		for name, k := range s.KeyStats {
			t := total[name]
			t.Typed += k.Typed
			t.Missed += k.Missed
			t.MS += k.MS
			t.Timed += k.Timed
			total[name] = t
		}
	}
	return total
}

// WeakKeys ranks the n keys missed most often, ties in alphabetical order. The
// score is the miss rate, pulled towards the average of all keys while the key
// was typed only a few times: one miss in one try says little. Sessions without
// KeyStats add nothing. keep, if not nil, drops the names it rejects.
func WeakKeys(sessions []store.Session, n int, keep func(string) bool) []WeakKey {
	total := keyTotals(sessions)
	var typed, missed int
	for _, k := range total {
		typed += k.Typed
		missed += k.Missed
	}
	average := float64(missed) / float64(max(typed, 1))
	out := []WeakKey{}
	for name, k := range total {
		if k.Missed > 0 && k.Typed > 0 && (keep == nil || keep(name)) {
			score := (float64(k.Missed) + weight*average) / (float64(k.Typed) + weight)
			out = append(out, WeakKey{name, k.Typed, k.Missed, score})
		}
	}
	slices.SortFunc(out, func(a, b WeakKey) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), strings.Compare(a.Name, b.Name))
	})
	return out[:min(len(out), n)]
}

// slowKeys returns the slowest keys, among those above the average time of all
// keys, and that average in milliseconds.
func slowKeys(sessions []store.Session) ([]SlowKey, float64) {
	total := keyTotals(sessions)
	var ms float64
	var timed int
	for _, k := range total {
		ms += k.MS
		timed += k.Timed
	}
	average := math.Round(ms / float64(max(timed, 1)))
	out := []SlowKey{}
	for name, k := range total {
		if k.Timed < minTimed {
			continue
		}
		if ms := math.Round(k.MS / float64(k.Timed)); ms > average {
			out = append(out, SlowKey{name, ms})
		}
	}
	slices.SortFunc(out, func(a, b SlowKey) int {
		return cmp.Or(cmp.Compare(b.MS, a.MS), strings.Compare(a.Name, b.Name))
	})
	return out[:min(len(out), maxSlow)], average
}

// WeakWords lists the n words with most errors, ties in alphabetical order.
// keep, if not nil, drops the words it rejects.
func WeakWords(sessions []store.Session, n int, keep func(string) bool) []WeakWord {
	total := map[string]int{}
	for _, s := range sessions {
		for name, errs := range s.Words {
			total[name] += errs
		}
	}
	out := []WeakWord{}
	for name, errs := range total {
		if name != "" && errs > 0 && (keep == nil || keep(name)) {
			out = append(out, WeakWord{name, errs})
		}
	}
	slices.SortFunc(out, func(a, b WeakWord) int {
		return cmp.Or(cmp.Compare(b.Errors, a.Errors), strings.Compare(a.Name, b.Name))
	})
	return out[:min(len(out), n)]
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }
