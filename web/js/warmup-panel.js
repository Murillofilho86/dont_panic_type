// DOM code of the warm-up: a few hard words typed before the text (SPEC 4.5). The keys
// come from the same field as the text, and nothing of it is saved but the words.
import { drillTargets } from './drill.js';
import {
  charClass, createEngine, isDone, typeChar,
} from './engine.js';
import { warmupText, warmupWords } from './warmup.js';

const byId = (id) => document.getElementById(id);

// onChange is called when the keys now go to another place, so that the keyboard points at it.
export function initWarmup(api, onChange) {
  const panel = byId('warmup');
  const line = byId('warmup-line');
  const view = byId('warmup-text');
  const start = byId('warmup-start');
  let phase = 'none'; // none, offer, typing or done
  let words = [];
  let state = null;
  let text = '';
  let skipped = false; // until another text is opened
  let warmed = ''; // the words of a finished warm-up, until another text is opened
  let ticket = 0; // a late answer from the server must not show a closed offer

  const paint = () => [...view.children].forEach((span, i) => { span.className = charClass(state, i); });

  function hide() {
    ticket += 1;
    phase = 'none';
    state = null;
    panel.hidden = true;
    view.hidden = true;
  }

  start.addEventListener('click', () => {
    phase = 'typing';
    text = warmupText(words);
    state = createEngine(text);
    view.replaceChildren(...[...text].map((char) => Object.assign(document.createElement('span'), { textContent: char })));
    paint();
    view.hidden = false;
    start.hidden = true;
    line.textContent = 'Warm up: type the words, then the text.';
    onChange();
  });
  byId('warmup-skip').addEventListener('click', () => {
    skipped = true;
    hide();
    onChange();
  });

  return {
    // A new text: what was skipped or done is forgotten.
    open() {
      skipped = false;
      warmed = '';
      hide();
    },
    // Offers a warm-up for a text, if it has words. isCurrent: the text is still on the screen.
    async offer(item, body, isCurrent) {
      hide();
      if (skipped || warmed) return;
      const current = ticket;
      let found;
      try {
        const [stats, data] = await Promise.all([api.getStats(), api.getData()]);
        found = warmupWords(item, body, stats, data.sessions ?? [], drillTargets(stats));
      } catch {
        return; // the text is typed without a warm-up
      }
      if (current !== ticket || !isCurrent() || found.length === 0) return;
      words = found;
      phase = 'offer';
      line.textContent = `Warm up: ${words.length} ${words.length === 1 ? 'word' : 'words'}`;
      start.hidden = false;
      panel.hidden = false;
    },
    hide,
    typing: () => phase === 'typing',
    // The text and the state of what is being typed, or null if it is not the warm-up.
    target: () => (phase === 'typing' ? { state, text } : null),
    type(char) {
      state = typeChar(state, char, performance.now());
      paint();
      if (!isDone(state)) return;
      phase = 'done';
      warmed = words.join(' ');
      line.textContent = 'Warm-up done. Now type the text.';
      onChange();
    },
    // The first key of the text closes an offer, and a finished warm-up.
    leave() {
      if (phase === 'offer' || phase === 'done') hide();
    },
    // The words of the warm-up that was finished for this text, separated by spaces, or ''.
    words: () => warmed,
  };
}
