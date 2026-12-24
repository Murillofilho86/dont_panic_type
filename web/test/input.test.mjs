import assert from 'node:assert/strict';
import { test } from 'node:test';
import { captureTyping } from '../js/input.js';

// A stand-in for the textarea: the value plus events, as a browser would fire them.
function fakeField() {
  const field = new EventTarget();
  field.value = '';
  const typed = [];
  const capture = captureTyping(field, (char) => typed.push(char));
  const fire = (type, props = {}) => {
    const event = Object.assign(new Event(type, { cancelable: true }), props);
    field.dispatchEvent(event);
    return event;
  };
  const insert = (value, isComposing = false) => {
    field.value = value;
    fire('input', { isComposing });
  };
  return { field, typed, capture, fire, insert };
}

test('each inserted character is reported once and the field is emptied', () => {
  const { field, typed, insert } = fakeField();
  insert('a');
  insert('bc');
  insert('\r\n');
  assert.deepEqual(typed, ['a', 'b', 'c', '\n']);
  assert.equal(field.value, '');
});

test('dead key, Chromium order: input then compositionend', () => {
  const { typed, fire, insert } = fakeField();
  fire('compositionstart');
  insert('´', true);
  insert('é', true);
  assert.deepEqual(typed, []);
  fire('compositionend');
  assert.deepEqual(typed, ['é']);
});

test('dead key, Firefox order: compositionend then input', () => {
  const { field, typed, fire, insert } = fakeField();
  fire('compositionstart');
  insert('~', true);
  field.value = '~';
  fire('compositionend');
  fire('input', { isComposing: false });
  assert.deepEqual(typed, ['~']);
});

test('paste and drop are blocked', () => {
  const { fire } = fakeField();
  assert.ok(fire('paste').defaultPrevented);
  assert.ok(fire('drop').defaultPrevented);
});

test('reset forgets an unfinished composition', () => {
  const { field, typed, capture, fire, insert } = fakeField();
  fire('compositionstart');
  field.value = '^';
  capture.reset();
  assert.equal(field.value, '');
  insert('a');
  assert.deepEqual(typed, ['a']);
});
