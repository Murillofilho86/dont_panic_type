package stats

import (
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
	wantKeys := []Weak{{"e", 4}, {",", 2}, {"t", 2}}
	if !reflect.DeepEqual(r.WeakKeys, wantKeys) {
		t.Errorf("keys = %+v", r.WeakKeys)
	}
	wantWords := []Weak{{"the", 3}, {"with", 2}}
	if !reflect.DeepEqual(r.WeakWords, wantWords) {
		t.Errorf("words = %+v", r.WeakWords)
	}
}

func TestBuildWindowAndTop(t *testing.T) {
	sessions := []store.Session{
		session(40, 10, 50, map[string]int{"z": 9}, nil),
		session(3, 20, 60, map[string]int{"a": 1, "b": 2, "c": 3}, nil),
		{Date: "garbage", WPM: 99, Accuracy: 99},
		session(-2, 99, 99, nil, nil), // in the future
	}
	r := Build(sessions, Options{Days: 30, Top: 2, Now: now})
	if r.Sessions != 1 || r.AvgWPM != 20 || len(r.Daily) != 1 {
		t.Errorf("window = %+v", r)
	}
	if want := []Weak{{"c", 3}, {"b", 2}}; !reflect.DeepEqual(r.WeakKeys, want) {
		t.Errorf("keys = %+v", r.WeakKeys)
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

func TestTopAndRecent(t *testing.T) {
	counts := map[string]int{"é": 5, "a": 5, "b": 1, "": 9, "z": 0, "-1": -3}
	got := Top(counts, 10, func(s string) bool { return s != "b" })
	if want := []Weak{{"a", 5}, {"é", 5}}; !reflect.DeepEqual(got, want) {
		t.Errorf("top = %+v", got)
	}
	s := []store.Session{{WPM: 1}, {WPM: 2}, {WPM: 3}}
	if r := Recent(s, 2); len(r) != 2 || r[0].WPM != 2 {
		t.Errorf("recent = %+v", r)
	}
	if r := Recent(s, 10); len(r) != 3 {
		t.Errorf("recent = %+v", r)
	}
}

func TestBuildComparesLikeWithLike(t *testing.T) {
	of := func(kind, level, stage string, wpm float64, key string) store.Session {
		s := session(1, wpm, 90, map[string]int{key: 1}, nil)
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
		of("answer", "beginner", "question", 300, "i"),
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
		if r.Sessions != 9 || r.Seconds != 540 {
			t.Errorf("%q: %d sessions in %v s, want all of them", tt.level, r.Sessions, r.Seconds)
		}
	}
}
