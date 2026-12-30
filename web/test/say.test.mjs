import assert from 'node:assert/strict';
import { test } from 'node:test';
import { offersSteps, sentences } from '../js/say.js';

test('the steps follow every recall stage of a whole text, and nothing else', () => {
  const whole = true;
  for (const stage of ['gaps', 'letters', 'points', 'question']) {
    assert.equal(offersSteps({ stage, code: false, whole }), true, stage);
    assert.equal(offersSteps({ stage, code: true, whole }), false, `${stage} in code`);
    assert.equal(offersSteps({ stage, code: false, whole: false }), false, `${stage} of a part`);
  }
  assert.equal(offersSteps({ stage: 'full', code: false, whole }), false); // also the weekly check
});

test('step 3 reads one sentence at a time, and waits', () => {
  const steps = sentences('Hi there. Is it true? Yes!');
  assert.equal(steps.started(), false);
  assert.equal(steps.line(), '3 sentences');
  assert.equal(steps.next(), 'Hi there.');
  assert.equal(steps.line(), 'Sentence 1 of 3');
  assert.equal(steps.again(), 'Hi there.');
  assert.equal(steps.next(), 'Is it true?');
  assert.equal(steps.last(), false);
  assert.equal(steps.next(), 'Yes!');
  assert.equal(steps.last(), true);
  assert.equal(steps.next(), 'Yes!'); // there is no sentence after the last
  assert.equal(steps.line(), 'Sentence 3 of 3');
  assert.equal(steps.again(), 'Yes!');
});

test('one sentence is one sentence', () => {
  const steps = sentences('Only one.');
  assert.equal(steps.line(), '1 sentence');
  assert.equal(steps.last(), false); // nothing was read yet
  steps.next();
  assert.equal(steps.last(), true);
});
