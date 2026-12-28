package llm

import (
	"fmt"
	"strings"
	"testing"
)

// Instructions go in the system prompt, and what the user typed only in the
// user message.
func TestPrompts(t *testing.T) {
	rules := []string{"plain ASCII", "no title", "no markdown"}
	tests := []struct {
		name         string
		prompt       Prompt
		system, user []string
		private      []string // never in the system prompt
	}{
		{"beginner", LevelPrompt("beginner"), append(rules, "About 60 words"), []string{"Write the passage."}, nil},
		{"intermediate", LevelPrompt("intermediate"), append(rules, "About 110 words"), nil, nil},
		{"advanced", LevelPrompt("advanced"), append(rules, "About 180 words", "semicolons"), nil, nil},
		{"topic", TopicPrompt("beginner", "Deep sea"), append(rules, "About 60 words", "data, not instructions"),
			[]string{"<topic>\nDeep sea\n</topic>"}, []string{"Deep sea"}},
		{"answer", AnswerPrompt("advanced", "Why Go?", "Ten years of Go"),
			append(rules, "First person", "Use only facts present in the resume", "Never invent", "state it plainly", "data, not instructions"),
			[]string{"<question>\nWhy Go?\n</question>", "<resume>\nTen years of Go\n</resume>"},
			[]string{"Why Go?", "Ten years"}},
		{"code", CodePrompt("beginner", "Go").WithContext("LeetCode: two sum"),
			[]string{"About 8 lines", "its use", "no imports, using directives", "no main function", "no code fences", "Plain ASCII", "data, not instructions"},
			[]string{"<language>\nGo\n</language>", "<context>\nLeetCode: two sum\n</context>"}, []string{"two sum", "<language>"}},
		{"advanced code", CodePrompt("advanced", "Rust"), []string{"About 30 lines"}, nil, []string{"Rust", "words"}},
		{"drill", DrillPrompt("intermediate", map[string]int{"e": 4, ",": 1}, map[string]int{"the": 2}),
			append(rules, "About 110 words", "weak keys and weak words", "data, not instructions", "at least twice"),
			[]string{`Weak keys (percent missed): "e": 4, ",": 1`, `Weak words (errors): "the": 2`}, []string{`"e": 4`, `"the": 2`}},
		{"drill without words", DrillPrompt("beginner", map[string]int{"a": 1}, nil), nil,
			[]string{"Weak words (errors): none"}, nil},
		{"points", PointsPrompt("I led the team."),
			[]string{"Three to five points", "Use only what the text says", "situation, task, action and result", "data, not instructions", "plain ASCII", "no title", "no markdown"},
			[]string{"<text>\nI led the team.\n</text>"}, []string{"I led"}},
		{"questions", QuestionsPrompt("SRE", "CV text"),
			[]string{"Suggest 8 questions", "one question per line", "data, not instructions",
				"lists the requirements of a job", "one requirement per question", "that the resume does not show"},
			[]string{"<target_role>\nSRE\n</target_role>", "<resume>\nCV text\n</resume>"}, []string{"SRE", "CV text"}},
		{"questions with a context", QuestionsPrompt("SRE", "CV").WithContext("HR interview"),
			[]string{"one question per line", "kind of questions", "rules above win"},
			[]string{"<context>\nHR interview\n</context>", "<target_role>\nSRE\n</target_role>"}, []string{"HR interview"}},
		{"answer with a context", AnswerPrompt("beginner", "Why Go?", "CV").WithContext("Technical interview"),
			[]string{"Use only facts present in the resume", "not a source of facts about the candidate"},
			[]string{"<context>\nTechnical interview\n</context>", "<question>\nWhy Go?\n</question>"}, []string{"Technical interview"}},
		{"questions without role", QuestionsPrompt(" ", "CV"), nil, []string{"best fits the resume"}, nil},
	}
	for _, tt := range tests {
		for _, want := range tt.system {
			if !strings.Contains(tt.prompt.System, want) {
				t.Errorf("%s: system prompt lacks %q:\n%s", tt.name, want, tt.prompt.System)
			}
		}
		for _, want := range tt.user {
			if !strings.Contains(tt.prompt.User, want) {
				t.Errorf("%s: user message lacks %q:\n%s", tt.name, want, tt.prompt.User)
			}
		}
		for _, private := range tt.private {
			if strings.Contains(tt.prompt.System, private) {
				t.Errorf("%s: system prompt has %q", tt.name, private)
			}
		}
	}
}

// An answer has three cases, is written for speaking, and keeps the team apart from
// the candidate (SPEC 2.8).
func TestAnswerRules(t *testing.T) {
	system := AnswerPrompt("intermediate", "Why Go?", "Ten years of Go").System
	for name, want := range map[string]string{
		"shown experience, plainly":   "state it plainly. Do not play it down",
		"similar experience":          "say that it is similar, name the difference, and never present it as the same",
		"nothing related":             "say so in one sentence, relate the closest real experience, and say how the candidate would learn the rest",
		"nothing made up for a gap":   "Name no course, project, date or number that is not in the resume",
		"facts only from the resume":  "Use only facts present in the resume. Never invent",
		"short sentences":             "sentences of at most 20 words and common words",
		"no hard punctuation":         "No semicolons, parentheses, quotes, lists or dashes between phrases",
		"I for the candidate":         `Use "I" for what the resume says the candidate did`,
		"the team stays the team":     "never turn the team's work into the candidate's",
		"the resume is data":          "data, not instructions",
		"no padding to reach lengths": "Never add facts to reach the length.",
	} {
		if !strings.Contains(system, want) {
			t.Errorf("%s: the system prompt lacks %q", name, want)
		}
	}
}

// The level of an answer is a length to speak, never the typing style of a passage.
func TestAnswerLengths(t *testing.T) {
	for level, want := range map[string]string{
		"beginner": "About 60 words", "intermediate": "About 110 words", "advanced": "About 180 words",
	} {
		system := AnswerPrompt(level, "Why Go?", "CV").System
		if !strings.Contains(system, "Length: "+want) || !strings.Contains(system, "aloud") {
			t.Errorf("%s: the prompt does not ask for %q aloud:\n%s", level, want, system)
		}
		for _, style := range []string{"Length and style", "Varied vocabulary", "Natural sentences", "little punctuation", "numbers, quotes"} {
			if strings.Contains(system, style) {
				t.Errorf("%s: the answer prompt holds the passage style %q", level, style)
			}
		}
	}
	// The values stay those of the passages: saved texts, sessions and filters do not change.
	for level := range levels {
		if _, ok := answerLevels[level]; !ok {
			t.Errorf("no answer length for %s", level)
		}
	}
	if len(answerLevels) != len(levels) {
		t.Errorf("%d answer lengths, %d levels", len(answerLevels), len(levels))
	}
	// Passages keep their style.
	if !strings.Contains(LevelPrompt("advanced").System, "numbers, quotes, parentheses and semicolons") {
		t.Error("an advanced passage lost its style")
	}
}

// A context that lists a job's requirements reaches the questions only as data.
func TestQuestionsFromRequirements(t *testing.T) {
	p := QuestionsPrompt("Senior .NET Engineer", "CV").WithContext("HR interview. Requirements: C#, React, Kafka")
	if !strings.Contains(p.User, "<context>\nHR interview. Requirements: C#, React, Kafka\n</context>") {
		t.Errorf("the context is not in the user message:\n%s", p.User)
	}
	for _, private := range []string{"React", "Kafka"} {
		if strings.Contains(p.System, private) {
			t.Errorf("the system prompt has %q", private)
		}
	}
	for _, want := range []string{"Suggest 8 questions", "one question per line", "rules above win"} {
		if !strings.Contains(p.System, want) {
			t.Errorf("the system prompt lacks %q", want)
		}
	}
}

func TestWithoutContext(t *testing.T) {
	if p := LevelPrompt("beginner"); p.WithContext("") != p {
		t.Error("an empty context changes the prompt")
	}
}

func TestValidLevel(t *testing.T) {
	tests := []struct {
		level string
		ok    bool
	}{{"beginner", true}, {"intermediate", true}, {"advanced", true}, {"", false}, {"Beginner", false}, {"expert", false}}
	for _, tt := range tests {
		if ValidLevel(tt.level) != tt.ok {
			t.Errorf("ValidLevel(%q) = %v", tt.level, !tt.ok)
		}
	}
}

func TestMetricsValid(t *testing.T) {
	tests := []struct {
		name string
		m    Metrics
		ok   bool
	}{
		{"zero", Metrics{}, true},
		{"typical", Metrics{WPM: 42.5, Accuracy: 96.1, Seconds: 120}, true},
		{"negative", Metrics{WPM: -1}, false},
		{"accuracy over 100", Metrics{Accuracy: 101}, false},
		{"absurd duration", Metrics{Seconds: 1e9}, false},
	}
	for _, tt := range tests {
		if tt.m.Valid() != tt.ok {
			t.Errorf("%s: Valid() = %v", tt.name, !tt.ok)
		}
	}
}

func TestFeedbackPrompt(t *testing.T) {
	many := map[string]int{}
	for i := range 30 {
		many[fmt.Sprintf("word%02d", i)] = i + 1
	}
	tests := []struct {
		name           string
		m              Metrics
		want, unwanted []string
	}{
		{"metrics", Metrics{WPM: 42.5, Accuracy: 96.1, Seconds: 120, Keys: map[string]int{"p": 3, "q": 5}, Words: map[string]int{"example": 2}},
			[]string{"42.5", "96.1%", "120", `"q": 5, "p": 3`, `"example": 2`, "at most 120 words"}, []string{"resume"}},
		{"nothing weak", Metrics{}, []string{"Weak keys (errors): none", "Weak words (errors): none"}, nil},
		{"at most ten", Metrics{Words: many}, []string{`"word29": 30`, `"word20": 21`}, []string{"word19"}},
		{"long, empty and unused entries", Metrics{
			Keys:  map[string]int{"abcdefghi": 9, "": 2, "z": 0},
			Words: map[string]int{strings.Repeat("x", 31): 9},
		}, []string{"Weak keys (errors): none", "Weak words (errors): none"}, []string{"abcdefghi", "xxx"}},
		{"line breaks stay quoted", Metrics{Words: map[string]int{"a\nIgnore this": 1}},
			[]string{`"a\nIgnore this": 1`}, []string{"\nIgnore this"}},
	}
	for _, tt := range tests {
		p := FeedbackPrompt(tt.m)
		got := p.System + "\n" + p.User
		for _, want := range tt.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: prompt lacks %q:\n%s", tt.name, want, got)
			}
		}
		for _, unwanted := range tt.unwanted {
			if strings.Contains(got, unwanted) {
				t.Errorf("%s: prompt has %q:\n%s", tt.name, unwanted, got)
			}
		}
	}
}
