package server

import (
	"errors"
	"net/http"
	"time"

	"dont-panic-type/internal/plan"
	"dont-panic-type/internal/stats"
	"dont-panic-type/internal/store"
)

func (a *api) getToday(w http.ResponseWriter, r *http.Request) {
	d, err := a.store.Data()
	if err != nil {
		storeError(w, r, err)
		return
	}
	now := time.Now()
	writeJSON(w, http.StatusOK, struct {
		plan.Report
		Drill bool `json:"drill"` // a drill is offered today
	}{plan.Today(d, now), stats.DrillDue(d.Sessions, now)})
}

func (a *api) putInterview(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Date *string `json:"interviewDate"` // a pointer, so a missing field does not erase the date
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Date == nil || *in.Date != "" && plan.Date(*in.Date).IsZero() {
		writeError(w, http.StatusBadRequest, `interviewDate must be YYYY-MM-DD, or "" to remove it`)
		return
	}
	if err := a.store.SetInterviewDate(*in.Date); err != nil {
		storeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// putPlan adds a text to the plan or removes it. A removed text keeps the stages
// it passed, and is due at once if it is added again.
func (a *api) putPlan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		On *bool `json:"on"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.On == nil {
		writeError(w, http.StatusBadRequest, "on is required")
		return
	}
	a.editText(w, r, func(t *store.Text) {
		if *in.On && !t.Plan.On {
			t.Plan.Last, t.Plan.Retry = "", false
		}
		t.Plan.On = *in.On
	})
}

// putCameUp marks a text whose question the interview asked.
func (a *api) putCameUp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CameUp *bool `json:"cameUp"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.CameUp == nil {
		writeError(w, http.StatusBadRequest, "cameUp is required")
		return
	}
	a.editText(w, r, func(t *store.Text) { t.CameUp = *in.CameUp })
}

// editText changes the text of the request path and answers with it.
func (a *api) editText(w http.ResponseWriter, r *http.Request, change func(*store.Text)) {
	saved, err := a.store.EditText(r.PathValue("id"), change)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		storeError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, saved)
	}
}
