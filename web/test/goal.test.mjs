import assert from 'node:assert/strict';
import { test } from 'node:test';
import { goalFor, goalResult, goalText, predictionText } from '../js/goal.js';

const at = (day) => new Date(2026, 11, day, 10).toISOString();
const session = (day, wpm, accuracy, more) => ({ date: at(day), kind: 'topic', level: 'beginner', wpm, accuracy, ...more });
const text = { kind: 'topic', level: 'beginner' };

test('the goal comes from the last five counted sessions of the level', () => {
  const sessions = [
    session(1, 90, 80), // too old
    session(2, 40, 95), session(3, 40, 95), session(4, 40, 95), session(5, 40, 95), session(6, 40, 95),
    session(7, 90, 100, { kind: 'drill' }), session(8, 90, 100, { stage: 'gaps' }),
    session(9, 90, 100, { level: 'advanced' }), session(10, 90, 100, { kind: 'code' }),
  ];
  assert.deepEqual(goalFor(sessions.toReversed(), text), { goalAccuracy: 96 });
  assert.deepEqual(goalFor([session(1, 40, 96), session(2, 41, 97), session(3, 43, 98)], text), { goalWpm: 43 });
});

test('the goal compares sessions typed with the same keyboard help', () => {
  const always = [1, 2, 3].map((day) => session(day, 40, 90));
  const less = [4, 5, 6].map((day) => session(day, 30, 80, { keyboard: 'mistake' }));
  const sessions = [...always, ...less];
  assert.deepEqual(goalFor(sessions, text), { goalAccuracy: 91 }, 'always is the default');
  assert.deepEqual(goalFor(sessions, text, 'always'), { goalAccuracy: 91 });
  assert.deepEqual(goalFor(sessions, text, 'mistake'), { goalAccuracy: 81 });
  assert.equal(goalFor(sessions, text, 'off'), null, 'no session typed with this help');
  assert.equal(goalFor([...always, ...less.slice(1)], text, 'mistake'), null, 'fewer than three');
});

test('there is no goal without three sessions, in drills or in weekly checks', () => {
  const sessions = [1, 2, 3].map((day) => session(day, 40, 90));
  assert.equal(goalFor(sessions.slice(1), text), null);
  assert.equal(goalFor(sessions, { kind: 'drill', level: 'beginner' }), null);
  assert.equal(goalFor(sessions, { kind: 'check', level: 'beginner' }), null);
  assert.equal(goalFor(sessions, { kind: 'own', level: '' }), null, 'a text without a level');
  assert.equal(goalFor(sessions, { kind: 'own' }), null);
  // Code is compared with code, whatever its level.
  const code = [1, 2, 3].map((day) => session(day, 20, 90, { kind: 'code', level: day === 1 ? '' : 'advanced' }));
  assert.deepEqual(goalFor(code, { kind: 'code' }), { goalAccuracy: 91 });
});

test('the result says by how much', () => {
  assert.equal(goalText({ goalAccuracy: 95.4 }), 'Goal: 95.4% accuracy');
  assert.equal(goalText({ goalWpm: 52 }), 'Goal: 52 WPM, keeping 96% accuracy');
  const accuracy = (got) => goalResult({ goalAccuracy: 95.4 }, { wpm: 1, accuracy: got });
  assert.equal(accuracy(96.1), 'Goal reached by 0.7 points: 96.1% accuracy, goal 95.4%.');
  assert.equal(accuracy(95.4), 'Goal reached: 95.4% accuracy, goal 95.4%.');
  assert.equal(accuracy(94.4), 'Goal missed by 1 point: 94.4% accuracy, goal 95.4%.');
  const speed = (wpm, got = 97) => goalResult({ goalWpm: 52 }, { wpm, accuracy: got });
  assert.equal(speed(55.4), 'Goal reached by 3 WPM: 55 WPM, goal 52.');
  assert.equal(speed(51.6), 'Goal reached: 52 WPM, goal 52.'); // as the result shows it
  assert.equal(speed(48), 'Goal missed by 4 WPM: 48 WPM, goal 52.');
  assert.equal(speed(80, 95.9), 'Goal missed: 95.9% accuracy is under 96%.');
});

test('the predictions are compared over the last ten', () => {
  const guess = (day, predicted, recalled, asked = 10) => ({ date: at(day), predicted, recalled, asked });
  assert.equal(predictionText([]), '');
  assert.equal(predictionText([{ date: at(1), asked: 5, recalled: 2 }]), '', 'skipped');
  assert.equal(predictionText([guess(1, 9, 7)]), 'You expect 20% more than you remember, from your last prediction.');
  assert.equal(predictionText([guess(1, 0, undefined), guess(2, 5, 8)]), 'You expect 15% less than you remember, from your last 2 predictions.');
  assert.equal(predictionText([guess(1, 5, 5), guess(2, 3, 3)]), 'You expect as much as you remember, from your last 2 predictions.');
  const many = [guess(1, 10, 0), ...Array.from({ length: 10 }, (_, i) => guess(i + 2, 6, 5))];
  assert.equal(predictionText(many), 'You expect 10% more than you remember, from your last 10 predictions.');
});
