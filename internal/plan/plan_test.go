package plan

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"dont-panic-type/internal/store"
)

var day0 = Date("2026-12-24")

func day(n int) time.Time { return day0.AddDate(0, 0, n) }
func iso(n int) string    { return day(n).Format(dateLayout) }

// reviewDays passes every review of a text that joins on day 0, and returns the
// days of the reviews. days: how far away the interview is.
func reviewDays(t *testing.T, days, stages int) (reviews []int, last store.Plan) {
	t.Helper()
	p, today := store.Plan{On: true}, day0
	for range 100 {
		due, ok := Next(p, stages, day(days), today)
		if !ok {
			return reviews, p
		}
		if due.After(today) {
			today = due
		}
		reviews = append(reviews, between(day0, today))
		p = Review(p, stages, true, today)
	}
	t.Fatalf("%d days, %d stages: the plan does not end", days, stages)
	return nil, p
}

// The table of ADR-6 in docs/BACKLOG.md.
func TestReviewDays(t *testing.T) {
	for _, tt := range []struct {
		days        int
		three, five []int
	}{
		{4, []int{0, 1, 2, 3}, []int{0, 0, 0, 1, 2, 3}},
		{7, []int{0, 1, 3, 6}, []int{0, 1, 2, 3, 4, 6}},
		{14, []int{0, 1, 3, 7, 11, 13}, []int{0, 1, 3, 6, 9, 13}},
		{21, []int{0, 1, 3, 7, 11, 15, 19, 20}, []int{0, 1, 3, 7, 13, 20}},
	} {
		for stages, want := range map[int][]int{3: tt.three, 5: tt.five} {
			if got, _ := reviewDays(t, tt.days, stages); !slices.Equal(got, want) {
				t.Errorf("%d days, %d stages = %v, want %v", tt.days, stages, got, want)
			}
		}
	}
	// The last stage is reached, and the last review falls on the day before.
	for days := 1; days <= 120; days++ {
		for _, stages := range []int{3, 5} {
			got, p := reviewDays(t, days, stages)
			if got[len(got)-1] != days-1 || p.Passed != stages {
				t.Errorf("%d days, %d stages: reviews %v, passed %d", days, stages, got, p.Passed)
			}
		}
	}
}

func TestNext(t *testing.T) {
	passed := func(n int) store.Plan { return store.Plan{On: true, Passed: n, Last: iso(0)} }
	failed := func(n int) store.Plan { return store.Plan{On: true, Passed: n, Last: iso(0), Retry: true} }
	none := time.Time{}
	for _, tt := range []struct {
		name             string
		p                store.Plan
		interview, today time.Time
		want             int // days after day 0
		ok               bool
	}{
		{"new", store.Plan{On: true}, none, day(5), 5, true},
		{"no date: the table", passed(2), none, day(0), 2, true},
		{"no date: it never ends", passed(3), none, day(100), 4, true},
		{"failed", failed(1), day(30), day(0), 1, true},
		{"failed, no date", failed(3), none, day(0), 1, true},
		{"failed, no day left", failed(1), day(1), day(0), 0, true},
		{"a nearer date", passed(1), day(2), day(0), 0, true},
		{"ended", passed(3), day(1), day(0), 0, false},
		{"a later date reopens it", passed(3), day(40), day(0), 4, true},
		{"new, on the interview day", store.Plan{On: true}, day(3), day(3), 3, true},
		{"the date has passed", store.Plan{On: true}, day(3), day(4), 0, false},
	} {
		due, ok := Next(tt.p, 3, tt.interview, tt.today)
		if ok != tt.ok || ok && !due.Equal(day(tt.want)) {
			t.Errorf("%s: %s %v, want day %d %v", tt.name, due.Format(dateLayout), ok, tt.want, tt.ok)
		}
	}
}

func TestApply(t *testing.T) {
	d := &store.Data{Texts: []store.Text{
		{ID: "other"},
		{ID: "a", Plan: store.Plan{On: true}},
	}}
	session := func(n int, stage string, asked, recalled int) store.Session {
		return store.Session{TextID: "a", Date: day(n).Format("2006-01-02") + "T23:30:00-03:00", Stage: stage, Asked: asked, Recalled: recalled}
	}
	step := func(s store.Session, review string, want store.Plan) {
		t.Helper()
		if got := Apply(d, s); got != review || d.Texts[1].Plan != want {
			t.Errorf("%+v: %q %+v, want %q %+v", s, got, d.Texts[1].Plan, review, want)
		}
	}
	at := func(passed, n int, retry bool) store.Plan {
		return store.Plan{On: true, Passed: passed, Last: iso(n), Retry: retry}
	}
	step(session(0, "gaps", 5, 5), "", store.Plan{On: true}) // not the stage the plan asks for
	step(session(0, "", 0, 0), "passed", at(1, 0, false))    // the local day, not the one in UTC
	step(session(0, "gaps", 5, 5), "", at(1, 0, false))      // not due until tomorrow
	step(session(1, "full", 0, 0), "", at(1, 0, false))
	step(session(3, "gaps", 22, 17), "failed", at(1, 3, true)) // late, and 77%
	step(session(3, "gaps", 22, 22), "", at(1, 3, true))       // the retry is tomorrow
	step(session(4, "gaps", 5, 4), "passed", at(2, 4, false))  // 80%
	step(session(8, "letters", 0, 0), "passed", at(3, 8, false))
	step(store.Session{TextID: "a", Date: "nonsense"}, "", at(3, 8, false))

	d.InterviewDate = iso(9)
	step(session(20, "letters", 1, 1), "", at(3, 8, false)) // the interview has passed
	d.InterviewDate = ""
	d.Texts[1].Plan.On = false
	off := at(3, 8, false)
	off.On = false
	step(session(20, "letters", 1, 1), "", off)
	for _, id := range []string{"", "other", "gone"} {
		if got := Apply(d, store.Session{TextID: id, Date: iso(0) + "T10:00:00Z"}); got != "" {
			t.Errorf("text %q: %q", id, got)
		}
	}
}

func TestToday(t *testing.T) {
	planned := func(id string, passed int, last string) store.Text {
		return store.Text{ID: id, Title: "T" + id, Plan: store.Plan{On: true, Passed: passed, Last: last}}
	}
	d := &store.Data{Texts: []store.Text{
		planned("new", 0, ""),
		planned("done", 3, iso(0)),
		planned("soon", 1, iso(0)),
		planned("late", 2, iso(-5)),
		{ID: "not planned"},
	}}
	now := day(0).Add(22 * time.Hour)
	item := func(id, stage, next string, late int) Item { return Item{id, "T" + id, stage, next, late} }

	r := Today(d, now)
	want := Report{Date: iso(0),
		Due:   []Item{item("late", "letters", iso(-3), 3), item("new", "full", iso(0), 0)},
		Later: []Item{item("soon", "gaps", iso(1), 0), item("done", "letters", iso(4), 0)},
		// "done" passed every stage that a text without key points has.
		AddPoints: []Item{item("done", "letters", "", 0)},
	}
	if !reflect.DeepEqual(r, want) {
		t.Errorf("without a date = %+v, want %+v", r, want)
	}

	d.InterviewDate = iso(1)
	r = Today(d, now)
	// No day left: the next review of "soon" is today, and "done" has nothing left.
	if got := fmt.Sprint(r.Due, r.Later); *r.DaysLeft != 1 || r.Interview != iso(1) || len(r.Due) != 3 ||
		!reflect.DeepEqual(r.Later, []Item{item("done", "letters", "", 0)}) {
		t.Errorf("the day before = %d %s", *r.DaysLeft, got)
	}

	d.InterviewDate = iso(-2)
	if r = Today(d, now); *r.DaysLeft != -2 || len(r.Due) != 0 || len(r.Later) != 4 || r.Later[0].Next != "" || len(r.AddPoints) != 0 {
		t.Errorf("afterwards = %+v", r)
	}
	if r = Today(&store.Data{}, now); r.Due == nil || r.Later == nil || r.AddPoints == nil || r.DaysLeft != nil {
		t.Errorf("empty = %+v", r)
	}
}

// A text with key points climbs two stages more.
func TestKeyPoints(t *testing.T) {
	d := &store.Data{Texts: []store.Text{{ID: "a", Kind: "answer", Plan: store.Plan{On: true, Passed: 3, Last: iso(0)}}}}
	session := func(n int, stage string, asked, recalled int) string {
		return Apply(d, store.Session{TextID: "a", Date: iso(n) + "T10:00:00Z", Stage: stage, Asked: asked, Recalled: recalled})
	}
	want := func(review string, got string, passed int, stage string) {
		t.Helper()
		r := Today(d, day(100))
		if got != review || d.Texts[0].Plan.Passed != passed || r.Due[0].Stage != stage {
			t.Errorf("%q passed %d, next %s; want %q %d %s", got, d.Texts[0].Plan.Passed, r.Due[0].Stage, review, passed, stage)
		}
	}
	want("", "", 3, "letters")
	d.Texts[0].Points = "One\nTwo\nThree\nFour\nFive"
	want("", "", 3, "points")
	if r := Today(d, day(100)); len(r.AddPoints) != 0 {
		t.Errorf("it has points: %+v", r.AddPoints)
	}
	want("failed", session(4, "points", 5, 3), 3, "points")
	want("passed", session(5, "points", 5, 4), 4, "question")
	want("passed", session(12, "question", 5, 5), 5, "question")
	want("passed", session(26, "question", 5, 4), 5, "question") // it stays there

	// Without its points it practises first letters again, and forgets nothing.
	points := d.Texts[0].Points
	d.Texts[0].Points = ""
	want("passed", session(60, "letters", 9, 9), 5, "letters")
	d.Texts[0].Points = points
	want("", "", 5, "question")
}
