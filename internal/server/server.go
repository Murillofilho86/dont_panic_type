// Package server serves the embedded UI and the local HTTP API.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"dont-panic-type/internal/llm"
	"dont-panic-type/internal/plan"
	"dont-panic-type/internal/store"
	"dont-panic-type/internal/system"
)

const (
	guardHeader = "X-Dont-Panic-Type"
	csp         = "default-src 'self'; style-src 'self' 'unsafe-inline'"
	maxBody     = 1 << 20
	maxCV       = 20000 // characters
)

// The system's MIME table may not know the embedded fonts.
func init() {
	_ = mime.AddExtensionType(".ttf", "font/ttf") // cannot fail: both are constants
}

type api struct {
	store  *store.Store
	layout func(context.Context) system.Layout
	llm    llm.Generator
}

// New returns the handler for the whole app. port is the port actually bound;
// the Host guard depends on it. layout detects the keyboard layout and gen
// writes the practice text.
func New(st *store.Store, static fs.FS, port int, layout func(context.Context) system.Layout, gen llm.Generator) http.Handler {
	a := &api{st, layout, gen}
	mux := http.NewServeMux()
	allowed := map[string][]string{} // methods of each path
	route := func(method, path string, h http.HandlerFunc) {
		mux.HandleFunc(method+" "+path, h)
		allowed[path] = append(allowed[path], method)
	}
	route("GET", "/api/layout", a.getLayout)
	route("GET", "/api/theme", a.getTheme)
	route("GET", "/api/data", a.getData)
	route("PUT", "/api/cv", a.putCV)
	route("POST", "/api/texts", a.postText)
	route("PUT", "/api/texts/{id}", a.putText)
	route("DELETE", "/api/texts/{id}", a.deleteText)
	route("POST", "/api/sessions", a.postSession)
	route("PUT", "/api/sessions/spoken", a.putSpoken)
	route("GET", "/api/today", a.getToday)
	route("PUT", "/api/interview", a.putInterview)
	route("PUT", "/api/texts/{id}/plan", a.putPlan)
	route("PUT", "/api/texts/{id}/came-up", a.putCameUp)
	route("GET", "/api/stats", a.getStats)
	route("GET", "/api/status", a.getStatus)
	route("POST", "/api/generate", a.generate)
	// Any other method: answer in JSON, not with the mux's plain text.
	for path, methods := range allowed {
		allow := strings.Join(methods, ", ")
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Allow", allow)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		})
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	mux.Handle("/", http.FileServerFS(static))
	return guard(port, mux)
}

// guard rejects foreign Host values (DNS rebinding) and state-changing
// requests without the custom header (CSRF). No CORS headers are ever sent.
func guard(port int, next http.Handler) http.Handler {
	p := strconv.Itoa(port)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		if r.Host != "127.0.0.1:"+p && r.Host != "localhost:"+p {
			writeError(w, http.StatusForbidden, "forbidden host")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get(guardHeader) != "1" {
			writeError(w, http.StatusForbidden, "missing "+guardHeader+" header")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *api) getLayout(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.layout(r.Context()))
}

// getTheme reads the Omarchy theme on every request, so a change shows at once.
func (a *api) getTheme(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"colors": system.Theme()})
}

func (a *api) getData(w http.ResponseWriter, r *http.Request) {
	d, err := a.store.Data()
	if err != nil {
		storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *api) putCV(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CV *string `json:"cv"` // a pointer, so a missing field does not erase the résumé
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.CV == nil {
		writeError(w, http.StatusBadRequest, "cv is required")
		return
	}
	if utf8.RuneCountInString(*in.CV) > maxCV {
		writeError(w, http.StatusBadRequest, "cv is longer than 20000 characters")
		return
	}
	if err := a.store.SetCV(*in.CV); err != nil {
		storeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) postText(w http.ResponseWriter, r *http.Request) {
	var in store.Text
	if !readJSON(w, r, &in) {
		return
	}
	if !hasTitleAndBody(w, in) || !hasShortPoints(w, in.Points) {
		return
	}
	in.Points = listLines(in.Points)
	saved, err := a.store.AddText(in)
	if err != nil {
		storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (a *api) putText(w http.ResponseWriter, r *http.Request) {
	var in struct {
		store.Text
		Points *string `json:"points"` // a pointer, so a missing field does not erase them
	}
	if !readJSON(w, r, &in) || !hasTitleAndBody(w, in.Text) {
		return
	}
	if in.Points != nil {
		if !hasShortPoints(w, *in.Points) {
			return
		}
		*in.Points = listLines(*in.Points)
	}
	saved, err := a.store.UpdateText(r.PathValue("id"), in.Title, in.Body, in.Kind, in.Points)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		storeError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, saved)
	}
}

func hasTitleAndBody(w http.ResponseWriter, t store.Text) bool {
	if strings.TrimSpace(t.Title) == "" || strings.TrimSpace(t.Body) == "" {
		writeError(w, http.StatusBadRequest, "title and body are required")
		return false
	}
	return true
}

func hasShortPoints(w http.ResponseWriter, points string) bool {
	if utf8.RuneCountInString(points) > maxInput {
		writeError(w, http.StatusBadRequest, "points are longer than 4000 characters")
		return false
	}
	return true
}

func (a *api) deleteText(w http.ResponseWriter, r *http.Request) {
	err := a.store.DeleteText(r.PathValue("id"))
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		storeError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *api) postSession(w http.ResponseWriter, r *http.Request) {
	var in store.Session
	if !readJSON(w, r, &in) {
		return
	}
	if in.Date == "" {
		in.Date = time.Now().Format(time.RFC3339)
	} else if _, err := time.Parse(time.RFC3339, in.Date); err != nil {
		writeError(w, http.StatusBadRequest, "date must be RFC3339")
		return
	}
	var review string
	saved, err := a.store.AddSession(in, func(d *store.Data) { review = plan.Apply(d, in) })
	if err != nil {
		storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, struct {
		store.Session
		Review string `json:"review,omitempty"` // "passed" or "failed", if it was a review of the plan
	}{saved, review})
}

// putSpoken adds to a session that its answer was then said aloud.
func (a *api) putSpoken(w http.ResponseWriter, r *http.Request) {
	var in store.Session
	if !readJSON(w, r, &in) {
		return
	}
	if in.Spoken < 1 || in.Spoken > 3600 || in.Natural < 0 || in.Natural > 5 {
		writeError(w, http.StatusBadRequest, "spoken must be 1 to 3600 seconds, and natural 1 to 5")
		return
	}
	err := a.store.Speak(in.Date, in.TextID, in.Spoken, in.Natural)
	switch {
	case errors.Is(err, store.ErrNoSession):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		storeError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// readJSON decodes the request body into v, answering with an error if it cannot.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		} else {
			writeError(w, http.StatusBadRequest, "cannot read request body")
		}
		return false
	}
	if err := json.Unmarshal(b, v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client is gone if this fails
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// storeError reports a persistence failure. Request bodies are never logged.
func storeError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	writeError(w, http.StatusInternalServerError, "cannot access the data file: "+err.Error())
}
