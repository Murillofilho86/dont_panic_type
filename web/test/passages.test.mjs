import assert from 'node:assert/strict';
import { test } from 'node:test';
import { LEVELS, PASSAGES, pickPassage } from '../js/passages.js';
import { normalizeText } from '../js/text.js';

const LENGTHS = { beginner: [55, 70], intermediate: [100, 120], advanced: [170, 190] };
const each = (level, check) => PASSAGES[level].forEach((p) => check(p.body, `${level}: ${p.title}`));

test('every level has a few passages of the right length, in plain ASCII', () => {
  assert.deepEqual(Object.keys(PASSAGES), Object.keys(LEVELS));
  for (const [level, [min, max]] of Object.entries(LENGTHS)) {
    assert.ok(PASSAGES[level].length >= 3, level);
    each(level, (body, name) => {
      const words = body.split(' ').length;
      assert.ok(words >= min && words <= max, `${name} has ${words} words`);
      assert.match(body, /^[ -~]+$/, name);
      assert.equal(normalizeText(body), body, `${name} changes when normalized`);
    });
  }
});

test('beginner passages have short sentences and little punctuation', () => {
  each('beginner', (body, name) => {
    assert.match(body, /^[A-Za-z .]+$/, name);
    for (const sentence of body.split('.')) assert.ok(sentence.trim().split(' ').length <= 12, name);
  });
});

test('intermediate passages use commas and periods', () => {
  each('intermediate', (body, name) => {
    assert.match(body, /^[A-Za-z .,']+$/, name);
    assert.ok(body.includes(','), name);
  });
});

test('advanced passages have numbers, quotes, parentheses and semicolons', () => {
  each('advanced', (body, name) => {
    for (const pattern of [/\d/, /"/, /\(.+\)/, /;/]) assert.match(body, pattern, name);
  });
});

test('pickPassage does not repeat the previous passage', () => {
  const [first, second] = PASSAGES.beginner;
  assert.equal(pickPassage('beginner', '', () => 0), first);
  assert.equal(pickPassage('beginner', first.title, () => 0), second);
  assert.equal(pickPassage('beginner', '', () => 0.999), PASSAGES.beginner.at(-1));
});
