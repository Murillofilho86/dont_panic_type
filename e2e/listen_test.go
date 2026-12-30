//go:build e2e

package e2e_test

import (
	"fmt"
	"testing"
)

// brands makes the page see the browser that these brands name.
func (b *browser) brands(names ...string) {
	b.t.Helper()
	list := "["
	for _, name := range names {
		list += fmt.Sprintf(`{ brand: %q, version: '159' },`, name)
	}
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `Object.defineProperty(navigator, 'userAgentData', {
		configurable: true, value: { brands: ` + list + `] } })`}, nil)
}

// fakeVoice replaces the browser's speech with one that records what it is asked to
// read, so that nothing is heard. window.reading holds what is still to be read.
func (b *browser) fakeVoice() {
	b.t.Helper()
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `{
		const voices = [
			{ name: 'Google Deutsch', lang: 'de-DE', localService: false },
			{ name: 'Google US English', lang: 'en-US', localService: false },
		];
		window.spoken = [];
		window.reading = [];
		window.rates = [];
		window.canceled = 0;
		window.SpeechSynthesisUtterance = class extends EventTarget {
			constructor(text) { super(); this.text = text; }
		};
		const synth = Object.assign(new EventTarget(), {
			getVoices: () => voices,
			speak(u) { window.spoken.push({ text: u.text, voice: u.voice.name, lang: u.lang }); window.reading.push(u); window.rates.push(u.rate); },
			cancel() { window.canceled += 1; window.reading = []; },
		});
		Object.defineProperty(window, 'speechSynthesis', { configurable: true, value: synth });
		window.endReading = () => window.reading.splice(0).forEach((u) => u.dispatchEvent(new Event('end')));
	}`}, nil)
}

// listen checks the button and the line that says why it is off.
func (b *browser) listen(label string, enabled bool, reason string) {
	b.t.Helper()
	b.wait(fmt.Sprintf(`document.getElementById('listen').textContent === %q
		&& document.getElementById('listen').disabled === %v
		&& document.getElementById('listen-reason').textContent === %q`, label, !enabled, reason))
	b.check(`document.getElementById('listen').checkVisibility()`, "Listen is visible")
}

const afterResult = "Listen is available once you finish the text."

func TestListenOnlyInChrome(t *testing.T) {
	b := newPracticeBrowser(t)
	b.brands("Not)A;Brand", "Chromium")
	b.fakeVoice() // a voice is not enough: the browser has to be Chrome
	xdg := t.TempDir()
	seedTexts(t, xdg, `{"id":"c1","title":"Code: Go","kind":"code","body":"x := 1"}`)
	a := open(t, b, xdg)

	b.ownText("", "Read me aloud.")
	b.practising("Own text")
	b.listen("Listen", false, "Listen is only available in Google Chrome.")
	b.check(`document.getElementById('listen-note').textContent === ''`, "no voice note outside Chrome")
	b.checkWidth("Practice with Listen off")
	b.click("#listen")
	b.check(`window.spoken.length === 0`, "nothing is read")

	b.click(`a[data-page="texts"]`)
	b.libraryCount(1)
	b.click(`#library button[aria-label^="Practice"]`)
	b.practising("Code: Go")
	b.check(`!document.getElementById('listen-row').checkVisibility()`, "code is never read")
	b.noErrors()
	a.stop()
}

func TestListen(t *testing.T) {
	b := newPracticeBrowser(t)
	b.brands("Not)A;Brand", "Chromium", "Google Chrome")
	b.fakeVoice()
	xdg := t.TempDir()
	a := open(t, b, xdg)

	// Full text: before typing, in sentences, with the US voice.
	b.ownText("", "Hello there. Bye now!")
	b.practising("Own text")
	b.listen("Listen", true, "")
	if got := b.text("#listen-note"); got != "Online voice: Chrome sends the text to Google." {
		t.Errorf("note = %q", got)
	}
	b.checkWidth("Practice with Listen on")
	b.click("#listen")
	b.listen("Stop", true, "")
	b.check(`JSON.stringify(window.spoken) === JSON.stringify([
		{ text: 'Hello there.', voice: 'Google US English', lang: 'en-US' },
		{ text: 'Bye now!', voice: 'Google US English', lang: 'en-US' }])`, "two sentences read by the US voice")
	b.check(`document.activeElement.id === 'typing-input'`, "the next key goes to the text")
	b.eval(`window.endReading()`, nil)
	b.listen("Listen", true, "")

	// Stop, the first key and Restart end the reading. The clock starts at the first key.
	b.click("#listen")
	b.click("#listen")
	b.listen("Listen", true, "")
	b.click("#listen")
	b.eval(`window.canceled = 0`, nil)
	b.typeText("H")
	b.listen("Listen", true, "")
	b.check(`window.canceled === 1`, "the first key stops the reading")
	b.check(`document.getElementById('metric-progress').textContent !== '0%'`, "the key was typed")
	b.click("#listen")
	b.click("#restart")
	b.listen("Listen", true, "")
	b.check(`window.reading.length === 0`, "Restart stops the reading")

	// A failure is shown; it says nothing about the text.
	b.click("#listen")
	b.eval(`window.reading[0].dispatchEvent(Object.assign(new Event('error'), { error: 'network' }))`, nil)
	b.listen("Listen", true, "The text could not be read (network).")
	b.check(`document.getElementById('listen-reason').classList.contains('error')`, "shown as an error")
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText("Hello there. Bye now!")
	b.saved()
	b.listen("Listen", true, "")

	// A recall stage: only in the result, so that the text is not given away.
	b.choose("stage", "gaps")
	b.listen("Listen", false, afterResult)
	b.check(`document.getElementById('listen-note').textContent === ''`, "the note waits until Listen can read")
	b.checkWidth("Gaps with Listen off")
	b.eval(`(document.getElementById('typing-input').focus(), true)`, nil)
	b.typeText("Hello there. Bye now!")
	b.saved()
	b.listen("Listen", true, "")
	b.click("#listen")
	b.listen("Stop", true, "")
	b.click(`a[data-page="texts"]`)
	b.wait(`document.getElementById('listen').textContent === 'Listen'`) // leaving the screen stops it
	b.check(`window.reading.length === 0`, "nothing left to read")

	// The weekly check: only in the result, so that it stays comparable.
	b.wait(`!document.getElementById('check-practice').disabled`)
	b.click("#check-practice")
	b.practising("")
	b.listen("Listen", false, afterResult)
	b.noErrors()
	a.stop()
}
