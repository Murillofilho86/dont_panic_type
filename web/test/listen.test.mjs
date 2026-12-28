import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  AFTER_RESULT, LOOKING, NO_VOICE, NOT_CHROME, chunks, isChrome, listenReason, pickVoice, voiceNote,
} from '../js/listen.js';

const brands = (...names) => ({ userAgentData: { brands: names.map((brand) => ({ brand, version: '159' })) } });

test('only Google Chrome counts as Chrome', () => {
  assert.equal(isChrome(brands('Not)A;Brand', 'Chromium', 'Google Chrome')), true);
  assert.equal(isChrome(brands('Not)A;Brand', 'Chromium')), false); // Chromium
  assert.equal(isChrome(brands('Brave', 'Chromium')), false);
  assert.equal(isChrome(brands('Microsoft Edge', 'Chromium')), false);
  assert.equal(isChrome({}), false); // Firefox has no userAgentData
  assert.equal(isChrome(undefined), false);
});

test('the voice: Google US English, else US English, else any English', () => {
  const voice = (name, lang) => ({ name, lang });
  const google = voice('Google US English', 'en-US');
  const us = voice('Other US', 'en_US');
  const uk = voice('Google UK English Female', 'en-GB');
  const german = voice('Google Deutsch', 'de-DE');
  assert.equal(pickVoice([german, uk, us, google]), google);
  assert.equal(pickVoice([german, uk, us]), us);
  assert.equal(pickVoice([german, uk]), uk);
  assert.equal(pickVoice([voice('Plain', 'en')]).name, 'Plain');
  assert.equal(pickVoice([german, voice('Enga', 'eng-XX')]), null);
  assert.equal(pickVoice([]), null);
});

test('when the text can be heard', () => {
  const voice = { name: 'Google US English' };
  const ready = { chrome: true, loaded: true, voice, stage: 'full', check: false, done: false };
  assert.equal(listenReason(ready), '');
  assert.equal(listenReason({ ...ready, done: true }), '');
  assert.equal(listenReason({ ...ready, chrome: false }), NOT_CHROME);
  assert.equal(listenReason({ ...ready, chrome: false, voice: null }), NOT_CHROME);
  assert.equal(listenReason({ ...ready, voice: null, loaded: false }), LOOKING);
  assert.equal(listenReason({ ...ready, voice: null }), NO_VOICE);
  for (const stage of ['gaps', 'letters', 'points', 'question']) {
    assert.equal(listenReason({ ...ready, stage }), AFTER_RESULT, stage);
    assert.equal(listenReason({ ...ready, stage, done: true }), '', stage);
  }
  assert.equal(listenReason({ ...ready, check: true }), AFTER_RESULT);
  assert.equal(listenReason({ ...ready, check: true, done: true }), '');
});

test('an online voice says where the text goes', () => {
  assert.equal(voiceNote({ name: 'Google US English', localService: false }), 'Online voice: Chrome sends the text to Google.');
  assert.equal(voiceNote({ name: 'Local', localService: true }), '');
  assert.equal(voiceNote(null), '');
});

test('the text is read in sentences, and a long one in pieces', () => {
  assert.deepEqual(chunks('Hi there. Is it "true?" Yes! No end'), ['Hi there.', 'Is it "true?"', 'Yes!', 'No end']);
  assert.deepEqual(chunks('It costs 3.5 dollars. OK.'), ['It costs 3.5 dollars.', 'OK.']);
  assert.deepEqual(chunks(''), []);
  assert.deepEqual(chunks('Two\nlines.'), ['Two lines.']);
  const words = Array.from({ length: 80 }, (_, i) => `word${i}`);
  const long = chunks(`${words.join(' ')}.`);
  assert.ok(long.length > 1 && long.every((piece) => piece.length <= 200), long.join('|'));
  assert.equal(long.join(' '), `${words.join(' ')}.`);
  const clause = `${'a'.repeat(150)}, ${'b '.repeat(60).trim()}.`;
  assert.equal(chunks(clause)[0], `${'a'.repeat(150)},`); // a comma is a better place to pause
  assert.deepEqual(chunks('x'.repeat(450)).map((piece) => piece.length), [200, 200, 50]);
});
