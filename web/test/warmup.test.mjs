import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  warmable, warmupText, warmupWords, wordsOf,
} from '../js/warmup.js';

const item = { id: 't1', title: 'Answer', created: '2026-01-01T00:00:00Z' };
const body = 'I plan the work, then serve the user. Plan again: it\'s 3 days of "careful" planning!';
const session = (words, extra = {}) => ({ textId: 't1', title: 'Answer', date: '2026-02-01T10:00:00Z', words, ...extra });
const none = { weakWords: [] };

test('the words that can be warmed up', () => {
  assert.deepEqual(wordsOf(body), ['plan', 'work', 'then', 'serve', 'user', 'again', 'days', 'careful', 'planning']);
  assert.deepEqual(wordsOf('A to be or not.'), []);
});

test('words missed in this text come first, the most missed first', () => {
  const sessions = [session({ serve: 1, plan: 3 }), session({ serve: 1 }), { textId: 'other', words: { user: 9 } }];
  assert.deepEqual(warmupWords(item, body, none, sessions, []), ['plan', 'serve']);
});

test('then the weak words found in the text, then the words of the drill keys', () => {
  const stats = { weakWords: [{ name: 'zebra', errors: 5 }, { name: 'careful', errors: 4 }, { name: 'then', errors: 2 }] };
  const sessions = [session({ serve: 1 })];
  assert.deepEqual(warmupWords(item, body, stats, sessions, ['x', 'U']).slice(0, 3), ['serve', 'careful', 'then']);
  // 'u' is in 'user' and 'careful': the weak one is already taken, so 'user' follows.
  assert.deepEqual(warmupWords(item, body, stats, sessions, ['U']), ['serve', 'careful', 'then', 'user']);
});

test('five words at most, each once, and none without a reason', () => {
  const many = 'alpha bravo charlie delta echo foxtrot golf';
  const words = Object.fromEntries(many.split(' ').map((word) => [word, 1]));
  assert.equal(warmupWords(item, many, none, [session(words)], []).length, 5);
  assert.deepEqual(warmupWords(item, body, none, [], []), []);
  assert.deepEqual(warmupWords(item, body, none, [session({ plan: 1, Plan: 1 })], []), ['plan']);
});

test('an old session without a text id counts by its title', () => {
  const old = { title: 'Answer', date: '2026-02-01T10:00:00Z', words: { serve: 2 } };
  assert.deepEqual(warmupWords(item, body, none, [old], []), ['serve']);
});

test('a text outside the library has no sessions of its own', () => {
  const old = { title: 'Own text', date: '2026-02-01T10:00:00Z', words: { serve: 2 } };
  assert.deepEqual(warmupWords({ title: 'Own text' }, body, none, [old, session({ plan: 4 })], []), []);
});

test('the words are typed twice, the second time in the opposite order', () => {
  assert.equal(warmupText(['plan', 'serve', 'user']), 'plan serve user user serve plan');
  assert.equal(warmupText(['plan']), 'plan plan');
});

test('only a full prose text is warmed up', () => {
  const ok = { stage: 'full', code: false, kind: 'answer', whole: true };
  assert.equal(warmable(ok), true);
  assert.equal(warmable({ ...ok, kind: 'builtin' }), true);
  for (const change of [{ stage: 'gaps' }, { stage: 'question' }, { code: true }, { kind: 'check' }, { kind: 'drill' }, { whole: false }]) {
    assert.equal(Boolean(warmable({ ...ok, ...change })), false, JSON.stringify(change));
  }
});
