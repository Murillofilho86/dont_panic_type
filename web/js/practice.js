// DOM code of the Practice screen. The text is only inserted with textContent.
import { watchCapsLock } from './caps-lock.js';
import {
  charClass, createEngine, floor1, round1, formatTime, isDone, keyLabel, metrics, sessionResult, typeChar,
} from './engine.js';
import { captureTyping } from './input.js';
import { initKeyboard } from './keyboard.js';
import { initLayoutPicker } from './layout-picker.js';
import { keysFor } from './layouts.js';
import { feedbackInput, unavailableReason } from './llm.js';
import { preferenceCookie, readPreference } from './prefs.js';
import { questionOf } from './review.js';
import { showRunning, showStatus } from './status.js';
import { normalizeCode, normalizeText } from './text.js';
import { showWeak } from './weak-list.js';

const byId = (id) => document.getElementById(id);
const HANDS_PREFERENCE = 'dpt-hands';

// availability resolves to the reason why the LLM actions are off, or ''.
// onSessionSaved is called after each session reaches the server.
export function initPractice(api, availability, onSessionSaved) {
  const area = byId('typing-area');
  const field = byId('typing-input');
  const view = byId('practice-text');
  const retry = byId('result-retry');
  const commentButton = byId('feedback-generate');
  const commentStatus = byId('feedback-status');
  const comment = byId('feedback-comment');
  let off = unavailableReason();
  let asking = null; // stops the clock of the comment being written
  let practised = null; // the item being typed; the session says what it was
  let text = '';
  let code = false; // the text is source code
  let spans = [];
  let state = null;
  let session = null; // the finished session, kept in order to retry saving it
  let timer = null;
  let layout = null;
  let noDeadKeys = false;
  const keyboard = initKeyboard();

  // Shows on the keyboard and hands how to type the character at the cursor.
  function showNextKey() {
    const next = state && !isDone(state) ? keysFor(layout, text[state.pos]) : null;
    keyboard.setTarget(next);
    const hint = next?.dead && !noDeadKeys ? `${text[state.pos]} is a dead key: press the key, then Space.` : '';
    // Rewriting the same text would make screen readers repeat it.
    if (byId('dead-hint').textContent !== hint) byId('dead-hint').textContent = hint;
  }

  watchCapsLock(document, (on) => {
    keyboard.showCapsLock(on);
    byId('caps-hint').textContent = on ? 'Caps Lock is on' : '';
  });

  const picker = initLayoutPicker(api, (next, nextNoDeadKeys) => {
    if (next === layout && nextNoDeadKeys === noDeadKeys) return;
    layout = next;
    noDeadKeys = nextNoDeadKeys;
    keyboard.setLayout(layout);
    showNextKey();
  });

  const handsToggle = byId('hands-toggle');
  handsToggle.checked = readPreference(document.cookie, HANDS_PREFERENCE) !== 'off';
  keyboard.showHands(handsToggle.checked);
  handsToggle.addEventListener('change', () => {
    document.cookie = preferenceCookie(HANDS_PREFERENCE, handsToggle.checked ? 'on' : 'off');
    keyboard.showHands(handsToggle.checked);
  });

  function updateMetrics() {
    const { seconds, wpm, accuracy, progress } = metrics(state, performance.now());
    // In the first second the speed is meaningless.
    byId('metric-wpm').textContent = seconds >= 1 ? Math.round(round1(wpm)) : '-';
    byId('metric-accuracy').textContent = `${floor1(accuracy)}%`;
    byId('metric-progress').textContent = `${Math.floor(progress)}%`;
    byId('metric-errors').textContent = state.errors;
  }

  function stopTimer() {
    clearInterval(timer);
    timer = null;
  }

  const paint = (i) => {
    if (!spans[i]) return;
    spans[i].className = charClass(state, i);
    spans[i].classList.toggle('line-end', text[i] === '\n');
  };

  // Keeps the cursor on the second visible line.
  function scrollToCursor() {
    const cursor = spans[state.pos];
    const lineHeight = parseFloat(getComputedStyle(view).lineHeight);
    if (cursor) view.scrollTop = cursor.offsetTop - spans[0].offsetTop - lineHeight;
  }

  function onChar(char) {
    if (!state || isDone(state)) return;
    if (char === '\n' && !code) return; // Enter is only part of code
    const previous = state.pos;
    state = typeChar(state, char, performance.now());
    paint(previous);
    paint(state.pos);
    scrollToCursor();
    updateMetrics();
    showNextKey();
    timer ??= setInterval(updateMetrics, 500);
    if (isDone(state)) finish();
  }

  const typing = captureTyping(field, onChar);

  function updateCommentButton() {
    commentButton.disabled = Boolean(off || asking);
    byId('feedback-reason').textContent = off;
  }

  function resetComment() {
    asking?.();
    asking = null;
    comment.textContent = '';
    showStatus(commentStatus, '');
    updateCommentButton();
  }

  // The instructor gets the metrics only, never the text or the résumé.
  async function askForComment() {
    const current = session;
    if (!current || off || asking) return;
    comment.textContent = '';
    asking = showRunning(commentStatus, byId('feedback-clock'), 'The instructor is writing... This can take up to 3 minutes.');
    updateCommentButton();
    let text = '';
    let failure = '';
    try {
      ({ text } = await api.generate('feedback', feedbackInput(current)));
    } catch (error) {
      failure = error.message;
    }
    if (session !== current) return; // restarted meanwhile: the comment is about another run
    asking();
    asking = null;
    showStatus(commentStatus, failure, Boolean(failure));
    comment.textContent = text;
    updateCommentButton();
    if (document.activeElement === document.body && commentButton.checkVisibility()) commentButton.focus();
  }

  commentButton.addEventListener('click', askForComment);
  updateCommentButton();
  availability.then((reason) => {
    off = reason;
    updateCommentButton();
  });

  function restart() {
    stopTimer();
    typing.reset();
    state = createEngine(text, code);
    session = null;
    resetComment();
    field.disabled = false;
    area.classList.remove('done');
    byId('result').hidden = true;
    byId('keyboard').hidden = false;
    byId('restart').hidden = false;
    showNextKey();
    spans.forEach((_, i) => paint(i));
    view.scrollTop = 0;
    updateMetrics();
  }

  function showSaveStatus(message, failed = false) {
    const status = byId('result-status');
    status.classList.toggle('error', failed);
    status.textContent = message;
    retry.hidden = !failed;
  }

  async function save() {
    const current = session;
    showSaveStatus('Saving the session...');
    try {
      await api.saveSession(current);
      onSessionSaved();
      if (session === current) showSaveStatus('Session saved.');
    } catch (error) {
      if (session === current) showSaveStatus(`Error: the session was not saved. ${error.message}`, true);
    }
  }

  function finish() {
    stopTimer();
    session = sessionResult(practised, state, new Date(), layout);
    byId('result-wpm').textContent = Math.round(session.wpm);
    byId('result-accuracy').textContent = `${session.accuracy}%`;
    byId('result-time').textContent = formatTime(session.seconds);
    showWeak(byId('result-keys'), session.keys, keyLabel);
    showWeak(byId('result-words'), session.words, (word) => word);
    area.classList.add('done');
    byId('keyboard').hidden = true; // the result takes its place
    byId('restart').hidden = practised.kind === 'check'; // once a week
    byId('result').hidden = false;
    byId('result-heading').focus();
    field.disabled = true;
    save();
  }

  field.addEventListener('focus', () => area.classList.remove('blurred'));
  field.addEventListener('blur', () => area.classList.add('blurred'));
  // A click anywhere on the text goes to the hidden field, and never takes the focus from it.
  area.addEventListener('mousedown', (event) => {
    event.preventDefault();
    field.focus({ preventScroll: true });
  });
  byId('restart').addEventListener('click', () => {
    restart();
    field.focus();
  });
  retry.addEventListener('click', () => {
    byId('result-heading').focus(); // the button disappears while saving
    save();
  });

  return {
    // Prepares a text. Returns an error message, or '' on success.
    load(item) {
      const isCode = item.kind === 'code';
      const normalized = isCode ? normalizeCode(item.body) : normalizeText(item.body);
      if (!normalized) return 'There is nothing to type in this text once unsupported characters are removed.';
      practised = item;
      text = normalized;
      code = isCode;
      view.classList.toggle('code', code);
      spans = [...text].map((char) => {
        const span = document.createElement('span');
        span.textContent = char;
        return span;
      });
      view.replaceChildren(...spans);
      byId('practice-title').textContent = item.title;
      byId('practice-title').title = item.title; // a long one is cut off
      const question = questionOf(item);
      byId('practice-question').textContent = question && `Question: ${question}`;
      byId('practice-question').hidden = !question;
      byId('practice-title').hidden = Boolean(question); // it is the same question, cut off
      byId('practice-question').scrollTop = 0;
      byId('practice-empty').hidden = true;
      byId('practice-session').hidden = false;
      restart();
      picker.detect(); // the system layout may have changed since the last text
      return '';
    },
    focus() {
      field.focus({ preventScroll: true });
    },
  };
}
