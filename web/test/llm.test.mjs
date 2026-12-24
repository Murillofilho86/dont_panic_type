import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  INPUT_LIMIT, feedbackInput, inputError, parseQuestions, recipientName, resumeError, unavailableReason, usesResume,
} from '../js/llm.js';

test('inputs are required and limited to 4,000 characters', () => {
  assert.equal(inputError('level', ''), '');
  assert.equal(inputError('topic', ' '), 'Enter a topic.');
  assert.equal(inputError('code', ''), 'Enter a programming language.');
  assert.equal(inputError('questions', ''), 'Enter the target role.');
  assert.match(inputError('answer', '\n'), /question/);
  assert.equal(inputError('topic', ` ${'😀'.repeat(INPUT_LIMIT)} `), '');
  assert.match(inputError('answer', 'a'.repeat(INPUT_LIMIT + 1)), /4,000/);
});

test('questions and answers need the saved résumé', () => {
  assert.deepEqual(['level', 'topic', 'answer', 'questions', 'feedback'].filter(usesResume), ['answer', 'questions']);
  assert.equal(resumeError('Go developer', 'Go developer'), '');
  assert.match(resumeError('Edited', 'Go developer'), /unsaved changes/);
  assert.match(resumeError('', 'Go developer'), /unsaved changes/);
  assert.match(resumeError(' ', ' '), /save it first/);
  assert.match(resumeError('', null), /not loaded/);
});

test('generation is off with a reason unless the LLM is available', () => {
  assert.equal(unavailableReason({ available: true, model: 'claude-opus-5-5' }), '');
  assert.match(unavailableReason({ available: false, model: 'claude-opus-5-5', recipient: 'Anthropic' }),
    /^Anthropic is not available with the model claude-opus-5-5, .*ant auth login/);
  const other = unavailableReason({ available: false, model: 'kimi-k2', recipient: 'OpenCode' });
  assert.match(other, /^OpenCode is not available with the model kimi-k2, .*LLM_API_KEY/);
  assert.doesNotMatch(other, /ANTHROPIC|Claude is/);
  assert.match(unavailableReason(undefined), /Checking/);
  assert.match(unavailableReason(null), /Could not check/);
});

test('the privacy notice names who gets the résumé, and no one in particular while unknown', () => {
  assert.equal(recipientName({ available: true, model: 'm', recipient: 'Anthropic' }), 'Anthropic');
  assert.equal(recipientName({ available: false, model: 'm', recipient: 'localhost:11434' }), 'localhost:11434');
  for (const unknown of [undefined, null, {}]) assert.equal(recipientName(unknown), 'the configured LLM provider');
});

test('questions are read one per line, without list markers', () => {
  const text = '1. Why Go?\n\n2) What did you build?\r\n- How do you test?\n  * And 3.5 years of what?  \n2024 was busy, why?\n';
  assert.deepEqual(parseQuestions(text), [
    'Why Go?', 'What did you build?', 'How do you test?', 'And 3.5 years of what?', '2024 was busy, why?',
  ]);
  assert.deepEqual(parseQuestions(' \n\n'), []);
});

test('feedback gets the metrics only', () => {
  const session = {
    date: '2026-01-02T03:04:05Z', title: 'Secret title', layout: 'us',
    wpm: 40.5, accuracy: 96, seconds: 30, keys: { p: 3, ' ': 1 }, words: { example: 2 },
  };
  assert.deepEqual(JSON.parse(feedbackInput(session)), {
    wpm: 40.5, accuracy: 96, seconds: 30, keys: { p: 3, ' ': 1 }, words: { example: 2 },
  });
});

test('feedback for a long text stays within the input limit', () => {
  const many = (name) => Object.fromEntries(Array.from({ length: 300 }, (_, i) => [name(i), i + 1]));
  const input = feedbackInput({
    wpm: 1, accuracy: 1, seconds: 1,
    keys: many((i) => String.fromCharCode(33 + i)),
    words: many((i) => `${i}`.padEnd(600, 'w')),
  });
  assert.ok(input.length <= INPUT_LIMIT, `${input.length}`);
  const { words } = JSON.parse(input);
  assert.equal(Object.keys(words).length, 10);
  assert.equal(Object.values(words)[0], 300); // the weakest ones are kept
});
