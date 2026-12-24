import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  axis, byDate, chartModel, formatDate, formatDuration, nearestIndex, niceStep, sessionRow, stepIndex, totals, trendText,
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

test('errors are added up, also for odd names and missing maps', () => {
  const list = [
    session({ keys: { p: 2, ' ': 1 }, words: JSON.parse('{"__proto__": 1}') }),
    session({ keys: { p: 3 }, words: JSON.parse('{"__proto__": 2}') }),
    session({ keys: null, words: undefined }),
  ];
  assert.deepEqual(totals(list, 'keys'), { p: 5, ' ': 1 });
  assert.deepEqual(Object.entries(totals(list, 'words')), [['__proto__', 3]]);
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
  assert.deepEqual(sessionRow(session()).slice(1), ['T', 'ABNT2', '40', '96%', '1:15']);
  assert.equal(sessionRow(session({ layout: '' }))[2], '-');
  assert.match(formatDate('2026-03-04T12:00:00Z'), /Mar 4, 2026/);
  assert.equal(formatDate('nonsense'), '-');
});
