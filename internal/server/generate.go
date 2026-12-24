package server

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"dont-panic-type/internal/llm"
	"dont-panic-type/internal/stats"
	"dont-panic-type/internal/store"
)

const (
	maxInput = 4000 // characters of a topic, question, role or language, and of a context
	maxTitle = 40   // characters of the input repeated in a title
)

// listMarker matches "1.", "2)", "-" and "*" at the start of a line.
var listMarker = regexp.MustCompile(`^(\d{1,2}[.)]|[-*])\s+`)

// fence matches a markdown code block, which models add even when told not to.
var fence = regexp.MustCompile("(?s)(?:^|\n)[ \t]*```[^\n]*\n(.*?)\n[ \t]*```")

type generateRequest struct {
	Kind    string `json:"kind"`
	Input   string `json:"input"`
	Context string `json:"context"` // what the practice is for; optional
	Level   string `json:"level"`
	Model   string `json:"model"`
}

func (a *api) getStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.llm.Status(r.Context()))
}

// generate asks the model for text. Practice texts are saved as soon as they
// arrive. Nothing here is logged: prompts hold the résumé.
func (a *api) generate(w http.ResponseWriter, r *http.Request) {
	var in generateRequest
	if !readJSON(w, r, &in) {
		return
	}
	// Read first, so a broken data file is reported before anything is spent.
	data, err := a.store.Data()
	if err != nil {
		storeError(w, r, err)
		return
	}
	prompt, err := buildPrompt(&in, data.CV, data.Sessions, a.llm.ValidModel)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// The instructor gets the metrics only, and key points come from the text alone.
	if in.Kind != "feedback" && in.Kind != "points" {
		prompt = prompt.WithContext(in.Context)
	}

	text, err := a.llm.Generate(r.Context(), in.Model, prompt)
	if err != nil {
		status := http.StatusBadGateway
		switch {
		case errors.Is(err, llm.ErrUnavailable):
			status = http.StatusServiceUnavailable
		case errors.Is(err, llm.ErrTimeout):
			status = http.StatusGatewayTimeout
		}
		writeError(w, status, err.Error())
		return
	}

	if in.Kind == "code" {
		text = codeOnly(text)
	}
	switch in.Kind {
	case "questions", "points": // shown to the user, who saves what they keep
		writeJSON(w, http.StatusOK, map[string]string{"text": listLines(text)})
	case "feedback":
		writeJSON(w, http.StatusOK, map[string]string{"text": text})
	default:
		saved, err := a.store.AddText(store.Text{
			Title: title(in), Kind: in.Kind, Body: text, Level: in.Level, Input: in.Input, Context: in.Context,
		})
		if err != nil {
			storeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"text": saved.Body, "id": saved.ID})
	}
}

// buildPrompt validates the request and returns the prompt for it. It clears the
// input of a free passage, which has none. validModel is the check of the
// configured provider, so the same request works with any of them.
func buildPrompt(in *generateRequest, cv string, sessions []store.Session, validModel func(string) bool) (prompt llm.Prompt, err error) {
	in.Input, in.Context = strings.TrimSpace(in.Input), strings.TrimSpace(in.Context)
	if utf8.RuneCountInString(in.Context) > maxInput {
		return prompt, errors.New("context is longer than 4000 characters")
	}
	if in.Model != "" && !validModel(in.Model) {
		return prompt, errors.New("model is not a valid id for the configured LLM provider")
	}
	switch in.Kind {
	case "level", "topic", "answer", "code", "drill":
		if !llm.ValidLevel(in.Level) {
			return prompt, errors.New("level must be beginner, intermediate or advanced")
		}
	case "questions", "points":
	case "feedback":
		var m llm.Metrics
		if err := json.Unmarshal([]byte(in.Input), &m); err != nil || !m.Valid() {
			return prompt, errors.New("input must be the session metrics as JSON")
		}
		return llm.FeedbackPrompt(m), nil
	default:
		return prompt, errors.New("kind must be level, topic, answer, code, drill, questions, points or feedback")
	}

	if in.Kind == "level" {
		in.Input = ""
		return llm.LevelPrompt(in.Level), nil
	}
	if in.Kind == "drill" {
		return drillPrompt(in, sessions)
	}
	if utf8.RuneCountInString(in.Input) > maxInput {
		return prompt, errors.New("input is longer than 4000 characters")
	}
	if in.Input == "" && in.Kind != "questions" {
		return prompt, errors.New("input is required")
	}
	if strings.TrimSpace(cv) == "" && (in.Kind == "answer" || in.Kind == "questions") {
		return prompt, errors.New("save your résumé first")
	}
	switch in.Kind {
	case "topic":
		return llm.TopicPrompt(in.Level, in.Input), nil
	case "code":
		return llm.CodePrompt(in.Level, in.Input), nil
	case "answer":
		return llm.AnswerPrompt(in.Level, in.Input, cv), nil
	case "points":
		return llm.PointsPrompt(in.Input), nil
	}
	return llm.QuestionsPrompt(in.Input, cv), nil
}

const (
	drillKeys  = 8
	drillWords = 5
	maxKeyLen  = 8  // characters of a key name
	maxWordLen = 30 // characters of a word
)

// drillPrompt aims a passage at the keys and words missed most in the latest
// counted sessions of prose, ranked as on the Progress screen. The server reads
// them from the saved data and ignores the input of the request, which has none.
// in.Input becomes the focus, so the library can show it. Sessions are written by
// the client, so anything that is not a plain printable name is dropped before it
// reaches the prompt.
func drillPrompt(in *generateRequest, sessions []store.Session) (llm.Prompt, error) {
	recent := stats.Recent(sessions, "")
	weakKeys := stats.WeakKeys(recent, drillKeys, func(n string) bool { return drillName(n, maxKeyLen) })
	weakWords := stats.WeakWords(recent, drillWords, func(n string) bool { return drillName(n, maxWordLen) })
	if len(weakKeys) == 0 && len(weakWords) == 0 {
		return llm.Prompt{}, errors.New("no typing errors are saved yet: finish a session with mistakes first")
	}
	var names []string
	keys, words := map[string]int{}, map[string]int{}
	for _, k := range weakKeys {
		names = append(names, k.Name)
		keys[k.Name] = max(1, int(math.Round(k.Score*100)))
	}
	for _, w := range weakWords {
		if len(weakKeys) == 0 {
			names = append(names, w.Name)
		}
		words[w.Name] = w.Errors
	}
	in.Input = strings.Join(names, " ")
	return llm.DrillPrompt(in.Level, keys, words), nil
}

// drillName accepts a key or word of printable ASCII, without spaces, of up to
// maxLen characters: the passage is written in plain ASCII, so other
// characters cannot be trained.
func drillName(name string, maxLen int) bool {
	if len(name) > maxLen {
		return false
	}
	for i := 0; i < len(name); i++ {
		if name[i] <= ' ' || name[i] > '~' {
			return false
		}
	}
	return true
}

// title names a generated practice text in the library.
func title(in generateRequest) string {
	about := in.Input
	if in.Kind == "code" && in.Context != "" { // the language alone would name every text alike
		about += ", " + in.Context
	}
	name := []rune(strings.Join(strings.Fields(about), " "))
	if len(name) > maxTitle {
		name = append(name[:maxTitle], '.', '.', '.')
	}
	switch in.Kind {
	case "topic":
		return "Topic: " + string(name)
	case "answer":
		return "Answer: " + string(name)
	case "code":
		return "Code: " + string(name)
	case "drill":
		return "Drill: " + string(name)
	}
	return "Free passage (" + in.Level + ")"
}

// codeOnly returns the first code block of text, or all of it if there is none.
func codeOnly(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if m := fence.FindStringSubmatch(text); m != nil && strings.TrimSpace(m[1]) != "" {
		text = m[1]
	}
	return strings.Trim(text, "\n")
}

// listLines keeps one question or key point per line, without blank lines, numbers
// or bullets.
func listLines(text string) string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(listMarker.ReplaceAllString(strings.TrimSpace(line), ""))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}
