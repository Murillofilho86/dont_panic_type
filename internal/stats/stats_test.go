package stats

import (
	"math"
	"reflect"
	"testing"
	"time"

	"dont-panic-type/internal/store"
)

var now = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func session(daysAgo int, wpm, acc float64, keys, words map[string]int) store.Session {
	return store.Session{
		Date: now.AddDate(0, 0, -daysAgo).Format(time.RFC3339),
		WPM:  wpm, Accuracy: acc, Seconds: 60, Keys: keys, Words: words,
	}
}

func TestBuildEmpty(t *testing.T) {
	r := Build(nil, Options{Now: now})
	if r.Sessions != 0 || r.Trend != nil || r.Daily == nil || r.WeakKeys == nil || r.WeakWords == nil {
		t.Errorf("report = %+v", r)
	}
}

func TestBuildTotalsAndDaily(t *testing.T) {
	sessions := []store.Session{
		session(2, 40, 90, map[string]int{"e": 3}, map[string]int{"the": 1}),
		session(2, 50, 96, map[string]int{"e": 1, "t": 2}, nil),
		session(0, 60, 98, map[string]int{",": 2}, map[string]int{"the": 2, "with": 2}),
		{Date: "garbage", WPM: 30, Accuracy: 80, Seconds: 30},
	}
	r := Build(sessions, Options{Now: now})
	if r.Sessions != 4 || r.Seconds != 210 || r.BestWPM != 60 || r.AvgWPM != 45 || r.AvgAccuracy != 91 {
		t.Errorf("totals = %+v", r)
	}
	wantDaily := []Day{
		{Date: "2026-12-19", Sessions: 2, WPM: 45, Accuracy: 93, Seconds: 120},
		{Date: "2026-12-21", Sessions: 1, WPM: 60, Accuracy: 98, Seconds: 60},
	}
	if !reflect.DeepEqual(r.Daily, wantDaily) {
		t.Errorf("daily = %+v", r.Daily)
	}
	if len(r.WeakKeys) != 0 || len(r.SlowKeys) != 0 || r.WeakKeys == nil || r.SlowKeys == nil {
		t.Errorf("sessions without key statistics were ranked: %+v %+v", r.WeakKeys, r.SlowKeys)
	}
	wantWords := []WeakWord{{"the", 3}, {"with", 2}}
	if !reflect.DeepEqual(r.WeakWords, wantWords) {
		t.Errorf("words = %+v", r.WeakWords)
	}
}

func TestBuildWindowAndTop(t *testing.T) {
	sessions := []store.Session{
		session(40, 10, 50, nil, map[string]int{"z": 9}),
		session(3, 20, 60, nil, map[string]int{"a": 1, "b": 2, "c": 3}),
		{Date: "garbage", WPM: 99, Accuracy: 99},
		session(-2, 99, 99, nil, nil), // in the future
	}
	r := Build(sessions, Options{Days: 30, Top: 2, Now: now})
	if r.Sessions != 1 || r.AvgWPM != 20 || len(r.Daily) != 1 {
		t.Errorf("window = %+v", r)
	}
	if want := []WeakWord{{"c", 3}, {"b", 2}}; !reflect.DeepEqual(r.WeakWords, want) {
		t.Errorf("words = %+v", r.WeakWords)
	}
	if all := Build(sessions, Options{Now: now}); all.Sessions != 4 {
		t.Errorf("sessions without a window = %d", all.Sessions)
	}
}

func TestTrend(t *testing.T) {
	tests := []struct {
		name     string
		sessions []store.Session
		want     *Trend
	}{
		{"improving", []store.Session{session(10, 40, 90, nil, nil), session(1, 50, 95, nil, nil), session(2, 52, 97, nil, nil)},
			&Trend{WPM: 11, Accuracy: 6}},
		{"getting worse", []store.Session{session(9, 50, 95, nil, nil), session(1, 45, 90, nil, nil)},
			&Trend{WPM: -5, Accuracy: -5}},
		{"only this week", []store.Session{session(1, 50, 95, nil, nil)}, nil},
		{"only before", []store.Session{session(10, 50, 95, nil, nil)}, nil},
		{"too old", []store.Session{session(30, 50, 95, nil, nil), session(1, 50, 95, nil, nil)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := range tt.sessions {
				tt.sessions[i].Level = "beginner"
			}
			got := Build(tt.sessions, Options{Level: "beginner", Now: now}).Trend
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("trend = %+v, want %+v", got, tt.want)
			}
			if all := Build(tt.sessions, Options{Now: now}).Trend; all != nil {
				t.Errorf("trend of all levels = %+v, want none", all)
			}
		})
	}
}

func TestWeakWords(t *testing.T) {
	sessions := []store.Session{{Words: map[string]int{"é": 5, "a": 2, "b": 1, "": 9, "z": 0, "-1": -3}}, {Words: map[string]int{"a": 3}}}
	got := WeakWords(sessions, 10, func(s string) bool { return s != "b" })
	if want := []WeakWord{{"a", 5}, {"é", 5}}; !reflect.DeepEqual(got, want) {
		t.Errorf("words = %+v", got)
	}
}

func TestRecent(t *testing.T) {
	var sessions []store.Session
	for i := range 25 { // newest first: the order in the file does not matter
		s := session(i, float64(i), 90, nil, nil)
		s.Level = "beginner"
		drill := s
		drill.Kind = "drill"
		sessions = append(sessions, s, drill)
	}
	got := Recent(sessions, "beginner")
	if len(got) != 20 || got[0].WPM != 19 || got[19].WPM != 0 || got[19].Kind == "drill" {
		t.Errorf("%d sessions, from %+v to %+v", len(got), got[0], got[len(got)-1])
	}
	if other := Recent(sessions, "advanced"); len(other) != 0 {
		t.Errorf("advanced = %+v", other)
	}
}

// ADR-4: the rate decides, not the count, and one try says little.
func TestWeakKeys(t *testing.T) {
	sessions := []store.Session{
		{KeyStats: map[string]store.KeyStat{"e": {Typed: 500, Missed: 15}, "q": {Typed: 10, Missed: 2}, "z": {Typed: 1, Missed: 1}}},
		{KeyStats: map[string]store.KeyStat{"e": {Typed: 500, Missed: 15}, "q": {Typed: 20, Missed: 4}, "x": {Typed: 1}, "é": {Typed: 9, Missed: 9}}},
		{Keys: map[string]int{"e": 99}}, // of an older version
	}
	got := WeakKeys(sessions, 3, func(n string) bool { return n != "é" })
	// Average: 46 of 1041, or 4.42%. Scores: q 6.88/50, z 1.88/21, e 30.88/1020.
	want := []WeakKey{{"q", 30, 6, 0.1377}, {"z", 1, 1, 0.0897}, {"e", 1000, 30, 0.0303}}
	for i := range got {
		got[i].Score = math.Round(got[i].Score*10000) / 10000
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("keys = %+v, want %+v", got, want)
	}
	if first := WeakKeys(sessions, 1, nil); len(first) != 1 || first[0].Name != "é" {
		t.Errorf("first = %+v", first)
	}
}

func TestSlowKeys(t *testing.T) {
	keys := map[string]store.KeyStat{
		"e": {Timed: 400, MS: 400 * 200}, // faster than the average
		"z": {Timed: 19, MS: 19 * 900},   // too few strokes
	}
	for i, name := range []string{"a", "b", "c", "d", "f", "g"} {
		keys[name] = store.KeyStat{Timed: 20, MS: 20 * float64(400+10*i)}
	}
	r := Build([]store.Session{{KeyStats: keys}}, Options{Now: now})
	want := []SlowKey{{"g", 450}, {"f", 440}, {"d", 430}, {"c", 420}, {"b", 410}}
	// (80000 + 17100 + 51000) ms in 539 strokes
	if !reflect.DeepEqual(r.SlowKeys, want) || r.AvgKeyMS != 275 {
		t.Errorf("slow = %+v, average %v", r.SlowKeys, r.AvgKeyMS)
	}
}

func TestBuildComparesLikeWithLike(t *testing.T) {
	of := func(kind, level, stage string, wpm float64, key string) store.Session {
		s := session(1, wpm, 90, nil, nil)
		s.KeyStats = map[string]store.KeyStat{key: {Typed: 10, Missed: 1}}
		s.Kind, s.Level, s.Stage = kind, level, stage
		return s
	}
	sessions := []store.Session{
		of("", "", "", 10, "a"), // saved by an older version
		of("topic", "beginner", "full", 20, "b"),
		of("check", "beginner", "full", 30, "c"),
		of("builtin", "advanced", "full", 40, "d"),
		of("own", "", "full", 50, "e"),
		of("code", "beginner", "full", 60, "f"),
		of("code", "", "full", 70, "g"), // pasted
		of("drill", "beginner", "full", 200, "h"),
		of("answer", "beginner", "gaps", 300, "i"),
		of("code", "", "letters", 300, "j"),
	}
	tests := []struct {
		level     string
		counted   int
		avg, best float64
		keys      string
	}{
		{"", 5, 30, 50, "abcde"},
		{"beginner", 2, 25, 30, "bc"},
		{"intermediate", 0, 0, 0, ""},
		{"advanced", 1, 40, 40, "d"},
		{Code, 2, 65, 70, "fg"},
	}
	for _, tt := range tests {
		r := Build(sessions, Options{Level: tt.level, Now: now})
		keys := ""
		for _, k := range r.WeakKeys {
			keys += k.Name
		}
		if r.Counted != tt.counted || r.AvgWPM != tt.avg || r.BestWPM != tt.best || keys != tt.keys {
			t.Errorf("%q: %+v", tt.level, r)
		}
		if tt.counted > 0 && (len(r.Daily) != 1 || r.Daily[0].Sessions != tt.counted || r.Daily[0].WPM != tt.avg) {
			t.Errorf("%q: daily = %+v", tt.level, r.Daily)
		}
		if r.Sessions != 10 || r.Seconds != 600 {
			t.Errorf("%q: %d sessions in %v s, want all of them", tt.level, r.Sessions, r.Seconds)
		}
	}
}

func TestBuildComparesTheKeyboardHelp(t *testing.T) {
	of := func(daysAgo int, keyboard string, wpm float64, key string) store.Session {
		s := session(daysAgo, wpm, 90, nil, nil)
		s.Level, s.Keyboard = "beginner", keyboard
		s.KeyStats = map[string]store.KeyStat{key: {Typed: 10, Missed: 1}}
		return s
	}
	sessions := []store.Session{
		of(10, "", 40, "a"), of(9, "", 44, "b"), // always, the week before
		of(1, "mistake", 30, "c"), of(2, "mistake", 34, "d"), of(3, "off", 20, "e"),
	}
	tests := []struct {
		keyboard string
		counted  int
		avg      float64
		trend    *Trend
	}{
		{"", 5, 33.6, &Trend{WPM: -14, Accuracy: 0}},
		{"always", 2, 42, nil},
		{"mistake", 2, 32, nil},
		{"off", 1, 20, nil},
	}
	for _, tt := range tests {
		r := Build(sessions, Options{Level: "beginner", Keyboard: tt.keyboard, Now: now})
		if r.Counted != tt.counted || r.AvgWPM != tt.avg || !reflect.DeepEqual(r.Trend, tt.trend) {
			t.Errorf("%q: counted %d, average %v, trend %+v", tt.keyboard, r.Counted, r.AvgWPM, r.Trend)
		}
		if len(r.Daily) == 0 && tt.counted > 0 || r.Sessions != 5 {
			t.Errorf("%q: daily %+v, %d sessions", tt.keyboard, r.Daily, r.Sessions)
		}
		// A key is weak whatever was on screen.
		if len(r.WeakKeys) != 5 {
			t.Errorf("%q: %d weak keys, want 5", tt.keyboard, len(r.WeakKeys))
		}
	}
}

// typed is a counted session, some days ago, that typed x ten times.
func typed(daysAgo, missed int) store.Session {
	s := session(daysAgo, 40, 90, nil, nil)
	s.KeyStats = map[string]store.KeyStat{"x": {Typed: 10, Missed: missed}}
	return s
}

func drilled(daysAgo int, targets string) store.Session {
	s := session(daysAgo, 40, 90, nil, nil)
	s.Kind, s.Targets = "drill", targets
	s.KeyStats = map[string]store.KeyStat{"x": {Typed: 10, Missed: 10}} // drills are not compared
	return s
}

func TestDrilled(t *testing.T) {
	old := session(40, 40, 90, nil, nil) // without KeyStats it says nothing
	recall := typed(21, 10)
	recall.Stage = "gaps"
	// One session too many before the drill, and only four after it.
	sessions := []store.Session{old, typed(30, 10), typed(29, 4), typed(28, 4), typed(27, 4), typed(26, 4), typed(25, 4),
		drilled(22, "x z"), recall, typed(20, 1), typed(19, 1), typed(18, 1), typed(17, 1)}
	p := func(v float64) *float64 { return &v }
	got := Build(sessions, Options{Now: now, Level: "advanced", Days: 1}).Drilled
	want := []Drilled{{Name: "x", Before: p(40), Missing: 1}, {Name: "z", Missing: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("drilled = %+v", got)
	}
	// The fifth completes it; a sixth changes nothing. Sessions may come in any order.
	sessions = append([]store.Session{typed(15, 10), typed(16, 1)}, sessions...)
	got = Build(sessions, Options{Now: now}).Drilled
	if len(got) != 2 || *got[0].Before != 40 || got[0].Missing != 0 || *got[0].After != 10 || got[1].After != nil {
		t.Errorf("drilled = %+v", got)
	}
	// Drilling a key again starts its comparison over, and puts it first.
	sessions = append(sessions, drilled(14, "z"))
	got = Build(sessions, Options{Now: now}).Drilled
	if len(got) != 2 || got[0].Name != "z" || got[0].Missing != 5 || got[1].Name != "x" || got[1].Missing != 0 {
		t.Errorf("drilled again = %+v", got)
	}
	if got := Build(sessions, Options{Now: now, Top: 1}).Drilled; len(got) != 1 {
		t.Errorf("top 1 = %+v", got)
	}
}

func TestDrillDue(t *testing.T) {
	keys := func(daysAgo int, stats map[string]store.KeyStat) store.Session {
		s := session(daysAgo, 40, 90, nil, nil)
		s.KeyStats = stats
		return s
	}
	uneven := keys(1, map[string]store.KeyStat{"e": {Typed: 90, Missed: 1}, "x": {Typed: 10, Missed: 3}})
	for name, tt := range map[string]struct {
		sessions []store.Session
		want     bool
	}{
		"no sessions":         {nil, false},
		"a key above average": {[]store.Session{uneven}, true},
		"every key alike":     {[]store.Session{keys(1, map[string]store.KeyStat{"a": {Typed: 10, Missed: 1}, "b": {Typed: 20, Missed: 2}})}, false},
		"no errors":           {[]store.Session{keys(1, map[string]store.KeyStat{"a": {Typed: 10}})}, false},
		"only Space":          {[]store.Session{keys(1, map[string]store.KeyStat{" ": {Typed: 10, Missed: 5}, "a": {Typed: 90}})}, false},
		"drilled today":       {[]store.Session{uneven, drilled(0, "x")}, false},
		"drilled another day": {[]store.Session{uneven, drilled(1, "x")}, true},
	} {
		if got := DrillDue(tt.sessions, now); got != tt.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
