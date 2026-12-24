import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  activeTime, charClass, createEngine, floor1, formatTime, isDone, keyLabel, isSecret, localDate, metrics, recallOf, sessionResult, typeChar,
  nameAt, weakest, wordAt,
} from '../js/engine.js';
import { hide } from '../js/hide.js';

// Types each character of input, one every step milliseconds.
function run(text, input, step = 1000, state = createEngine(text), start = 0) {
  [...input].forEach((char, i) => { state = typeChar(state, char, start + i * step); });
  return state;
}

test('the cursor advances only on the correct character', () => {
  const state = run('ab', 'x');
  assert.equal(state.pos, 0);
  assert.equal(state.errors, 1);
  assert.equal(state.wrong, true);
  const next = typeChar(state, 'a', 100);
  assert.equal(next.pos, 1);
  assert.equal(next.wrong, false);
  assert.equal(next.errors, 1);
  assert.equal(state.pos, 0, 'the old state is not changed');
});

test('a mistake counts once per position, and keys after the end are ignored', () => {
  const state = run('a', 'xya');
  assert.equal(state.errors, 1);
  assert.equal(metrics(state, 0).accuracy, 50);
  assert.ok(isDone(state));
  assert.equal(typeChar(state, 'z', 9999), state);
});

test('skipping a letter is one error, however many keys it takes to notice', () => {
  const state = run('typing trainer', 'tping tra'); // without the y
  assert.deepEqual([state.pos, state.errors], [1, 1]);
  assert.deepEqual([...state.keys, ...state.words], [['y', 1], ['typing', 1]]);
  assert.equal(state.activeMs, 8000, 'the time still runs');
  assert.equal(run('typing trainer', 'xyping', 1000, state, 9000).errors, 1, 'x is at the same position');
});

test('each key keeps its attempts, and the time of its fair strokes', () => {
  const at = (text, strokes, code) => {
    let state = createEngine(text, code);
    let now = 0;
    for (const [char, gap] of strokes) state = typeChar(state, char, now += gap);
    return sessionResult({ title: 'T' }, state, new Date(0)).keyStats;
  };
  const stat = (typed, missed, ms, timed) => ({ typed, missed, ms, timed });
  // The first letter of a word is not timed. 2000 ms still count, 2001 do not.
  assert.deepEqual(at('ab ba ab', [['a', 0], ['b', 100.4], [' ', 200], ['b', 300], ['a', 2000], [' ', 2001], ['a', 9], ['b', 50]]), {
    a: stat(3, 0, 2000, 1), b: stat(3, 0, 150, 2), ' ': stat(2, 0, 200, 1),
  });
  // Neither a missed stroke nor the one after it is timed.
  assert.deepEqual(at('abcd', [['a', 0], ['x', 100], ['x', 100], ['b', 100], ['c', 100], ['d', 100]]), {
    a: stat(1, 0, 0, 0), b: stat(1, 1, 0, 0), c: stat(1, 0, 0, 0), d: stat(1, 0, 100, 1),
  });
  // Words start after symbols too, but not after an apostrophe; Enter passes the indentation.
  assert.deepEqual(at("f(x)\n  it's", [...'f(x)'].map((c) => [c, 100]).concat([['\n', 100]], [..."it's"].map((c) => [c, 100])), true), {
    f: stat(1, 0, 0, 0), '(': stat(1, 0, 100, 1), x: stat(1, 0, 0, 0), ')': stat(1, 0, 100, 1), '\n': stat(1, 0, 100, 1),
    i: stat(1, 0, 0, 0), t: stat(1, 0, 100, 1), "'": stat(1, 0, 100, 1), s: stat(1, 0, 100, 1),
  });
});

test('weak keys count the expected character and weak words the word being typed', () => {
  const state = run('Go (now), ok', 'xGo y(now),z zok');
  assert.ok(isDone(state));
  assert.deepEqual(Object.fromEntries(state.keys), { G: 1, '(': 1, ' ': 1, o: 1 });
  assert.deepEqual(Object.fromEntries(state.words), { go: 1, now: 2, ok: 1 });
});

test('wordAt strips punctuation and gives a space to the word before it', () => {
  assert.equal(wordAt('say "Hi," now', 5), 'hi');
  assert.equal(wordAt('one two', 3), 'one');
  assert.equal(wordAt('C# rocks', 0), 'c#');
  assert.equal(wordAt('a - b', 2), '-');
});

test('words that are also object properties are counted', () => {
  const state = run('constructor __proto__', 'xconstructor x__proto__');
  const { words } = sessionResult({ title: 'T' }, state, new Date(0));
  assert.equal(JSON.stringify(words), '{"constructor":1,"__proto__":1}');
});

test('in code, Enter is typed and passes the indentation and blank lines', () => {
  const text = 'if a {\n    b()\n\n}';
  let state = run(text, 'if a {', 1000, createEngine(text, true));
  state = typeChar(state, ' ', 6000); // not Enter
  assert.deepEqual([state.pos, state.errors, state.keys.get('\n')], [6, 1, 1]);
  state = typeChar(state, '\n', 7000);
  assert.equal(state.text[state.pos], 'b');
  state = run(text, 'b()\n}', 1000, state, 8000);
  assert.ok(isDone(state));
  assert.equal(state.correct, 'if a {'.length + 1 + 'b()'.length + 1 + 1, 'skipped blanks are not typed characters');
});

test('in code, weak words are names, and symbols count only as keys', () => {
  assert.equal(nameAt('x := twoSum(nums)', 7), 'twoSum');
  assert.equal(nameAt('twoSum(nums)', 6), '');
  const text = 'twoSum(a)';
  const state = run(text, 'xtwoSumy(a)', 1000, createEngine(text, true));
  assert.deepEqual(Object.fromEntries(state.words), { twoSum: 1 });
  assert.deepEqual(Object.fromEntries(state.keys), { t: 1, '(': 1 });
});

test('active time starts at the first key and caps each pause at 5 s', () => {
  let state = createEngine('abcd');
  assert.equal(activeTime(state, 60000), 0);
  state = typeChar(state, 'a', 60000);
  assert.equal(activeTime(state, 60000), 0);
  assert.equal(activeTime(state, 62000), 2000);
  assert.equal(activeTime(state, 90000), 5000);
  state = typeChar(state, 'b', 90000);
  state = typeChar(state, 'x', 91000);
  assert.equal(state.activeMs, 6000);
  state = run('', 'cd', 2000, state, 92000);
  assert.equal(state.activeMs, 9000);
  assert.equal(activeTime(state, 999999), 9000, 'time stops when the text is done');
});

test('WPM, accuracy and progress follow the definitions', () => {
  const text = 'a'.repeat(100);
  // 50 correct in 60 s of typing with one error: 10 WPM.
  let state = run(text, 'a'.repeat(49), 1000);
  state = typeChar(state, 'x', 49000);
  state = typeChar(state, 'a', 50000);
  const m = metrics(state, 50000 + 5000);
  assert.equal(m.seconds, 55);
  assert.equal(m.wpm, (50 / 5) / (55 / 60));
  assert.equal(m.accuracy, (50 / 51) * 100);
  assert.equal(m.progress, 50);
});

test('metrics of an untouched or instant session are finite', () => {
  assert.deepEqual(metrics(createEngine('abc'), 123), { seconds: 0, wpm: 0, accuracy: 100, progress: 0 });
  assert.equal(metrics(run('a', 'a'), 0).wpm, 0);
});

test('accuracy is rounded down', () => {
  assert.equal(floor1(99.96), 99.9);
  assert.equal(floor1(100), 100);
  assert.equal(floor1(96.1), 96.1);
});

test('sessionResult is the body of POST /api/sessions', () => {
  const state = run('hello world', 'hellox world', 1000);
  const item = { id: '7', kind: 'topic', level: 'beginner', title: 'T', body: 'hello world', input: 'greetings' };
  const date = new Date('2026-01-02T03:04:05Z');
  const result = sessionResult(item, state, date, 'abnt2');
  assert.deepEqual(result, {
    date: localDate(date),
    title: 'T',
    textId: '7',
    kind: 'topic',
    level: 'beginner',
    stage: 'full',
    layout: 'abnt2',
    wpm: 12,
    accuracy: 91.6,
    seconds: 11,
    keys: { ' ': 1 },
    words: { hello: 1 },
    keyStats: {
      h: { typed: 1, missed: 0, ms: 0, timed: 0 },
      e: { typed: 1, missed: 0, ms: 1000, timed: 1 },
      l: { typed: 3, missed: 0, ms: 3000, timed: 3 },
      o: { typed: 2, missed: 0, ms: 2000, timed: 2 },
      ' ': { typed: 1, missed: 1, ms: 0, timed: 0 },
      w: { typed: 1, missed: 0, ms: 0, timed: 0 },
      r: { typed: 1, missed: 0, ms: 1000, timed: 1 },
      d: { typed: 1, missed: 0, ms: 1000, timed: 1 },
    },
  });
  const { textId, level } = sessionResult({ kind: 'own', title: 'T' }, state, date);
  assert.deepEqual([textId, level], ['', ''], 'a pasted text is not in the library');
});

test('a session is saved with the local date', () => {
  const zone = process.env.TZ;
  const at = (tz, date) => {
    process.env.TZ = tz;
    return localDate(new Date(date));
  };
  try {
    assert.equal(at('America/Sao_Paulo', '2026-12-25T01:10:00Z'), '2026-12-24T22:10:00-03:00');
    assert.equal(at('Asia/Kolkata', '2026-12-24T22:10:09.900Z'), '2026-12-25T03:40:09+05:30');
    assert.equal(at('America/St_Johns', '2026-12-24T12:00:00Z'), '2026-12-24T08:30:00-03:30');
    assert.equal(at('UTC', '2026-12-24T22:10:00Z'), '2026-12-24T22:10:00+00:00');
  } finally {
    if (zone === undefined) delete process.env.TZ;
    else process.env.TZ = zone;
  }
});

test('charClass marks typed, corrected, current and wrong characters', () => {
  const classes = (state) => [...state.text].map((_, i) => charClass(state, i));
  assert.deepEqual(classes(createEngine('abc')), ['cursor', '', '']);
  assert.deepEqual(classes(run('abc', 'ax')), ['correct', 'cursor wrong', '']);
  assert.deepEqual(classes(run('abc', 'axb')), ['correct', 'corrected', 'cursor']);
});

test('weakest sorts by count and limits', () => {
  assert.deepEqual(weakest({ a: 1, b: 3, c: 2 }, 2), [['b', 3], ['c', 2]]);
  assert.deepEqual(weakest({}), []);
  assert.equal(keyLabel(' '), 'Space');
  assert.equal(keyLabel('p'), 'p');
  assert.equal(keyLabel('\n'), 'Enter');
});

test('formatTime is minutes and seconds', () => {
  assert.equal(formatTime(0), '0:00');
  assert.equal(formatTime(59.6), '1:00');
  assert.equal(formatTime(125), '2:05');
});

test('two wrong keys in a hidden word show it, and it is not recalled', () => {
  const text = 'Red blue tea';
  const secrets = (state) => [...text].map((char, i) => (isSecret(state, i) ? '_' : char)).join('');
  let state = createEngine(text, false, hide(text, 'letters'));
  assert.equal(secrets(state), 'R__ b___ t__');
  state = run(text, 'xxR', 1000, state);
  assert.equal(secrets(state), 'R__ b___ t__', 'wrong keys at a visible letter show nothing');
  state = run(text, 'xed ', 1000, state);
  assert.equal(secrets(state), 'Red b___ t__', 'one slip is forgiven');
  assert.deepEqual([recallOf(state).recalled, recallOf(state).asked], [1, 3]);
  state = run(text, 'bxlx', 1000, state); // two slips at different letters
  assert.equal(secrets(state), 'Red blue t__');
  state = run(text, 'ue tzz', 1000, state); // two slips at one letter
  assert.equal(secrets(state), 'Red blue tea');
  state = run(text, 'ea', 1000, state);
  assert.ok(isDone(state));
  const { asked, recalled, missed } = recallOf(state);
  assert.deepEqual([asked, recalled, missed.map(({ word }) => word)], [3, 1, ['blue', 'tea']]);
  assert.equal(state.errors, 5, 'errors still count once per position');
});

test('a recall session holds the words that were shown, and nothing about the keys', () => {
  const state = run('Go on, go on', 'Gxxo on, gxxo on', 1000, createEngine('Go on, go on', false, hide('Go on, go on', 'letters')));
  const result = sessionResult({ id: '7', title: 'T' }, state, new Date(0), 'us', 'letters');
  const { stage, asked, recalled, words, keys, keyStats } = result;
  assert.deepEqual({ stage, asked, recalled, words, keys, keyStats },
    { stage: 'letters', asked: 4, recalled: 2, words: { Go: 1, go: 1 }, keys: {}, keyStats: {} });
});

test('code starts after the first indentation', () => {
  const state = createEngine('    a\n  b', true);
  assert.equal(state.pos, 4);
  assert.ok(isDone(run('', 'a\nb', 100, state)));
  assert.equal(createEngine(' a').pos, 0);
});
