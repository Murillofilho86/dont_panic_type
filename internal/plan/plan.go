// Package plan is the rule of the interview plan (SPEC 3.6): which stage of a
// text is practised, on which day, and what a session changes. Its functions
// are pure; the present is a parameter. Days are dates at midnight UTC, and the
// zero time.Time means no date.
package plan

import (
	"cmp"
	"slices"
	"time"

	"dont-panic-type/internal/store"
)

const dateLayout = "2006-01-02"

// Stages are the stages that a planned text climbs, in order. The last two ask for
// its key points, so a text without them has only the first three.
var Stages = []string{"full", "gaps", "letters", "points", "question"}

const stagesWithoutPoints = 3

// count is how many stages a text has.
func count(t store.Text) int {
	if t.Points == "" {
		return stagesWithoutPoints
	}
	return len(Stages)
}

// gaps are the days a text stays away after passing its first, second, ... stage.
var gaps = []int{1, 2, 4, 7, 14}

// Date reads a date such as "2026-12-24". It is zero if there is none.
func Date(s string) time.Time {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Day is the calendar day of t, in the zone of t.
func Day(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// between is the number of days from one day to another.
func between(from, to time.Time) int { return int(to.Sub(from).Hours()) / 24 }

// Stage is the stage that is practised next. stages is how many the text has.
func Stage(p store.Plan, stages int) string { return Stages[min(max(p.Passed, 0), stages-1)] }

// Next returns the day on which a text is due, which is today if it was never
// reviewed. ok is false if nothing is scheduled: the text ended its plan, or the
// interview has passed. stages is how many stages the text has.
func Next(p store.Plan, stages int, interview, today time.Time) (due time.Time, ok bool) {
	dated := !interview.IsZero()
	if dated && today.After(interview) {
		return time.Time{}, false
	}
	last := Date(p.Last)
	if last.IsZero() {
		return today, true
	}
	var left int // days from the last review to the day before the interview
	if dated {
		left = max(between(last, interview)-1, 0)
	}
	var gap int
	if p.Retry {
		gap = 1
		if dated {
			gap = min(gap, left)
		}
	} else {
		passed := min(max(p.Passed, 1), stages)
		gap = gaps[min(passed, len(gaps))-1]
		if dated {
			if passed == stages && left == 0 {
				return time.Time{}, false
			}
			// The stages still ahead, and one last review, share the days left.
			gap = min(gap, left/(stages-passed+1))
		}
	}
	return last.AddDate(0, 0, gap), true
}

// Review is the plan after a review on day.
func Review(p store.Plan, stages int, passed bool, day time.Time) store.Plan {
	// A text may have lost its key points: what it passed is kept.
	if passed && p.Passed < stages {
		p.Passed++
	}
	p.Retry = !passed
	p.Last = day.Format(dateLayout)
	return p
}

// Apply moves the plan of the text that a session practised, if the text was due
// and the stage is the one the plan asked for. It returns "passed", "failed", or
// "" if the plan did not move.
func Apply(d *store.Data, s store.Session) string {
	i := slices.IndexFunc(d.Texts, func(t store.Text) bool { return t.ID == s.TextID })
	at, err := time.Parse(time.RFC3339, s.Date)
	if i < 0 || !d.Texts[i].Plan.On || err != nil {
		return ""
	}
	p, day, stages := d.Texts[i].Plan, Day(at), count(d.Texts[i])
	stage := Stage(p, stages)
	due, ok := Next(p, stages, Date(d.InterviewDate), day)
	if !ok || due.After(day) || cmp.Or(s.Stage, "full") != stage {
		return ""
	}
	// A full text passes by being typed to the end; a recall stage needs 80% of the
	// hidden words, or of the key points.
	passed := stage == "full" || s.Recalled*5 >= s.Asked*4
	d.Texts[i].Plan = Review(p, stages, passed, day)
	if passed {
		return "passed"
	}
	return "failed"
}

// Item is a planned text, as Today shows it.
type Item struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Stage string `json:"stage"`
	Next  string `json:"next"` // the day it is due; "" if nothing is scheduled
	Late  int    `json:"late"` // days since it was due
}

// Report is what GET /api/today answers.
type Report struct {
	Date      string `json:"date"`
	Interview string `json:"interview"` // "" if not set
	DaysLeft  *int   `json:"daysLeft"`  // null without a date; negative once it has passed
	Due       []Item `json:"due"`       // the latest first
	Later     []Item `json:"later"`     // the soonest first; the unscheduled last
	AddPoints []Item `json:"addPoints"` // those that need key points to go further
}

// Today lists the planned texts: those due now, and the rest.
func Today(d *store.Data, now time.Time) Report {
	today, interview := Day(now), Date(d.InterviewDate)
	r := Report{Date: today.Format(dateLayout), Due: []Item{}, Later: []Item{}, AddPoints: []Item{}}
	if !interview.IsZero() {
		r.Interview = d.InterviewDate
		left := between(today, interview)
		r.DaysLeft = &left
	}
	for _, t := range d.Texts {
		if !t.Plan.On {
			continue
		}
		stages := count(t)
		item := Item{ID: t.ID, Title: t.Title, Stage: Stage(t.Plan, stages)}
		ahead := interview.IsZero() || !today.After(interview)
		if ahead && t.Kind != "code" && stages == stagesWithoutPoints && t.Plan.Passed >= stages {
			r.AddPoints = append(r.AddPoints, item)
		}
		due, ok := Next(t.Plan, stages, interview, today)
		if ok {
			item.Next = due.Format(dateLayout)
		}
		if ok && !due.After(today) {
			item.Late = between(due, today)
			r.Due = append(r.Due, item)
		} else {
			r.Later = append(r.Later, item)
		}
	}
	slices.SortStableFunc(r.Due, func(a, b Item) int { return cmp.Compare(b.Late, a.Late) })
	slices.SortStableFunc(r.Later, func(a, b Item) int {
		return cmp.Compare(cmp.Or(a.Next, "9999"), cmp.Or(b.Next, "9999"))
	})
	return r
}
