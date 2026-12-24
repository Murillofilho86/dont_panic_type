import assert from 'node:assert/strict';
import { test } from 'node:test';
import { watchCapsLock } from '../js/caps-lock.js';

function watched() {
  const target = new EventTarget();
  const changes = [];
  watchCapsLock(target, (on) => changes.push(on));
  const fire = (type, key, caps, repeat = false) => target.dispatchEvent(
    Object.assign(new Event(type), { key, repeat, getModifierState: (name) => name === 'CapsLock' && caps }),
  );
  return { target, changes, fire };
}

test('typing tells the state, and only changes are reported', () => {
  const { changes, fire } = watched();
  fire('keydown', 'a', false);
  fire('keydown', 'A', true); // it was turned on in another window
  fire('keyup', 'A', true);
  fire('keydown', 'b', false);
  assert.deepEqual(changes, [true, false]);
});

test('the Caps Lock key itself, with the events of Linux', () => {
  const { changes, fire } = watched();
  fire('keydown', 'CapsLock', false);
  fire('keydown', 'CapsLock', true, true); // held down
  fire('keyup', 'CapsLock', true);
  assert.deepEqual(changes, [true]);
  fire('keydown', 'CapsLock', true);
  fire('keyup', 'CapsLock', true);
  assert.deepEqual(changes, [true, false]);
  fire('keydown', 'a', false);
  assert.deepEqual(changes, [true, false]);
});

test('a remapped key and events without modifiers change nothing', () => {
  const { target, changes, fire } = watched();
  fire('keydown', 'Compose', false);
  fire('keyup', 'Compose', false);
  target.dispatchEvent(new Event('keydown'));
  assert.deepEqual(changes, []);
});
