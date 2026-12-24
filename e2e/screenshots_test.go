//go:build e2e

package e2e_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestScreenshots takes the pictures of docs/MANUAL.md. Everything in them is
// invented. Run it with "make screenshots" after changing a screen.
func TestScreenshots(t *testing.T) {
	out := os.Getenv("SCREENSHOTS")
	if out == "" {
		t.Skip(`run "make screenshots" to update the pictures of the manual`)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	b := newPracticeBrowser(t)
	b.call("Emulation.setScrollbarsHidden", map[string]any{"hidden": true}, nil)
	size := func(w, h int) {
		b.call("Emulation.setDeviceMetricsOverride",
			map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": false}, nil)
	}
	// shoot saves the element that matches selector, cut at 640px if it is a long list.
	shoot := func(name, selector string) {
		t.Helper()
		b.wait(`document.fonts.status === 'loaded'`)
		var clip map[string]float64
		b.eval(fmt.Sprintf(`(() => { const r = document.querySelector(%q).getBoundingClientRect();
			return { x: r.x + scrollX, y: r.y + scrollY, width: r.width, height: r.height, scale: 1 }; })()`, selector), &clip)
		if name == "library" {
			clip["height"] = min(clip["height"], 640)
		}
		var shot struct{ Data string }
		b.call("Page.captureScreenshot", map[string]any{"format": "png", "clip": clip, "captureBeyondViewport": true}, &shot)
		png, err := base64.StdEncoding.DecodeString(shot.Data)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, name+".png"), png, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	xdg := t.TempDir()
	seedManual(t, xdg)
	f := newClaude(t)
	a := openEnv(t, b, xdg, f.signedIn())
	b.eval(`(document.getElementById('cv-recipient').textContent = 'Anthropic', true)`, nil) // not the fake server

	// Today: two answers of the plan are due.
	size(1200, 900)
	b.wait(`document.querySelectorAll('#today-due li').length === 2`)
	shoot("today", "#today")

	// Texts: an interview answer, from the suggested question to Review.
	size(1200, 900)
	const question = "How do you find the cause of a slow request?"
	b.fill("interview-context", "Technical interview")
	b.fill("role", "Backend developer")
	f.answer(text(question + "\nTell me about a service you designed.\nHow do you test a change before a release?"))
	b.click("#questions-generate")
	b.wait(`document.querySelectorAll('#suggestions button').length === 3`)
	b.click("#suggestions button")
	const answer = "First I look at the metrics to see when the problem started and which requests are slow. " +
		"Then I follow one slow request through the logs, from the first service to the database. " +
		"In my last project the cause was a query without an index. I added the index, measured again, " +
		"and the response time went from two seconds to ninety milliseconds. After that I wrote an alert, " +
		"so the team would know before the users did."
	f.answer(text(answer))
	b.click("#answer-generate")
	b.status("interview-status", "Saved to the library and opened in Review.")
	b.eval(`(document.getElementById('points-recipient').textContent = 'Anthropic', true)`, nil)
	f.answer(text("Check the metrics for the start\nFollow one slow request in the logs\nFound a query without an index\n" +
		"Added it: two seconds to ninety milliseconds\nWrote an alert for the team"))
	b.click("#points-suggest")
	b.status("points-status", "Edit the key points, then save.")
	b.click("#text-form button[type=submit]")
	b.status("text-status", "Changes saved.")
	shoot("texts", "#page-texts .columns")
	shoot("library", `section[aria-labelledby="library-heading"]`)

	// Practice: some typing with two corrected errors, then the result.
	size(1366, 650)
	b.click("#text-practice")
	b.question("Question: " + question)
	b.chooseLayout("us")
	b.eval(`document.getElementById('typing-input').focus()`, nil)
	b.clock()
	typeUntil := func(from, to int) {
		for i := from; i < to; i++ {
			b.eval(`window.fakeNow += 210`, nil)
			if i == 21 || i == 60 || i == 190 {
				b.typeText("x")
			}
			b.typeText(answer[i : i+1])
		}
	}
	const middle = 152
	typeUntil(0, middle)
	shoot("practice", "body")
	b.choose("stage", "letters")
	b.eval(`document.getElementById('typing-input').focus()`, nil)
	const remembered = 97 // the next letter is hidden
	b.typeText(answer[:remembered])
	shoot("recall", "body")
	b.choose("stage", "full")
	b.eval(`document.getElementById('typing-input').focus()`, nil)
	typeUntil(0, middle)
	typeUntil(middle, len(answer))
	b.saved()
	f.answer(text("Good rhythm, with only three errors, and no key was missed twice. Keep this pace for a few " +
		"more sessions, and aim for no errors before you try to go faster."))
	b.click("#feedback-generate")
	b.wait(`document.getElementById('feedback-comment').textContent !== ''`)
	shoot("result", "#result")

	// In your own words: what was typed, beside the answer and the points.
	size(1200, 900)
	b.choose("stage", "points")
	b.wait(`!document.getElementById('free').hidden`)
	b.eval(`(document.getElementById('free-input').focus(), true)`, nil)
	b.typeText("I start with the metrics, to know when it began. Then I follow one slow request in the logs. " +
		"Once the cause was a query with no index, and adding it took us from two seconds to ninety milliseconds.")
	b.click("#free-done")
	for _, i := range []int{1, 2, 3, 4} {
		b.click(fmt.Sprintf("#compare-points label:nth-child(%d) input", i))
	}
	b.eval(`(document.activeElement.blur(), true)`, nil)
	shoot("compare", "#compare")
	size(1366, 650)

	// Code, with the cursor at the end of a line.
	b.click(`a[data-page="texts"]`)
	b.fill("code-language", "Python")
	b.fill("code-context", "LeetCode: two sum")
	code := []string{"# Find two numbers that add up to the target.", "def two_sum(nums, target):", "    seen = {}",
		"    for i, num in enumerate(nums):", "        rest = target - num", "        if rest in seen:",
		"            return [seen[rest], i]", "        seen[num] = i", "", "print(two_sum([2, 7, 11, 15], 9))  # [0, 1]"}
	f.answer(text(strings.Join(code, "\n")))
	b.click("#code-generate")
	b.status("code-status", "Saved to the library and opened in Review.")
	b.click("#text-practice")
	b.practising("Code: Python, LeetCode: two sum")
	b.eval(`document.getElementById('typing-input').focus()`, nil)
	for i, line := range code[:4] {
		if i > 0 {
			b.press("Enter", "\r", 13, 0)
		}
		for _, char := range strings.TrimSpace(line) {
			b.eval(`window.fakeNow += 260`, nil)
			b.typeText(string(char))
		}
	}
	shoot("code", "body")

	// Review, with a pasted solution.
	size(1200, 900)
	b.click(`a[data-page="texts"]`)
	b.click("#text-new")
	b.fill("text-title", "NeetCode: contains duplicate")
	b.fill("text-body", "def has_duplicate(nums):\n    seen = set()\n    for num in nums:\n        if num in seen:\n"+
		"            return True\n        seen.add(num)\n    return False")
	b.click("#text-code")
	b.eval(`(document.querySelector('.columns').style.alignItems = 'start', true)`, nil) // no empty space below
	shoot("own-code", "#text-form")

	b.click(`a[data-page="progress"]`)
	b.wait(`document.querySelectorAll('#session-rows tr').length > 0`)
	shoot("progress", "#page-progress")
	b.noErrors()
	a.stop()
}

// seedManual saves an invented résumé, library and history.
func seedManual(t *testing.T, xdg string) {
	t.Helper()
	at := func(daysAgo int) string {
		return time.Now().AddDate(0, 0, -daysAgo).Format(time.RFC3339)
	}
	saved := func(id, kind, title, level, context, body string, daysAgo int) map[string]any {
		return map[string]any{"id": id, "kind": kind, "title": title, "level": level, "context": context,
			"body": body, "created": at(daysAgo)}
	}
	practised := []session{
		{Title: "Intermediate: Learning to cook", Kind: "builtin"}, {Title: "Topic: Deadlines", Kind: "topic", TextID: "1"},
		{Title: "Code: Go, Unit tests", Kind: "code"}, {Title: "Answer: Why this company?", Kind: "answer", TextID: "q10"},
	}
	var sessions []session
	for i := range 10 {
		p := practised[i%len(practised)]
		if i%7 == 1 {
			p = session{Title: "Intermediate: Weekly check", Kind: "check"}
		}
		sessions = append(sessions, session{
			Date: at(12 - i), Title: p.Title, Kind: p.Kind, TextID: p.TextID, Level: "intermediate", Stage: "full", Layout: "us",
			WPM: 41 + float64(i)*1.3 + float64(i%3)*1.5, Accuracy: floor1(92.4 + float64(i%4)*0.9 + float64(i)*0.35), Seconds: 95 + float64(i%4)*12,
			Keys: map[string]int{"p": 1 + i%3, "x": i % 2, "b": 1, "e": 1}, Words: map[string]int{"because": 1 + i%2, "through": i % 2},
			KeyStats: map[string]keyStat{
				"e": {Typed: 62, Missed: 1, MS: 50 * 190, Timed: 50}, "t": {Typed: 45, MS: 30 * 205, Timed: 30},
				"p": {Typed: 14, Missed: 1 + i%3, MS: 9 * 290, Timed: 9}, "b": {Typed: 10, Missed: 1, MS: 5 * 315, Timed: 5},
				"x": {Typed: 6, Missed: i % 2, MS: 4 * 430, Timed: 4},
			},
		})
	}
	// A drill, so that Progress can compare its keys before and after.
	sessions = append(sessions, session{Date: at(7), Title: "Drill: p x b", Kind: "drill", Targets: "p x b",
		Stage: "full", Layout: "us", WPM: 33, Accuracy: 91.2, Seconds: 70})
	// A recall with a prediction, so that Progress can say how far off it was.
	guess := 14
	sessions = append(sessions, session{Date: at(2), Title: "Answer: What is a good test?", TextID: "q8", Kind: "answer",
		Level: "intermediate", Stage: "gaps", Layout: "us", Asked: 15, Recalled: 12, Predicted: &guess, Seconds: 84})
	texts := []any{
		saved("1", "topic", "Topic: Deadlines", "beginner", "A client meeting",
			"The team met the client on Monday to agree on a new date for the release.", 6),
		saved("2", "drill", "Drill: p b because", "beginner", "",
			"Bob packed the blue paper bags because the shop opened before breakfast.", 3),
		saved("3", "code", "Code: Go, LeetCode: two pointers", "beginner", "LeetCode: two pointers",
			"func reverse(s []byte) {\n    for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {\n        s[i], s[j] = s[j], s[i]\n    }\n}", 2),
	}
	questions := []string{"Tell me about yourself.", "What are you proud of?", "How do you handle conflict?",
		"Why are you leaving your job?", "What do you do under pressure?", "How do you learn a new tool?",
		"Tell me about a mistake.", "How do you review code?", "What is a good test?", "Where do you want to grow?",
		"Why this company?"}
	for i, question := range questions {
		texts = append(texts, saved(fmt.Sprintf("q%d", i), "answer", "Answer: "+question, "intermediate", "HR interview",
			"I have followed your work for years, and I like how openly the team shares what it learns.", len(questions)-i))
	}
	// The newest answers are in the plan: one late, one new and one done today.
	day := func(ahead int) string { return time.Now().AddDate(0, 0, ahead).Format("2006-01-02") }
	for i, p := range []map[string]any{{"on": true, "passed": 1, "last": day(-3)}, {"on": true},
		{"on": true, "passed": 2, "last": day(0)}} {
		texts[len(texts)-1-i].(map[string]any)["plan"] = p
	}
	raw, err := json.Marshal(map[string]any{
		"interviewDate": day(12),
		"cv":            "Backend developer with six years of experience in Go and Python.\nBuilt payment and search services used by two million people.",
		"texts":         texts,
		"sessions":      sessions,
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(xdg, "dont-panic-type")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}
