import assert from 'node:assert/strict';
import { test } from 'node:test';
import { drillItem, drillSentences, drillTargets, drillWords, targetsOf } from '../js/drill.js';
import { createEngine, sessionResult, typeChar } from '../js/engine.js';
import { CHECKS, PASSAGES } from '../js/passages.js';
import { drilledText } from '../js/progress.js';
import { normalizeText } from '../js/text.js';
import { WORDS } from '../js/words.js';

// The same numbers each run.
const seeded = () => {
  let seed = 7;
  return () => {
    seed = (seed * 48271) % 2147483647;
    return seed / 2147483647;
  };
};
const keys = (names) => [...names].map((name) => ({ name }));

test('each letter is in at least 15 words, and no word is twice in the list', () => {
  for (const letter of 'abcdefghijklmnopqrstuvwxyz') {
    assert.ok(WORDS.filter((word) => word.includes(letter)).length >= 15, letter);
  }
  assert.equal(new Set(WORDS).size, WORDS.length);
  assert.deepEqual(WORDS.filter((word) => !/^[a-z]+$/.test(word)), []);
});

test('the targets are the two most missed keys and the slowest one besides them', () => {
  assert.deepEqual(drillTargets({ weakKeys: keys(' xze'), slowKeys: keys('xq') }), ['x', 'z', 'q']);
  assert.deepEqual(drillTargets({ weakKeys: keys('x'), slowKeys: [] }), ['x']);
  assert.deepEqual(drillTargets({ weakKeys: [], slowKeys: keys(' \nq') }), ['q']);
  assert.deepEqual(drillTargets({ weakKeys: keys(' é'), slowKeys: [] }), []);
});

test('about 20 words contain the targets, each with its share', () => {
  const words = drillWords(['x', 'z', 'q'], seeded());
  assert.equal(words.length, 20);
  assert.equal(new Set(words).size, 20);
  assert.ok(words.every((word) => /[xzq]/.test(word)), words.join(' '));
  for (const key of 'xzq') assert.ok(words.filter((word) => word.includes(key)).length >= 6, key);
  assert.notDeepEqual(words, drillWords(['x', 'z', 'q'], () => 0));
  // A capital starts a word; digits and punctuation are in no word.
  assert.ok(drillWords(['T'], seeded()).every((word) => /^T[a-z]+$/.test(word)));
  assert.deepEqual(drillWords(['7', ';'], seeded()), []);
});

test('the two sentences that use the targets most', () => {
  const texts = ['No key here. A lazy dog! Is it "a puzzle?" Zebras doze.', 'Zebras doze. Fizz and buzz, fizz and buzz.'];
  assert.deepEqual(drillSentences(['z'], texts), ['Fizz and buzz, fizz and buzz.', 'Is it "a puzzle?"']);
  assert.deepEqual(drillSentences([';'], texts), []);
});

test('a drill needs no library, and never uses a weekly check', () => {
  const stats = { weakKeys: keys('e;'), slowKeys: keys('t') };
  const item = drillItem(stats, [], seeded());
  assert.equal(item.kind, 'drill');
  assert.equal(item.title, 'Drill: e ; t');
  assert.equal(item.targets, 'e ; t');
  assert.match(item.body, /;/);
  const checks = Object.values(CHECKS).map(normalizeText);
  const builtIn = Object.values(PASSAGES).flat().map(({ body }) => normalizeText(body));
  for (const sentence of drillSentences(['e', ';', 't'], builtIn)) {
    assert.ok(item.body.includes(sentence));
    assert.ok(checks.every((check) => !check.includes(sentence)));
  }
  // The user's own sentences win ties; code is left out.
  const own = [{ kind: 'own', body: 'Own; words; here; now.' }, { kind: 'code', body: 'a; b; c; d; e; f; g; h; i; j;' }];
  const mine = drillItem({ weakKeys: keys(';'), slowKeys: [] }, own, seeded());
  assert.ok(mine.body.startsWith('Own; words; here; now. '), mine.body);
  assert.doesNotMatch(mine.body, /a; b;/);
  assert.equal(drillItem({ weakKeys: [], slowKeys: [] }, own), null);
});

test('a drill session says which keys it trained', () => {
  assert.equal(targetsOf({ kind: 'drill', targets: 'e ;' }), 'e ;');
  assert.equal(targetsOf({ kind: 'drill', input: 'p b because' }), 'p b');
  assert.equal(targetsOf({ kind: 'drill' }), '');
  assert.equal(targetsOf({ kind: 'topic', input: 'a b' }), '');

  const state = typeChar(createEngine('a'), 'a', 1000);
  const session = (item) => sessionResult(item, state, new Date(), 'us');
  assert.equal(session({ title: 'D', kind: 'drill', targets: 'a' }).targets, 'a');
  assert.equal('targets' in session({ title: 'T', kind: 'own', targets: '' }), false);
});

test('a drilled key is compared before and after', () => {
  assert.equal(drilledText({ name: 'p', before: 9.1, after: 4, missing: 0 }), 'p: 9% before, 4% after');
  assert.equal(drilledText({ name: 'p', before: 0.4, after: null, missing: 1 }), 'p: <1% before, 1 more session to compare');
  assert.equal(drilledText({ name: 'z', before: null, after: null, missing: 5 }), 'z: not typed before, 5 more sessions to compare');
  assert.equal(drilledText({ name: ';', before: 0, after: null, missing: 0 }), ';: 0% before, not typed after');
});
