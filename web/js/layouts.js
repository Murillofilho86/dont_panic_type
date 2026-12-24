// Keyboard layout data (SPEC 3.4). Pure: no DOM.
//
// Keys are identified by physical position, with the names of KeyboardEvent.code.
// A row is 15 units wide. An entry is [code, characters, width, label]; the
// characters are the unshifted and the shifted one.

export const LAYOUT_NAMES = { us: 'US', 'us-intl': 'US International', abnt2: 'ABNT2' };

const letters = (chars) => [...chars].map((c) => [`Key${c.toUpperCase()}`, c + c.toUpperCase()]);
const digits = (...pairs) => pairs.map((chars, i) => [`Digit${(i + 1) % 10}`, chars]);
const mod = (code, label, width) => [code, '', width, label];

const BOTTOM_ROW = [
  mod('ControlLeft', 'Ctrl', 1.25), mod('MetaLeft', 'Super', 1.25), mod('AltLeft', 'Alt', 1.25),
  ['Space', '  ', 6.25],
  mod('AltRight', 'AltGr', 1.25), mod('MetaRight', 'Super', 1.25), mod('ContextMenu', 'Menu', 1.25),
  mod('ControlRight', 'Ctrl', 1.25),
];

// ANSI keyboard: US and US International.
const ANSI = [
  [['Backquote', '`~'], ...digits('1!', '2@', '3#', '4$', '5%', '6^', '7&', '8*', '9(', '0)'),
    ['Minus', '-_'], ['Equal', '=+'], mod('Backspace', 'Backspace', 2)],
  [mod('Tab', 'Tab', 1.5), ...letters('qwertyuiop'),
    ['BracketLeft', '[{'], ['BracketRight', ']}'], ['Backslash', '\\|', 1.5]],
  [mod('CapsLock', 'Caps', 1.75), ...letters('asdfghjkl'),
    ['Semicolon', ';:'], ['Quote', '\'"'], mod('Enter', 'Enter', 2.25)],
  [mod('ShiftLeft', 'Shift', 2.25), ...letters('zxcvbnm'),
    ['Comma', ',<'], ['Period', '.>'], ['Slash', '/?'], mod('ShiftRight', 'Shift', 2.75)],
  BOTTOM_ROW,
];

// ABNT2 keyboard: ISO Enter, an extra key beside each Shift (IntlBackslash, IntlRo).
const ABNT2 = [
  [['Backquote', '\'"'], ...digits('1!', '2@', '3#', '4$', '5%', '6¨', '7&', '8*', '9(', '0)'),
    ['Minus', '-_'], ['Equal', '=+'], mod('Backspace', 'Backspace', 2)],
  [mod('Tab', 'Tab', 1.5), ...letters('qwertyuiop'),
    ['BracketLeft', '´`'], ['BracketRight', '[{'], mod('Enter', 'Enter', 1.5)],
  [mod('CapsLock', 'Caps', 1.75), ...letters('asdfghjkl'),
    ['Semicolon', 'çÇ'], ['Quote', '~^'], ['Backslash', ']}'], mod('EnterLower', '', 1.25)],
  [mod('ShiftLeft', 'Shift', 1.25), ['IntlBackslash', '\\|'], ...letters('zxcvbnm'),
    ['Comma', ',<'], ['Period', '.>'], ['Slash', ';:'], ['IntlRo', '/?'], mod('ShiftRight', 'Shift', 1.75)],
  BOTTOM_ROW,
];

// dead: the ASCII characters that need the key followed by Space.
const LAYOUTS = {
  us: { rows: ANSI, dead: '' },
  'us-intl': { rows: ANSI, dead: '\'"`~^' },
  abnt2: { rows: ABNT2, dead: '`~^' },
};

export const rowsOf = (layout) => LAYOUTS[layout].rows.map((row) => row.map(
  ([code, chars, width = 1, label = '']) => ({ code, chars, width, label }),
));

// Touch typing assigns fingers by position: l/r hand, then p(inky), r(ing), m(iddle), i(ndex), t(humb).
const FINGER_KEYS = {
  lp: ['Backquote', 'Digit1', 'Tab', 'KeyQ', 'CapsLock', 'KeyA', 'ShiftLeft', 'IntlBackslash', 'KeyZ'],
  lr: ['Digit2', 'KeyW', 'KeyS', 'KeyX'],
  lm: ['Digit3', 'KeyE', 'KeyD', 'KeyC'],
  li: ['Digit4', 'Digit5', 'KeyR', 'KeyT', 'KeyF', 'KeyG', 'KeyV', 'KeyB'],
  ri: ['Digit6', 'Digit7', 'KeyY', 'KeyU', 'KeyH', 'KeyJ', 'KeyN', 'KeyM'],
  rm: ['Digit8', 'KeyI', 'KeyK', 'Comma'],
  rr: ['Digit9', 'KeyO', 'KeyL', 'Period'],
  rp: ['Digit0', 'Minus', 'Equal', 'KeyP', 'BracketLeft', 'BracketRight', 'Backslash', 'Semicolon', 'Quote',
    'Slash', 'IntlRo', 'ShiftRight'],
  rt: ['Space'],
};

const FINGERS = Object.fromEntries(
  Object.entries(FINGER_KEYS).flatMap(([finger, codes]) => codes.map((code) => [code, finger])),
);

// Where the fingers rest. The left thumb also rests on Space.
export const HOME_KEYS = {
  lp: 'KeyA', lr: 'KeyS', lm: 'KeyD', li: 'KeyF', ri: 'KeyJ', rm: 'KeyK', rr: 'KeyL', rp: 'Semicolon',
};

// How to type a character: {code, finger, shift: null | {code, finger}, dead}, or null.
export function keysFor(layout, char) {
  if (char.length !== 1) return null;
  if (char === '\n') return { code: 'Enter', finger: 'rp', shift: null, dead: false };
  for (const [code, chars] of LAYOUTS[layout].rows.flat()) {
    const at = chars.indexOf(char);
    if (at < 0) continue;
    const finger = FINGERS[code];
    let shift = null;
    if (at === 1 && code !== 'Space') { // Shift goes to the hand opposite to the character
      shift = finger.startsWith('l') ? { code: 'ShiftRight', finger: 'rp' } : { code: 'ShiftLeft', finger: 'lp' };
    }
    return { code, finger, shift, dead: LAYOUTS[layout].dead.includes(char) };
  }
  return null;
}
