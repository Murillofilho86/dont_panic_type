import assert from 'node:assert/strict';
import { test } from 'node:test';
import { freeResult } from '../js/engine.js';
import { isFree, passes, pointLines, speakGuide } from '../js/free.js';
import { inputError } from '../js/llm.js';
import { entryOf, isDirty, newEntry, savePlan } from '../js/review.js';
import { sessionRow } from '../js/progress.js';

test('the stages typed freely and their points', () => {
  assert.deepEqual(['full', 'gaps', 'letters', 'points', 'question', undefined].map(isFree), [false, false, false, true, true, false]);
  assert.deepEqual(pointLines(' One \n\nTwo\n'), ['One', 'Two']);
  assert.deepEqual(pointLines(undefined), []);
  assert.equal(passes(4, 5), true);
  assert.equal(passes(3, 4), false);
  assert.equal(passes(0, 0), false);
});

test('the guide while speaking', () => {
  assert.match(speakGuide(0), /60 to 120/);
  assert.match(speakGuide(59.9), /60 to 120/);
  assert.equal(speakGuide(60), 'A good length.');
  assert.equal(speakGuide(120), 'A good length.');
  assert.match(speakGuide(121), /Longer/);
});

test('a session typed freely holds numbers only', () => {
  const item = { id: 'a', title: 'T', kind: 'answer', level: 'beginner', body: 'SECRET', points: 'SECRET' };
  const session = freeResult(item, { asked: 3, recalled: 2, seconds: 41.26, missed: ['SECRET'] }, new Date(), 'us', 'points');
  assert.equal(JSON.stringify(session).includes('SECRET'), false);
  assert.deepEqual({ ...session, date: '' }, {
    date: '', title: 'T', textId: 'a', kind: 'answer', level: 'beginner', stage: 'points', layout: 'us',
    wpm: 0, accuracy: 0, seconds: 41.3, asked: 3, recalled: 2, keys: {}, words: {}, keyStats: {},
  });
  const row = sessionRow({ ...session, recalled: undefined, spoken: 75, natural: 4 });
  assert.equal(row[2], 'Key points: 0 of 3 points · said aloud 1:15, natural 4/5');
  assert.deepEqual(row.slice(4, 6), ['-', '-']);
});

test('key points are part of an edit', () => {
  const entry = entryOf({ id: 'a', title: 'T', body: 'B', kind: 'own', points: 'One\r\nTwo' });
  const draft = { title: 'T', body: 'B', kind: 'own', points: 'One\nTwo' };
  assert.equal(isDirty(entry, draft), false);
  assert.equal(savePlan(entry, draft, true), 'none');
  assert.equal(savePlan(entry, { ...draft, points: 'One' }, true), 'update');
  assert.equal(isDirty(entryOf({ id: 'b', title: 'T', body: 'B' }), { ...draft, points: '' }), false);
  assert.equal(isDirty(newEntry(), { title: '', body: '', kind: 'own', points: 'One' }), true);
  assert.match(inputError('points', '  '), /text first/);
  assert.match(inputError('points', 'a'.repeat(4001)), /4,000/);
  assert.equal(inputError('points', 'I led.'), '');
});
