// DOM code of the Practice screen. The text is only inserted with textContent.
import { watchCapsLock } from './caps-lock.js';
import { targetsOf } from './drill.js';
import {
  charClass, createEngine, floor1, freeResult, round1, formatTime, isDone, isSecret, keyLabel, metrics, recallOf,
  sessionResult, typeChar,
} from './engine.js';
import { initFree } from './free-panel.js';
import { isFree, passes, pointLines } from './free.js';
import { goalFor, goalResult, goalText } from './goal.js';
import { hide, partWith } from './hide.js';
import { captureTyping } from './input.js';
import { initKeyboard } from './keyboard.js';
import { initLayoutPicker } from './layout-picker.js';
import { initListen } from './listen-panel.js';
import { keysFor } from './layouts.js';
import { feedbackInput, unavailableReason } from './llm.js';
import { KEYBOARD_PREFERENCE, keyboardHelp, preferenceCookie, readPreference } from './prefs.js';
import { lastStage, questionOf } from './review.js';
import { offersSteps } from './say.js';
import { initSpeak } from './speak-panel.js';
import { showRunning, showStatus } from './status.js';
import { normalizeCode, normalizeText } from './text.js';
import { reviewText } from './today.js';
import { warmable } from './warmup.js';
import { initWarmup } from './warmup-panel.js';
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
  let help = keyboardHelp(document.cookie); // how much the keyboard helps now
  let runHelp = help; // and the help this run was typed with
  const keyboard = initKeyboard();
  const predictForm = byId('predict');
  const predictInput = byId('predict-count');
  const goalLine = byId('goal');
  let goal = null; // of this run: {goalWpm} or {goalAccuracy}
  let predicted = null; // what the user expects to recall in this run
  let run = 0; // counts runs, so that a late goal is not given to another
  const free = initFree(finishFree);
  // While the text is still to be typed, the first key then stops the reading.
  const listen = initListen(() => {
    if (state && !isDone(state)) focus();
  });
  const speak = initSpeak(api, listen);
  // The warm-up takes the keys of the text until it is done: the keyboard follows it.
  const warmup = initWarmup(api, () => {
    showNextKey();
    focusTyping();
  });

  // Shows on the keyboard and hands how to type the character at the cursor.
  function showNextKey() {
    // A key that lights up would give a hidden character away.
    const on = warmup.target() ?? { state, text };
    const next = on.state && !isDone(on.state) && !isSecret(on.state, on.state.pos) ? keysFor(layout, on.text[on.state.pos]) : null;
    keyboard.setTarget(next);
    const hint = next?.dead && !noDeadKeys ? `${on.text[on.state.pos]} is a dead key: press the key, then Space.` : '';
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

  // The keyboard help (SPEC 4.5). Without a keyboard there are no hands to turn off.
  const helpSelect = byId('keyboard-help');
  function applyHelp() {
    keyboard.setHelp(help);
    helpSelect.value = help;
    handsToggle.disabled = help === 'off';
  }
  applyHelp();
  helpSelect.addEventListener('change', () => {
    help = helpSelect.value;
    document.cookie = preferenceCookie(KEYBOARD_PREFERENCE, help);
    applyHelp();
    if (!state || isDone(state)) return; // the next run takes it
    // A session has one help: a text that was started begins again.
    if (state.correct + state.errors > 0) {
      restart();
      focus();
    } else {
      runHelp = help;
      if (stage.value === 'full') loadGoal(run);
    }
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

  // The question before a recall ends: answered with value, or skipped.
  function endPrediction(value = null) {
    predicted = value;
    predictForm.hidden = true;
    byId('practice-session').classList.remove('predicting');
  }

  // asked: how many hidden words, or key points, are ahead.
  function askPrediction(asked, one, many, verb) {
    byId('predict-label').textContent = asked === 1
      ? `Will you ${verb} the ${one}? Type 1 or 0.` : `How many of the ${asked} ${many} will you ${verb}?`;
    predictInput.max = asked;
    predictInput.value = '';
    predictForm.hidden = false;
    byId('practice-session').classList.add('predicting');
  }

  // The goal of a full text, from the sessions saved before it.
  async function loadGoal(current) {
    let next;
    try {
      next = goalFor((await api.getData()).sessions ?? [], practised, runHelp);
    } catch {
      return; // the text is typed without a goal
    }
    if (current !== run) return;
    goal = next;
    goalLine.textContent = goal ? goalText(goal) : '';
  }

  const focusTyping = () => {
    if (isFree(stage.value)) free.focus();
    else field.focus({ preventScroll: true });
  };

  // Where the next key goes: the question, if there is one, or else the text.
  function focus() {
    if (predictForm.hidden) focusTyping();
    else predictInput.focus({ preventScroll: true });
  }

  function onChar(char) {
    if (!state || isDone(state)) return;
    if (char === '\n' && !code) return; // Enter is only part of code
    if (!predictForm.hidden) endPrediction(); // typing skips the question
    listen.stop();
    if (warmup.typing()) {
      warmup.type(char);
      keyboard.reveal(Boolean(warmup.target()?.state.wrong));
      showNextKey();
      return;
    }
    warmup.leave(); // the text has begun
    const previous = state.pos;
    state = typeChar(state, char, performance.now());
    keyboard.reveal(state.wrong); // after a mistake, until the next right key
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
    run += 1;
    goal = null;
    goalLine.textContent = '';
    byId('result-goal').textContent = '';
    endPrediction();
    stopTimer();
    typing.reset();
    free.close();
    speak.close();
    warmup.hide();
    listen.stop();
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
    runHelp = help;
    keyboard.reveal(false);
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
    listen.set(text, { code, stage: stage.value, check: practised.kind === 'check' });
    const { asked } = recallOf(state);
    const current = run;
    if (warmable({ stage: stage.value, code, kind: practised.kind, whole: practised === item })) {
      warmup.offer(item, text, () => current === run);
    }
    if (stage.value === 'full') loadGoal(run);
    else if (asked > 0) askPrediction(asked, 'hidden word', 'hidden words', 'remember');
  }

  // A stage typed freely: no text to follow and no keyboard.
  function beginFree() {
    clear();
    state = null;
    view.replaceChildren();
    area.hidden = true;
    byId('keyboard').hidden = true;
    const points = pointLines(item.points);
    free.start(points, item.body.trim(), stage.value === 'points');
    listen.set(whole, { stage: stage.value });
    askPrediction(points.length, 'key point', 'key points', 'cover');
  }

  // A text that is not in the plan opens at the stage of its last session (SPEC 4.5), unless
  // it is already being typed or that stage is not possible for it.
  async function reopenAtLastStage(current) {
    let sessions;
    try {
      sessions = (await api.getData()).sessions ?? [];
    } catch {
      return; // it stays in Full text
    }
    const wanted = lastStage(sessions, current);
    const option = [...stage.options].find(({ value }) => value === wanted);
    const untouched = item === current && stage.value === 'full' && state && state.correct + state.errors === 0;
    if (!untouched || !option || option.disabled || wanted === 'full') return;
    stage.value = wanted;
    restart();
    focus();
  }

  // The whole text again, with other gaps.
  function restart() {
    practised = item;
    if (isFree(stage.value)) beginFree();
    else begin(whole, hide(whole, stage.value));
  }

  // What was expected, next to what was recalled.
  function showPrediction(asked) {
    byId('result-predicted-box').hidden = predicted === null;
    byId('result-predicted').textContent = `${predicted} of ${asked}`;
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
        if (offersSteps({ stage: current.stage, code, whole: practised === item })) {
          speak.offer(saved, { text: whole, passed: passes(current.recalled, current.asked) });
        }
      }
    } catch (error) {
      if (session === current) showSaveStatus(`Error: the session was not saved. ${error.message}`, true);
    }
  }

  function finishFree({ asked, recalled, missed, seconds }) {
    session = {
      ...freeResult(practised, { asked, recalled, seconds }, new Date(), layout, stage.value),
      ...(predicted !== null && { predicted }),
    };
    showPrediction(asked);
    listen.finished();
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
    listen.finished();
    nameRecall(false);
    const { asked, recalled, missed } = recallOf(state);
    session = {
      ...sessionResult({ ...practised, targets: targetsOf(practised) }, state, new Date(), layout, stage.value),
      ...goal,
      ...(predicted !== null && { predicted }),
      ...(runHelp !== 'always' && { keyboard: runHelp }),
      ...(stage.value === 'full' && warmup.words() && { warmup: warmup.words() }),
    };
    showPrediction(asked);
    byId('result-goal').textContent = goal ? goalResult(goal, session) : '';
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
    focus();
  });
  predictForm.addEventListener('submit', (event) => {
    event.preventDefault();
    endPrediction(predictInput.value === '' ? null : Number(predictInput.value));
    focusTyping();
  });
  const skip = () => {
    endPrediction();
    focusTyping();
  };
  byId('predict-skip').addEventListener('click', skip);
  predictInput.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') skip();
  });
  byId('free-input').addEventListener('input', () => {
    if (!predictForm.hidden) endPrediction();
    listen.stop();
  });
  stage.addEventListener('change', restart);
  repeat.addEventListener('click', () => {
    const part = partWith(text, recallOf(state).missed, code);
    practised = { ...item, id: '', title: `${item.title} (part)` };
    begin(part.text, part.hidden);
    focus();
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
      warmup.open();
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
      if (!item.stage && item.id && !item.plan?.on && item.kind !== 'check') reopenAtLastStage(item);
      picker.detect(); // the system layout may have changed since the last text
      return '';
    },
    focus,
  };
}
