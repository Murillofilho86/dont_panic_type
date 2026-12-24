import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  CV_LIMIT, charCount, cvCounter, cvError, isResumeFile, kindLabel, pageFromHash, preview, textError,
} from '../js/logic.js';

test('pageFromHash falls back to texts', () => {
  assert.equal(pageFromHash('#practice'), 'practice');
  assert.equal(pageFromHash('#progress'), 'progress');
  assert.equal(pageFromHash(''), 'texts');
  assert.equal(pageFromHash('#nope'), 'texts');
});

test('charCount counts code points', () => {
  assert.equal(charCount('abc'), 3);
  assert.equal(charCount('é😀'), 2);
});

test('résumé limit is 20,000 characters', () => {
  assert.equal(cvError(''), '');
  assert.equal(cvError('a'.repeat(CV_LIMIT)), '');
  assert.equal(cvError('😀'.repeat(CV_LIMIT)), '');
  assert.match(cvError('a'.repeat(CV_LIMIT + 1)), /too long/);
  assert.deepEqual(cvCounter('ab'), { over: false, label: '2 / 20,000 characters' });
  assert.deepEqual(cvCounter('a'.repeat(CV_LIMIT + 1)), {
    over: true,
    label: '20,001 / 20,000 characters (too long)',
  });
});

test('textError requires a title and a body', () => {
  assert.equal(textError('Title', 'Body'), '');
  assert.equal(textError('  ', 'Body'), 'Enter a title.');
  assert.equal(textError('Title', '\n\t'), 'Enter the text body.');
});

test('isResumeFile accepts only .txt and .md', () => {
  assert.ok(isResumeFile('cv.txt'));
  assert.ok(isResumeFile('CV.MD'));
  assert.ok(!isResumeFile('cv.pdf'));
  assert.ok(!isResumeFile('cv.txt.exe'));
  assert.ok(!isResumeFile('txt'));
});

test('preview collapses whitespace and truncates', () => {
  assert.equal(preview(' one\n\ntwo '), 'one two');
  assert.equal(preview('abcdef', 3), 'abc...');
  assert.equal(preview('abc', 3), 'abc');
});

test('kindLabel names the kinds and keeps unknown ones', () => {
  assert.equal(kindLabel('own'), 'Own text');
  assert.equal(kindLabel('level'), 'Free passage');
  assert.equal(kindLabel('topic'), 'Topic passage');
  assert.equal(kindLabel('answer'), 'Interview answer');
  assert.equal(kindLabel('drill'), 'Drill');
  assert.equal(kindLabel('code'), 'Code');
  assert.equal(kindLabel('other'), 'other');
});
