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

func TestKeyPointsAPI(t *testing.T) {
	h, st, _ := newHandler(t)
	if w := do(h, "POST", "/api/texts", `{"title":"T","body":"B","points":" - Led the team \n\n2. Shipped "}`); w.Code != 201 {
		t.Fatalf("post: %d %s", w.Code, w.Body)
	}
	text := data(t, st).Texts[0]
	if text.Points != "Led the team\nShipped" {
		t.Errorf("points = %q", text.Points)
	}
	put := func(fields string, code int, want string) {
		t.Helper()
		w := do(h, "PUT", "/api/texts/"+text.ID, `{"title":"T","body":"B"`+fields+`}`)
		if got := data(t, st).Texts[0].Points; w.Code != code || got != want {
			t.Errorf("%s: %d %q, want %d %q", fields, w.Code, got, code, want)
		}
	}
	long := `,"points":"` + strings.Repeat("a", 4001) + `"`
	put("", 200, "Led the team\nShipped") // not sent: kept
	put(`,"points":"One\n"`, 200, "One")
	put(long, 400, "One")
	put(`,"points":""`, 200, "")
	if w := do(h, "POST", "/api/texts", `{"title":"T","body":"B"`+long+`}`); w.Code != 400 {
		t.Errorf("long points: %d", w.Code)
	}

	const date = "2026-12-24T10:00:00-03:00"
	if w := do(h, "POST", "/api/sessions", `{"date":"`+date+`","textId":"a","stage":"points","asked":3,"recalled":3}`); w.Code != 201 {
		t.Fatalf("session: %d", w.Code)
	}
	speak := func(body string, code int) {
		t.Helper()
		if w := do(h, "PUT", "/api/sessions/spoken", body); w.Code != code {
			t.Errorf("%s: %d %s, want %d", body, w.Code, w.Body, code)
		}
	}
	session := `"date":"` + date + `","textId":"a"`
	speak(`{`+session+`,"spoken":75}`, 204)
	speak(`{`+session+`,"spoken":80,"natural":4}`, 204)
	for _, bad := range []string{`"spoken":0`, `"spoken":3601`, `"spoken":60,"natural":6`, `"spoken":60,"natural":-1`, `"spoken":"60"`} {
		speak(`{`+session+`,`+bad+`}`, 400)
	}
	speak(`{"date":"`+date+`","textId":"other","spoken":60}`, 404)
	if s := data(t, st).Sessions[0]; s.Spoken != 80 || s.Natural != 4 || s.Recalled != 3 {
		t.Errorf("session = %+v", s)
	}
}

func TestDrillAPI(t *testing.T) {
	h, _, _ := newHandler(t)
	get := func(path, want string) {
		t.Helper()
		if w := do(h, "GET", path, ""); w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s, want %s", path, w.Code, w.Body, want)
		}
	}
	get("/api/today", `"drill":false`)
	get("/api/stats", `"drilled":[]`)
	post := func(body string) {
		t.Helper()
		if w := do(h, "POST", "/api/sessions", body); w.Code != 201 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	post(`{"keyStats":{"e":{"typed":90,"missed":1},"x":{"typed":10,"missed":4}}}`)
	get("/api/today", `"drill":true`)
	post(`{"kind":"drill","targets":"x"}`)
	get("/api/today", `"drill":false`) // one a day
	get("/api/stats", `"drilled":[{"name":"x","before":40,"after":null,"missing":5}]`)
	get("/api/data", `"targets":"x"`)
}
