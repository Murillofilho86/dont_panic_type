package server

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"dont-panic-type/internal/plan"
	"dont-panic-type/internal/store"
)

func TestPlanAPI(t *testing.T) {
	h, st, _ := newHandler(t)
	text, err := st.AddText(store.Text{Title: "T", Body: "B"})
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/texts/" + text.ID
	today := func() (r plan.Report) {
		t.Helper()
		w := do(h, "GET", "/api/today", "")
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &r) != nil {
			t.Fatalf("today: %d %s", w.Code, w.Body)
		}
		return r
	}
	if r := today(); r.Interview != "" || r.DaysLeft != nil || len(r.Due)+len(r.Later) != 0 {
		t.Errorf("empty = %+v", r)
	}

	tomorrow := time.Now().AddDate(0, 0, 30).Format("2006-01-02")
	if w := do(h, "PUT", "/api/interview", `{"interviewDate":"`+tomorrow+`"}`); w.Code != 204 {
		t.Fatalf("interview: %d %s", w.Code, w.Body)
	}
	for _, body := range []string{`{}`, `{"interviewDate":"next week"}`, `{"interviewDate":"2026-02-30"}`, `{"interviewDate":1}`} {
		w := do(h, "PUT", "/api/interview", body)
		if w.Code != 400 {
			t.Errorf("%s: %d", body, w.Code)
		}
		checkError(t, w)
	}
	if got := data(t, st).InterviewDate; got != tomorrow {
		t.Errorf("date = %q", got)
	}

	for body, code := range map[string]int{`{"on":true}`: 200, `{}`: 400, `{"on":"yes"}`: 400} {
		if w := do(h, "PUT", path+"/plan", body); w.Code != code {
			t.Errorf("plan %s: %d %s", body, w.Code, w.Body)
		}
	}
	if w := do(h, "PUT", "/api/texts/gone/plan", `{"on":true}`); w.Code != 404 {
		t.Errorf("plan of a missing text: %d", w.Code)
	}
	if r := today(); *r.DaysLeft != 30 || len(r.Due) != 1 || r.Due[0].ID != text.ID || r.Due[0].Stage != "full" {
		t.Errorf("planned = %+v", r)
	}

	// The session and the plan are saved together.
	session := func() (review string) {
		t.Helper()
		w := do(h, "POST", "/api/sessions", `{"textId":"`+text.ID+`","stage":"full"}`)
		var out struct{ Review, Date string }
		if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Date == "" {
			t.Fatalf("session: %d %s", w.Code, w.Body)
		}
		return out.Review
	}
	if got := session(); got != "passed" {
		t.Errorf("first review = %q", got)
	}
	if got := session(); got != "" {
		t.Errorf("extra practice = %q", got)
	}
	d := data(t, st)
	if len(d.Sessions) != 2 || d.Texts[0].Plan.Passed != 1 || d.Texts[0].Plan.Last == "" {
		t.Errorf("after the sessions = %+v", d)
	}

	// Removing keeps the stages; adding again makes it due at once.
	for _, body := range []string{`{"on":false}`, `{"on":true}`} {
		if w := do(h, "PUT", path+"/plan", body); w.Code != 200 {
			t.Fatalf("%s: %d", body, w.Code)
		}
	}
	if r := today(); len(r.Due) != 1 || r.Due[0].Stage != "gaps" {
		t.Errorf("added again = %+v", r)
	}

	// Editing the text keeps its place.
	before := data(t, st).Texts[0].Plan
	if w := do(h, "PUT", path, `{"title":"New","body":"Text"}`); w.Code != 200 || data(t, st).Texts[0].Plan != before {
		t.Errorf("edit: %d %+v", w.Code, data(t, st).Texts[0])
	}

	if w := do(h, "PUT", path+"/came-up", `{"cameUp":true}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"cameUp":true`) {
		t.Errorf("came up: %d %s", w.Code, w.Body)
	}
	if w := do(h, "PUT", path+"/came-up", `{}`); w.Code != 400 {
		t.Errorf("came up without a value: %d", w.Code)
	}
	if w := do(h, "PUT", "/api/interview", `{"interviewDate":""}`); w.Code != 204 || data(t, st).InterviewDate != "" {
		t.Errorf("remove the date: %d", w.Code)
	}
}
