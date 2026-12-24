import assert from 'node:assert/strict';
import { test } from 'node:test';
import { HOME_KEYS, LAYOUT_NAMES, keysFor, rowsOf } from '../js/layouts.js';

const LAYOUTS = Object.keys(LAYOUT_NAMES);
const ASCII = Array.from({ length: 95 }, (_, i) => String.fromCharCode(32 + i));

test('every printable ASCII character has a key, Shift and finger in the three layouts', () => {
  assert.deepEqual(LAYOUTS, ['us', 'us-intl', 'abnt2']);
  for (const layout of LAYOUTS) {
    const codes = new Set(rowsOf(layout).flat().map((key) => key.code));
    const used = new Set();
    for (const char of ASCII) {
      const press = keysFor(layout, char);
      assert.ok(press, `${layout}: no key for ${char}`);
      assert.ok(codes.has(press.code), `${layout} ${char}: ${press.code} is not on the keyboard`);
      assert.match(press.finger, /^[lr][prmit]$/, `${layout} ${char}`);
      if (press.shift) {
        assert.ok(codes.has(press.shift.code), `${layout} ${char}`);
        // Shift is always on the hand opposite to the character.
        assert.notEqual(press.shift.finger[0], press.finger[0], `${layout} ${char}`);
      }
      // No two characters are typed the same way.
      const way = `${press.code} ${Boolean(press.shift)}`;
      assert.ok(!used.has(way), `${layout} ${char}: ${way} is taken`);
      used.add(way);
    }
  }
});

test('characters outside printable ASCII have no key', () => {
  for (const char of ['', 'ab', 'é', 'ç']) assert.equal(keysFor('us', char), null, char);
});

// character: [code, needs Shift, finger], as printed on the keyboards.
const COMMON = {
  a: ['KeyA', false, 'lp'], A: ['KeyA', true, 'lp'], f: ['KeyF', false, 'li'], j: ['KeyJ', false, 'ri'],
  b: ['KeyB', false, 'li'], y: ['KeyY', false, 'ri'], P: ['KeyP', true, 'rp'], z: ['KeyZ', false, 'lp'],
  1: ['Digit1', false, 'lp'], 6: ['Digit6', false, 'ri'], 0: ['Digit0', false, 'rp'], '@': ['Digit2', true, 'lr'],
  '(': ['Digit9', true, 'rr'], '-': ['Minus', false, 'rp'], '+': ['Equal', true, 'rp'], ',': ['Comma', false, 'rm'],
  '>': ['Period', true, 'rr'], ' ': ['Space', false, 'rt'],
};
const ANSI = {
  '`': ['Backquote', false, 'lp'], '~': ['Backquote', true, 'lp'], '^': ['Digit6', true, 'ri'],
  '[': ['BracketLeft', false, 'rp'], '}': ['BracketRight', true, 'rp'], '\\': ['Backslash', false, 'rp'],
  '|': ['Backslash', true, 'rp'], ';': ['Semicolon', false, 'rp'], ':': ['Semicolon', true, 'rp'],
  "'": ['Quote', false, 'rp'], '"': ['Quote', true, 'rp'], '/': ['Slash', false, 'rp'], '?': ['Slash', true, 'rp'],
};
const ABNT2 = {
  "'": ['Backquote', false, 'lp'], '"': ['Backquote', true, 'lp'], '`': ['BracketLeft', true, 'rp'],
  '[': ['BracketRight', false, 'rp'], '{': ['BracketRight', true, 'rp'], '~': ['Quote', false, 'rp'],
  '^': ['Quote', true, 'rp'], ']': ['Backslash', false, 'rp'], '}': ['Backslash', true, 'rp'],
  '\\': ['IntlBackslash', false, 'lp'], '|': ['IntlBackslash', true, 'lp'], ';': ['Slash', false, 'rp'],
  ':': ['Slash', true, 'rp'], '/': ['IntlRo', false, 'rp'], '?': ['IntlRo', true, 'rp'],
};

test('each layout uses the right physical key', () => {
  for (const [layout, own] of [['us', ANSI], ['us-intl', ANSI], ['abnt2', ABNT2]]) {
    for (const [char, [code, shift, finger]] of Object.entries({ ...COMMON, ...own })) {
      const press = keysFor(layout, char);
      assert.deepEqual([press.code, Boolean(press.shift), press.finger], [code, shift, finger], `${layout} ${char}`);
    }
  }
});

test('Shift uses the pinky of the other hand', () => {
  assert.deepEqual(keysFor('us', 'A').shift, { code: 'ShiftRight', finger: 'rp' });
  assert.deepEqual(keysFor('us', 'J').shift, { code: 'ShiftLeft', finger: 'lp' });
  assert.equal(keysFor('us', 'j').shift, null);
});

test('dead keys that produce ASCII', () => {
  const dead = (layout) => ASCII.filter((char) => keysFor(layout, char).dead).join('');
  assert.equal(dead('us'), '');
  assert.equal(dead('us-intl'), '"\'^`~');
  assert.equal(dead('abnt2'), '^`~');
});

test('rows are 15 units wide, except where ISO Enter takes two', () => {
  for (const layout of LAYOUTS) {
    for (const row of rowsOf(layout)) assert.equal(row.reduce((sum, key) => sum + key.width, 0), 15, layout);
    const codes = rowsOf(layout).flat().map((key) => key.code);
    assert.equal(new Set(codes).size, codes.length, `${layout}: repeated key`);
    for (const code of Object.values(HOME_KEYS)) assert.ok(codes.includes(code), `${layout} ${code}`);
  }
});

test('Enter is typed with the right little finger on every layout', () => {
  for (const layout of ['us', 'us-intl', 'abnt2']) {
    assert.deepEqual(keysFor(layout, '\n'), { code: 'Enter', finger: 'rp', shift: null, dead: false });
  }
});
