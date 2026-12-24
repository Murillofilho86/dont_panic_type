// DOM code of the Practice screen. The text is only inserted with textContent.
import { watchCapsLock } from './caps-lock.js';
import { targetsOf } from './drill.js';
import {
  charClass, createEngine, floor1, freeResult, round1, formatTime, isDone, isSecret, keyLabel, metrics, recallOf,
  sessionResult, typeChar,
} from './engine.js';
import { initFree } from './free-panel.js';
import { isFree, passes, pointLines } from './free.js';
import { hide, partWith } from './hide.js';
import { captureTyping } from './input.js';
import { initKeyboard } from './keyboard.js';
import { initLayoutPicker } from './layout-picker.js';
import { keysFor } from './layouts.js';
import { feedbackInput, unavailableReason } from './llm.js';
import { preferenceCookie, readPreference } from './prefs.js';
import { questionOf } from './review.js';
import { initSpeak } from './speak-panel.js';
import { showRunning, showStatus } from './status.js';
import { normalizeCode, normalizeText } from './text.js';
import { reviewText } from './today.js';
import { showLines, showWeak } from './weak-list.js';

const byId = (id) => document.getElementById(id);
const HANDS_PREFERENCE = 'dpt-hands';

// availability resolves to the reason why the LLM actions are off, or ''.
// onSessionSaved is called after each session reaches the server. startReview opens a
// planned text, and returns an error message or ''.
export function initPractice(api, availability, onSessionSaved, startReview) {
  const area = byId('typing-area');
  const field = byId('typing-input');
  const view = byId('practice-text');
  const retry = byId('result-retry');
  const commentButton = byId('feedback-generate');
  const commentStatus = byId('feedback-status');
  const comment = byId('feedback-comment');
  let off = unavailableReason();
  let asking = null; // stops the clock of the comment being written
  const stage = byId('stage');
  const repeat = byId('repeat');
  const planLine = byId('result-plan');
  const nextButton = byId('result-next');
  let nextReview = null; // the item the button starts
  let item = null; // as it was loaded
  let whole = ''; // all of its text, normalized
  let practised = null; // the item, or a part of it; the session says what it was
  let text = ''; // what is being typed
  let code = false; // the text is source code
  let spans = [];
  let state = null;
  let session = null; // the finished session, kept in order to retry saving it
  let timer = null;
  let layout = null;
  let noDeadKeys = false;
  const keyboard = initKeyboard();
  const free = initFree(finishFree);
  const speak = initSpeak(api);

  // Shows on the keyboard and hands how to type the character at the cursor.
  function showNextKey() {
    // A key that lights up would give a hidden character away.
    const next = state && !isDone(state) && !isSecret(state, state.pos) ? keysFor(layout, text[state.pos]) : null;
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
    const { asked, recalled } = recallOf(state);
    byId('metric-recall').textContent = `${recalled} of ${asked}`;
  }

  function stopTimer() {
    clearInterval(timer);
    timer = null;
  }

  const paint = (i) => {
    if (!spans[i]) return;
    const secret = isSecret(state, i);
    spans[i].textContent = secret ? '_' : text[i]; // hidden characters are not even in the page
    spans[i].className = charClass(state, i);
    spans[i].classList.toggle('secret', secret);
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
    state.hiddenAt.get(state.pos)?.positions.forEach(paint); // it may have to be shown now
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

  // What any new run clears, typed or not.
  function clear() {
    stopTimer();
    typing.reset();
    free.close();
    speak.close();
    byId('practice-session').classList.toggle('recall', stage.value !== 'full');
    byId('practice-session').classList.toggle('free', isFree(stage.value));
    session = null;
    resetComment();
    byId('result').hidden = true;
    planLine.textContent = '';
    nextButton.hidden = true;
  }

  // Shows a text from its beginning. hidden: the words to recall.
  function begin(nextText, hidden) {
    clear();
    text = nextText;
    state = createEngine(text, code, hidden);
    spans = [...text].map(() => document.createElement('span'));
    view.replaceChildren(...spans);
    field.disabled = false;
    area.classList.remove('done');
    area.hidden = false;
    byId('keyboard').hidden = false;
    byId('restart').hidden = false;
    showNextKey();
    spans.forEach((_, i) => paint(i));
    view.scrollTop = 0;
    updateMetrics();
  }

  // A stage typed freely: no text to follow and no keyboard.
  function beginFree() {
    clear();
    state = null;
    view.replaceChildren();
    area.hidden = true;
    byId('keyboard').hidden = true;
    free.start(pointLines(item.points), item.body.trim(), stage.value === 'points');
  }

  // The whole text again, with other gaps.
  function restart() {
    practised = item;
    if (isFree(stage.value)) beginFree();
    else begin(whole, hide(whole, stage.value));
  }

  // The words of the result, which are about points after a stage typed freely.
  function nameRecall(isPoints) {
    byId('result-recall-label').textContent = isPoints ? 'Points covered' : 'Words recalled';
    byId('result-missed-heading').textContent = isPoints ? 'Points you missed' : 'Words that had to be shown';
  }

  function showSaveStatus(message, failed = false) {
    const status = byId('result-status');
    status.classList.toggle('error', failed);
    status.textContent = message;
    retry.hidden = !failed;
  }

  // After a review, when the text returns; after a text of Today, the next one.
  async function showPlan(current, review) {
    if (!review && !practised.fromToday) return;
    let report;
    try {
      report = await api.getToday();
    } catch {
      return; // the session is saved, and Today will tell the rest
    }
    if (session !== current) return;
    planLine.textContent = review ? reviewText(review, current.textId, report, current.stage) : '';
    [nextReview] = report.due;
    nextButton.hidden = !(practised.fromToday && nextReview);
    if (!nextButton.hidden) nextButton.textContent = `Next review: ${nextReview.title}`;
  }

  async function save() {
    const current = session;
    showSaveStatus('Saving the session...');
    try {
      const saved = await api.saveSession(current);
      onSessionSaved();
      if (session === current) {
        showSaveStatus('Session saved.');
        showPlan(current, saved.review);
        if (isFree(current.stage) && passes(current.recalled, current.asked)) speak.offer(saved);
      }
    } catch (error) {
      if (session === current) showSaveStatus(`Error: the session was not saved. ${error.message}`, true);
    }
  }

  function finishFree({ asked, recalled, missed, seconds }) {
    session = freeResult(practised, { asked, recalled, seconds }, new Date(), layout, stage.value);
    nameRecall(true);
    byId('result-recall').textContent = `${recalled} of ${asked}`;
    showLines(byId('result-missed'), missed);
    repeat.hidden = true;
    byId('result-time').textContent = formatTime(session.seconds);
    byId('result').hidden = false;
    byId('result-heading').focus();
    save();
  }

  function finish() {
    stopTimer();
    nameRecall(false);
    session = sessionResult({ ...practised, targets: targetsOf(practised) }, state, new Date(), layout, stage.value);
    const { asked, recalled, missed } = recallOf(state);
    byId('result-recall').textContent = `${recalled} of ${asked}`;
    showLines(byId('result-missed'), [...new Set(missed.map(({ word }) => word))]);
    repeat.hidden = missed.length === 0;
    repeat.textContent = `Repeat the ${code ? 'lines' : 'sentences'} with these words`;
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
  stage.addEventListener('change', restart);
  repeat.addEventListener('click', () => {
    const part = partWith(text, recallOf(state).missed, code);
    practised = { ...item, id: '', title: `${item.title} (part)` };
    begin(part.text, part.hidden);
    field.focus();
  });
  nextButton.addEventListener('click', async () => {
    const problem = await startReview(nextReview);
    if (problem) showSaveStatus(`Error: ${problem}`);
  });
  retry.addEventListener('click', () => {
    byId('result-heading').focus(); // the button disappears while saving
    save();
  });

  return {
    // Prepares a text. Returns an error message, or '' on success.
    load(next) {
      const isCode = next.kind === 'code';
      const normalized = isCode ? normalizeCode(next.body) : normalizeText(next.body);
      if (!normalized) return 'There is nothing to type in this text once unsupported characters are removed.';
      item = next;
      whole = normalized;
      code = isCode;
      view.classList.toggle('code', code);
      // A text has to be known before it is recalled, unless the plan says it is time.
      const hasPoints = !isCode && pointLines(item.points).length > 0;
      for (const option of stage.options) {
        option.disabled = isFree(option.value) ? !hasPoints
          : option.value !== 'full' && hide(whole, option.value).length === 0;
      }
      stage.value = isFree(item.stage) && !hasPoints ? 'full' : item.stage ?? 'full';
      stage.disabled = item.kind === 'check';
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
      if (isFree(stage.value)) free.focus();
      else field.focus({ preventScroll: true });
    },
  };
}
