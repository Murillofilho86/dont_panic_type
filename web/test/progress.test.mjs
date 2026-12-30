import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  axis, byDate, chartModel, checkRow, checksOf, counted, errorsText, formatDate, formatDuration, helpOf, keyboardNote, latestScope, nearestIndex,
  nextCheck, niceStep, sessionRow, slowKeyText, stepIndex, summaryOf, textLines, trendText, warmupLine, weakKeyText,
} from '../js/progress.js';

const session = (over = {}) => ({
  date: '2026-03-04T12:00:00Z', title: 'T', layout: 'abnt2', wpm: 40, accuracy: 96, seconds: 75,
  keys: {}, words: {}, ...over,
});

test('sessions are sorted by date without changing the list', () => {
  const list = [session({ date: '2026-03-04T12:00:00+02:00', title: 'b' }), session({ date: '2026-03-04T09:00:00Z', title: 'a' })];
  assert.deepEqual(byDate(list).map((s) => s.title), ['a', 'b']);
  assert.equal(list[0].title, 'b');
});

test('weak and slow keys say what they were compared with', () => {
  assert.equal(weakKeyText({ name: 'p', typed: 134, missed: 12, score: 0.08 }), 'p: missed 9% (12 of 134)');
  assert.equal(weakKeyText({ name: ' ', typed: 900, missed: 2 }), 'Space: missed <1% (2 of 900)');
  assert.equal(slowKeyText({ name: 'q', ms: 540 }, 310), 'q: 540 ms, your average is 310 ms');
  assert.equal(errorsText('the', 1), 'the: 1 error');
  assert.equal(errorsText('the', 2), 'the: 2 errors');
});

test('axes use clean steps', () => {
  assert.equal(niceStep(2.5), 5);
  assert.equal(niceStep(12), 20);
  assert.equal(niceStep(0.3), 0.5);
  assert.deepEqual(axis(0, 47).ticks, [0, 20, 40, 60]);
  assert.deepEqual(axis(90, 100).ticks, [90, 95, 100]);
  assert.deepEqual(axis(63, 100), { min: 60, max: 100, ticks: [60, 70, 80, 90, 100] });
});

test('the chart places sessions left to right and higher values higher', () => {
  const model = chartModel([
    session({ date: '2026-03-01T12:00:00Z', wpm: 30, accuracy: 91.2 }),
    session({ date: '2026-03-02T12:00:00Z', wpm: 45.25, accuracy: 100 }),
    session({ date: '2026-03-03T12:00:00Z', wpm: 40, accuracy: 96 }),
  ], 800);
  const [wpm, accuracy] = model.panels;
  assert.ok(model.xs[0] < model.xs[1] && model.xs[1] < model.xs[2]);
  assert.ok(model.xs[0] > model.left && model.xs[2] < model.right);
  assert.ok(wpm.points[1].y < wpm.points[0].y);
  assert.ok(accuracy.top > wpm.bottom, 'the plots do not overlap');
  for (const panel of model.panels) {
    for (const p of panel.points) assert.ok(p.y >= panel.top && p.y <= panel.bottom, panel.key);
  }
  assert.equal(wpm.last, '40');
  assert.equal(accuracy.last, '96%');
  assert.equal(accuracy.ticks.at(-1).label, '100%');
  assert.match(wpm.path, /^M[\d.]+ [\d.]+L/);
  assert.deepEqual(model.xLabels.map((l) => l.label), ['Mar 1', 'Mar 3']);
});

test('one session is drawn in the middle, and zero values stay inside the plot', () => {
  const model = chartModel([session({ wpm: 0, accuracy: 0 })], 600);
  assert.equal(model.xLabels.length, 1);
  assert.ok(model.xs[0] > 250 && model.xs[0] < 350);
  for (const panel of model.panels) assert.equal(panel.points[0].y, panel.bottom);
});

test('the pointer and the keys pick a session', () => {
  assert.equal(nearestIndex([10, 20, 30], 24), 1);
  assert.equal(nearestIndex([10, 20, 30], 500), 2);
  assert.equal(stepIndex('ArrowLeft', 0, 3), 0);
  assert.equal(stepIndex('ArrowRight', 0, 3), 1);
  assert.equal(stepIndex('End', 0, 3), 2);
  assert.equal(stepIndex('Home', 2, 3), 0);
  assert.equal(stepIndex('a', 2, 3), null);
});

test('the total time is short to read', () => {
  assert.equal(formatDuration(0), '0 s');
  assert.equal(formatDuration(59.9), '59 s');
  assert.equal(formatDuration(60), '1 min');
  assert.equal(formatDuration(59 * 60 + 40), '1 h 0 min');
  assert.equal(formatDuration(12000), '3 h 20 min');
});

test('the trend says which way it goes, and nothing without two weeks', () => {
  assert.equal(trendText(null), '');
  assert.match(trendText({ wpm: 3.2, accuracy: -0.5 }), /: \+3\.2 WPM, -0\.5 accuracy points\.$/);
  assert.match(trendText({ wpm: 0, accuracy: 0 }), /: 0 WPM, 0 accuracy points\.$/);
});

test('a table row is readable, also with unknown values', () => {
  assert.deepEqual(sessionRow(session()).slice(1), ['T', 'Full text', 'ABNT2', '40', '96%', '1:15']);
  assert.equal(sessionRow(session({ layout: '', stage: 'full' }))[3], '-');
  assert.equal(sessionRow(session({ stage: 'later' }))[2], 'later');
  assert.deepEqual(sessionRow(session({ stage: 'letters', asked: 22, recalled: 18 })).slice(1),
    ['T', 'First letters: 18 of 22 words', 'ABNT2', '-', '-', '1:15']);
  assert.equal(sessionRow(session({ stage: 'gaps', asked: 3 }))[2], 'Gaps: 0 of 3 words'); // the server leaves zeros out
  assert.match(formatDate('2026-03-04T12:00:00Z'), /Mar 4, 2026/);
  assert.equal(formatDate('nonsense'), '-');
});

test('prose, code and drills are not compared', () => {
  const list = [
    session({ title: 'old' }),
    session({ title: 'topic', kind: 'topic', level: 'beginner', stage: 'full' }),
    session({ title: 'advanced', kind: 'builtin', level: 'advanced' }),
    session({ title: 'code', kind: 'code', level: 'beginner' }),
    session({ title: 'pasted code', kind: 'code', level: '' }),
    session({ title: 'drill', kind: 'drill', level: 'beginner' }),
    session({ title: 'recalled', kind: 'answer', level: 'beginner', stage: 'question' }),
  ];
  const titles = (scope) => counted(list, scope).map((s) => s.title);
  assert.deepEqual(titles(''), ['old', 'topic', 'advanced']);
  assert.deepEqual(titles('beginner'), ['topic']);
  assert.deepEqual(titles('intermediate'), []);
  assert.deepEqual(titles('code'), ['code', 'pasted code']);
});

test('Progress opens on the level of the latest counted session', () => {
  const scopes = (...list) => latestScope(list.map((s) => session(s)));
  assert.equal(scopes(), '');
  assert.equal(scopes({}), '');
  assert.equal(scopes({ level: 'beginner' }, { kind: 'own', level: '' }), '');
  assert.equal(scopes({ level: 'beginner' }, { kind: 'drill', level: 'advanced' }), 'beginner');
  assert.equal(scopes({ level: 'beginner' }, { kind: 'code', level: 'advanced' }), 'code');
  assert.equal(scopes({ level: 'toString' }), '');
});

test('a check comes back on the same weekday, level by level', () => {
  const at = (month, day, hour) => new Date(2026, month - 1, day, hour);
  const list = [
    session({ kind: 'check', level: 'beginner', date: at(12, 1, 9).toISOString() }),
    session({ kind: 'check', level: 'beginner', date: at(12, 24, 22).toISOString(), wpm: 41 }),
    session({ kind: 'topic', level: 'advanced', date: at(12, 26, 9).toISOString() }),
  ];
  assert.deepEqual(nextCheck(list, 'beginner', at(12, 24, 23)), at(12, 31, 0));
  assert.deepEqual(nextCheck(list, 'beginner', at(12, 30, 23)), at(12, 31, 0));
  assert.equal(nextCheck(list, 'beginner', at(12, 31, 0)), null);
  assert.equal(nextCheck(list, 'advanced', at(12, 26, 10)), null, 'only checks count');
  assert.equal(nextCheck([], 'beginner', at(12, 26, 10)), null);
  assert.deepEqual(checksOf(list).map((s) => s.wpm), [41, 40]);
  assert.deepEqual(checkRow(list[1]).slice(1), ['Beginner', '41', '96%']);
});

test('each stage of a text is compared from its first session to its latest', () => {
  const full = (wpm, accuracy) => ({ stage: 'full', wpm, accuracy, seconds: 60 });
  assert.deepEqual(textLines([]), []);
  assert.deepEqual(textLines([full(40.25, 92)]), ['Full text (1 session): 40.3 WPM at 92%.']);
  const sessions = [
    { wpm: 40, accuracy: 92, seconds: 60 }, // an older version saved no stage
    { stage: 'question', asked: 3, seconds: 80, spoken: 130 },
    { stage: 'letters', asked: 20, recalled: 12, seconds: 90, wpm: 0, accuracy: 0 },
    { stage: 'question', asked: 3, recalled: 3, seconds: 70, spoken: 65, natural: 4 },
    full(55, 98),
  ];
  assert.deepEqual(textLines(sessions), [
    'Full text (2 sessions): from 40 WPM at 92% to 55 WPM at 98%.',
    'First letters (1 session): 12 of 20 words.',
    'Question only (2 sessions): from 0 of 3 points to 3 of 3 points.',
    'Said aloud (2 times): from 2:10 to 1:05, natural 4/5.',
  ]);
});

test('the numbers of one text come from its full sessions', () => {
  const sessions = [
    { kind: 'drill', stage: 'full', wpm: 30, accuracy: 90, seconds: 60 }, // a text that is a drill
    { stage: 'full', wpm: 41, accuracy: 95, seconds: 50 },
    { stage: 'gaps', wpm: 99, accuracy: 100, seconds: 40 },
  ];
  assert.deepEqual(summaryOf(sessions), {
    sessions: 3, seconds: 150, counted: 2, avgWpm: 35.5, bestWpm: 41, avgAccuracy: 92.5, trend: null,
  });
  assert.equal(summaryOf([sessions[2]]).counted, 0);
});

test('counted sessions can be told apart by the keyboard help they were typed with', () => {
  const list = [
    session({ title: 'a', kind: 'topic', level: 'beginner' }),
    session({ title: 'b', kind: 'topic', level: 'beginner', keyboard: 'mistake' }),
    session({ title: 'c', kind: 'topic', level: 'beginner', keyboard: 'off' }),
    session({ title: 'd', kind: 'code', keyboard: 'off' }),
  ];
  const titles = (scope, help) => counted(list, scope, help).map((s) => s.title);
  assert.deepEqual(titles('beginner'), ['a', 'b', 'c'], 'without a help, every one');
  assert.deepEqual(titles('beginner', 'always'), ['a'], 'a session without it was typed with the keyboard always shown');
  assert.deepEqual(titles('beginner', 'mistake'), ['b']);
  assert.deepEqual(titles('code', 'off'), ['d']);
  assert.equal(helpOf(list[0]), 'always');
  assert.equal(helpOf(list[1]), 'mistake');
});

test('Progress says when sessions of another help are left out', () => {
  const helps = { always: 'Always', mistake: 'After a mistake', off: 'Off' };
  const typed = (keyboard, kind = 'topic') => session({ kind, level: 'beginner', ...(keyboard && { keyboard }) });
  const list = [typed(), typed(), typed('mistake'), typed('off', 'check'), typed('', 'check')];
  assert.equal(keyboardNote([typed(), typed()], 'beginner', 'always', helps), '');
  assert.equal(keyboardNote(list, 'beginner', 'always', helps),
    'Keyboard: Always. 2 counted sessions typed with other keyboard help are left out, so the averages, the chart and the trend start again; 1 weekly check typed with other keyboard help is not listed.');
  assert.equal(keyboardNote([typed(), typed('off')], 'beginner', 'always', helps),
    'Keyboard: Always. 1 counted session typed with other keyboard help is left out, so the averages, the chart and the trend start again.');
  assert.equal(keyboardNote(list, 'beginner', 'mistake', helps),
    'Keyboard: After a mistake. 4 counted sessions typed with other keyboard help are left out, so the averages, the chart and the trend start again; 2 weekly checks typed with other keyboard help are not listed.');
  assert.equal(keyboardNote(list, 'intermediate', 'always', helps), 'Keyboard: Always. 1 weekly check typed with other keyboard help is not listed.');
});

test('a warm-up is compared once three sessions have it and three do not', () => {
  const run = (words, warmup) => ({ stage: 'full', wpm: 40, accuracy: 95, seconds: 60, words, ...(warmup && { warmup }) });
  const cold = (words) => run(words);
  const warm = (words) => run(words, 'plan serve');
  assert.equal(warmupLine([cold({}), cold({})]), '', 'no warm-up was used');
  assert.equal(warmupLine([]), '');
  assert.equal(warmupLine([warm({}), cold({})]), 'Warm-up: 2 more sessions with a warm-up and 2 more sessions without one to compare.');
  assert.equal(warmupLine([warm({}), warm({}), warm({}), cold({}), cold({}), cold({})].slice(0, 5)),
    'Warm-up: 1 more session without one to compare.');
  const sessions = [
    warm({ plan: 1 }), warm({}), warm({ serve: 1, other: 7 }),
    cold({ plan: 3, serve: 1 }), cold({ plan: 2 }), cold({ serve: 1, other: 9 }),
  ];
  assert.equal(warmupLine(sessions), 'Warm-up (plan, serve): missed 0.7 times a session with a warm-up, 2.3 without.');
  assert.equal(textLines([...sessions, { stage: 'gaps', asked: 4, recalled: 2, seconds: 5 }]).at(-1).startsWith('Warm-up (plan, serve)'), true);
});
