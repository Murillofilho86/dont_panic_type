package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"dont-panic-type/internal/llm"
	"dont-panic-type/internal/store"
)

const (
	maxInput = 4000 // characters of a topic, question or role
	maxTitle = 40   // characters of the input repeated in a title
)

// listMarker matches "1.", "2)", "-" and "*" at the start of a line.
var listMarker = regexp.MustCompile(`^(\d{1,2}[.)]|[-*])\s+`)

type generateRequest struct {
	Kind  string `json:"kind"`
	Input string `json:"input"`
	Level string `json:"level"`
	Model string `json:"model"`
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
	prompt, err := buildPrompt(&in, data.CV)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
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

	switch in.Kind {
	case "questions":
		writeJSON(w, http.StatusOK, map[string]string{"text": questionLines(text)})
	case "feedback":
		writeJSON(w, http.StatusOK, map[string]string{"text": text})
	default:
		saved, err := a.store.AddText(store.Text{
			Title: title(in), Kind: in.Kind, Body: text, Level: in.Level, Input: in.Input,
		})
		if err != nil {
			storeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"text": saved.Body, "id": saved.ID})
	}
}

// buildPrompt validates the request and returns the prompt for it. It clears the
// input of a free passage, which has none.
func buildPrompt(in *generateRequest, cv string) (prompt llm.Prompt, err error) {
	in.Input = strings.TrimSpace(in.Input)
	if in.Model != "" && !llm.ValidModel(in.Model) {
		return prompt, errors.New("model must be a Claude model id, such as " + llm.DefaultModel)
	}
	switch in.Kind {
	case "level", "topic", "answer":
		if !llm.ValidLevel(in.Level) {
			return prompt, errors.New("level must be beginner, intermediate or advanced")
		}
	case "questions":
	case "feedback":
		var m llm.Metrics
		if err := json.Unmarshal([]byte(in.Input), &m); err != nil || !m.Valid() {
			return prompt, errors.New("input must be the session metrics as JSON")
		}
		return llm.FeedbackPrompt(m), nil
	default:
		return prompt, errors.New("kind must be level, topic, answer, questions or feedback")
	}

	if in.Kind == "level" {
		in.Input = ""
		return llm.LevelPrompt(in.Level), nil
	}
	if utf8.RuneCountInString(in.Input) > maxInput {
		return prompt, errors.New("input is longer than 4000 characters")
	}
	if in.Input == "" && in.Kind != "questions" {
		return prompt, errors.New("input is required")
	}
	if strings.TrimSpace(cv) == "" && in.Kind != "topic" {
		return prompt, errors.New("save your résumé first")
	}
	switch in.Kind {
	case "topic":
		return llm.TopicPrompt(in.Level, in.Input), nil
	case "answer":
		return llm.AnswerPrompt(in.Level, in.Input, cv), nil
	}
	return llm.QuestionsPrompt(in.Input, cv), nil
}

// title names a generated practice text in the library.
func title(in generateRequest) string {
	name := []rune(strings.Join(strings.Fields(in.Input), " "))
	if len(name) > maxTitle {
		name = append(name[:maxTitle], '.', '.', '.')
	}
	switch in.Kind {
	case "topic":
		return "Topic: " + string(name)
	case "answer":
		return "Answer: " + string(name)
	}
	return "Free passage (" + in.Level + ")"
}

// questionLines keeps one question per line, without blank lines, numbers or bullets.
func questionLines(text string) string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(listMarker.ReplaceAllString(strings.TrimSpace(line), ""))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}
