// Typing engine and metrics (SPEC 3.2, 3.3 and 3.5). Pure: the caller supplies the time in milliseconds.

export const PAUSE_LIMIT_MS = 5000;
const STROKE_LIMIT_MS = 2000; // a slower stroke is a pause, and says nothing about the key

const SLIP_LIMIT = 2; // wrong keys before a hidden word is shown

// code: the text is source code, with line breaks and indentation. hidden: the words to
// recall, from hide.js; without any, the whole text is visible.
export function createEngine(text, code = false, hidden = []) {
  return {
    text,
    code,
    hidden,
    hiddenAt: new Map(hidden.flatMap((word) => word.positions.map((i) => [i, word]))),
    slips: new Map(), // wrong keys by hidden word
    pos: code ? Math.max(text.search(/\S/), 0) : 0, // the first indentation is passed too
    correct: 0,
    errors: 0,
    wrong: false, // a wrong key was pressed at the current position
    missed: new Set(), // positions that had an error
    keys: new Map(), // errors by expected character
    words: new Map(), // errors by word
    strokes: new Map(), // by expected character: how often it came up, and the time of its timed strokes
    activeMs: 0,
    lastKeyAt: null,
  };
}

export const isDone = (state) => state.pos >= state.text.length;

const isShown = (state, word) => (state.slips.get(word) ?? 0) >= SLIP_LIMIT;

// Whether the character at i must not be given away.
export function isSecret(state, i) {
  const word = state.hiddenAt.get(i);
  return Boolean(word) && i >= state.pos && !isShown(state, word);
}

// How many hidden words were typed so far without being shown, and the shown ones.
export const recallOf = (state) => ({
  asked: state.hidden.length,
  recalled: state.hidden.filter((word) => word.end <= state.pos && !isShown(state, word)).length,
  missed: state.hidden.filter((word) => isShown(state, word)),
});

// Time since the first key, where each pause counts at most PAUSE_LIMIT_MS.
export function activeTime(state, now) {
  if (state.lastKeyAt === null || isDone(state)) return state.activeMs;
  return state.activeMs + Math.min(Math.max(now - state.lastKeyAt, 0), PAUSE_LIMIT_MS);
}

// The word being typed at pos, without surrounding punctuation and in lower case.
// A space belongs to the word before it.
export function wordAt(text, pos) {
  const at = text[pos] === ' ' ? pos - 1 : pos;
  const start = text.lastIndexOf(' ', at) + 1;
  const end = text.indexOf(' ', at);
  const word = text.slice(start, end < 0 ? text.length : end);
  return (word.replace(/^["'([{]+|["')\]}.,;:!?]+$/g, '') || word).toLowerCase();
}

// In code only names and keywords count as words, as they are written; '' for a symbol.
export function nameAt(text, pos) {
  const [before] = text.slice(0, pos).match(/\w*$/);
  const [after] = text.slice(pos).match(/^\w*/);
  return after && before + after;
}

// Enter also passes the blank lines and the indentation after it, as in an editor.
function following(text, pos) {
  let next = pos + 1;
  if (text[pos] === '\n') while (/\s/.test(text[next] ?? '')) next += 1;
  return next;
}

// Whether the character at pos is the first of a word, or follows a blank.
function startsWord(text, pos) {
  const before = text[pos - 1] ?? ' ';
  return /\s/.test(before) || (/[\p{L}\p{N}_]/u.test(text[pos]) && /[^\p{L}\p{N}_']/u.test(before));
}

// Counts the character at the cursor, just typed, and its time if that is only about the key.
function addStroke({ text, pos, wrong, missed, lastKeyAt, strokes }, now) {
  const { typed, ms, timed } = strokes.get(text[pos]) ?? { typed: 0, ms: 0, timed: 0 };
  const took = now - lastKeyAt;
  const fair = !wrong && !missed.has(pos - 1) && !startsWord(text, pos) && took <= STROKE_LIMIT_MS;
  return new Map(strokes).set(text[pos], { typed: typed + 1, ms: ms + (fair ? took : 0), timed: timed + (fair ? 1 : 0) });
}

const increment = (counts, key) => new Map(counts).set(key, (counts.get(key) ?? 0) + 1);

// Returns the state after one typed character. The cursor advances only on the correct one.
export function typeChar(state, char, now) {
  if (isDone(state)) return state;
  const next = { ...state, activeMs: activeTime(state, now), lastKeyAt: now };
  const expected = state.text[state.pos];
  if (char === expected) {
    return {
      ...next, pos: following(state.text, state.pos), correct: state.correct + 1, wrong: false, strokes: addStroke(state, now),
    };
  }
  const secret = state.hiddenAt.get(state.pos);
  if (secret) next.slips = increment(state.slips, secret);
  if (state.wrong) return next; // one mistake, however many keys it takes to notice
  const word = (state.code ? nameAt : wordAt)(state.text, state.pos);
  return {
    ...next,
    errors: state.errors + 1,
    wrong: true,
    missed: new Set(state.missed).add(state.pos),
    keys: increment(state.keys, expected),
    words: word ? increment(state.words, word) : state.words,
  };
}

export function metrics(state, now) {
  const seconds = activeTime(state, now) / 1000;
  const typed = state.correct + state.errors;
  return {
    seconds,
    wpm: seconds > 0 ? (state.correct / 5) / (seconds / 60) : 0,
    accuracy: typed > 0 ? (state.correct / typed) * 100 : 100,
    progress: state.text.length > 0 ? (state.pos / state.text.length) * 100 : 0,
  };
}

export const round1 = (n) => Math.round(n * 10) / 10;
// Accuracy is rounded down, so that 100 always means no errors.
export const floor1 = (n) => Math.floor(n * 10 + 1e-9) / 10;

// RFC 3339 in local time, so that a session counts on the day the user saw.
export function localDate(date) {
  const offset = -date.getTimezoneOffset(); // minutes east of UTC
  const local = new Date(date.getTime() + offset * 60000).toISOString().slice(0, 19);
  const two = (n) => String(n).padStart(2, '0');
  const size = Math.abs(offset);
  return `${local}${offset < 0 ? '-' : '+'}${two(Math.floor(size / 60))}:${two(size % 60)}`;
}

// The body of POST /api/sessions for a finished text. item is what was practised: a
// library text, a pasted one without an id, a built-in passage or a weekly check. In a
// recall stage the session holds what was forgotten, and nothing about the keys.
export function sessionResult({ id = '', title, kind = '', level = '', targets }, state, date, layout, stage = 'full') {
  const { wpm, accuracy, seconds } = metrics(state, state.lastKeyAt);
  const { asked, recalled, missed } = recallOf(state);
  const result = {
    date: localDate(date),
    title,
    textId: id,
    kind,
    level,
    stage,
    layout,
    wpm: round1(wpm),
    accuracy: floor1(accuracy),
    seconds: round1(seconds),
    keys: Object.fromEntries(state.keys),
    words: Object.fromEntries(state.words),
    keyStats: Object.fromEntries([...state.strokes].map(([key, { typed, ms, timed }]) => (
      [key, { typed, missed: state.keys.get(key) ?? 0, ms: Math.round(ms), timed }]))),
    ...(targets && { targets }), // the keys a drill trains
  };
  if (stage === 'full') return result;
  const words = missed.reduce((counts, { word }) => increment(counts, word), new Map());
  return { ...result, asked, recalled, words: Object.fromEntries(words), keys: {}, keyStats: {} };
}

// The body of POST /api/sessions after a stage typed freely. It holds numbers only:
// what was typed stays in the page.
export function freeResult({ id = '', title, kind = '', level = '' }, { asked, recalled, seconds }, date, layout, stage) {
  return {
    date: localDate(date), title, textId: id, kind, level, stage, layout,
    wpm: 0, accuracy: 0, seconds: round1(seconds), asked, recalled, keys: {}, words: {}, keyStats: {},
  };
}

// How the character at index i is shown.
export function charClass(state, i) {
  if (i < state.pos) return state.missed.has(i) ? 'corrected' : 'correct';
  if (i > state.pos) return '';
  return state.wrong ? 'cursor wrong' : 'cursor';
}

// The entries with most errors first, as [name, count].
export function weakest(counts, limit = 10) {
  return Object.entries(counts).sort((a, b) => b[1] - a[1]).slice(0, limit);
}

export const keyLabel = (key) => ({ ' ': 'Space', '\n': 'Enter' }[key] ?? key);

export function formatTime(seconds) {
  const total = Math.round(seconds);
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`;
}
