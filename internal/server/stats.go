package server

import (
	"net/http"
	"slices"
	"strconv"

	"dont-panic-type/internal/llm"
	"dont-panic-type/internal/stats"
)

const (
	maxDays = 3650
	maxTop  = 50
)

// getStats summarises the saved sessions. ?days=N limits the report to the last
// N days, ?level= compares only the sessions of a level or of code, ?keyboard=
// only those typed with that help of the keyboard, and ?top=N sets how many weak
// keys and words it lists.
func (a *api) getStats(w http.ResponseWriter, r *http.Request) {
	days, ok := intParam(w, r, "days", 0, 0, maxDays)
	if !ok {
		return
	}
	top, ok := intParam(w, r, "top", stats.DefaultTop, 1, maxTop)
	if !ok {
		return
	}
	level := r.URL.Query().Get("level")
	if level != "" && level != stats.Code && !llm.ValidLevel(level) {
		writeError(w, http.StatusBadRequest, "level must be beginner, intermediate, advanced or code")
		return
	}
	keyboard := r.URL.Query().Get("keyboard")
	if keyboard != "" && !slices.Contains(stats.Helps, keyboard) {
		writeError(w, http.StatusBadRequest, "keyboard must be always, mistake or off")
		return
	}
	data, err := a.store.Data()
	if err != nil {
		storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, stats.Build(data.Sessions, stats.Options{Days: days, Top: top, Level: level, Keyboard: keyboard}))
}

// intParam reads an integer query parameter between lo and hi, or answers 400.
func intParam(w http.ResponseWriter, r *http.Request, name string, def, lo, hi int) (int, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < lo || n > hi {
		writeError(w, http.StatusBadRequest, name+" must be a whole number from "+
			strconv.Itoa(lo)+" to "+strconv.Itoa(hi))
		return 0, false
	}
	return n, true
}
