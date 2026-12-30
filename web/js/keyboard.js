// DOM code of the virtual keyboard and the hands drawn over it.
import { handPaths } from './hands.js';
import { HOME_KEYS, rowsOf } from './layouts.js';

const byId = (id) => document.getElementById(id);
const UNITS_PER_ROW = 15;
const COLUMNS_PER_UNIT = 4; // as in the style sheet

// Keycap text: letters once, other keys with the shifted character above.
function captions({ chars, label }) {
  if (label || !chars.trim()) return [label];
  const [plain, shifted] = chars;
  return plain.toUpperCase() === shifted ? [shifted] : [shifted, plain];
}

export function initKeyboard() {
  const board = byId('keyboard');
  const keys = byId('keys');
  const hands = byId('hands');
  let elements = new Map(); // by key code
  let target = null; // as returned by keysFor
  let help = 'always'; // see setHelp
  let revealed = false; // after a mistake, the keyboard is shown

  const centre = (element) => ({
    x: element.offsetLeft + element.offsetWidth / 2,
    y: element.offsetTop + element.offsetHeight / 2,
  });

  // Aligns the hands with the keys as they are on screen now.
  function drawHands() {
    if (!keys.offsetWidth || !elements.size) return; // not visible; drawn when it is
    const at = (code) => centre(elements.get(code));
    const geometry = {
      unit: keys.offsetWidth / UNITS_PER_ROW,
      homes: Object.fromEntries(Object.entries(HOME_KEYS).map(([finger, code]) => [finger, at(code)])),
      rowY: at('KeyF').y,
      space: at('Space'),
    };
    const targets = {};
    for (const press of [target, target?.shift]) {
      if (press) targets[press.finger] = at(press.code);
    }
    for (const side of ['l', 'r']) {
      const shape = handPaths(side, geometry, targets);
      const hand = byId(side === 'l' ? 'hand-left' : 'hand-right');
      hand.querySelector('.hand').setAttribute('d', shape.outline);
      hand.querySelector('.details').setAttribute('d', shape.details);
      for (const path of hand.querySelectorAll('[data-finger]')) {
        path.setAttribute('d', shape.fingers[path.dataset.finger]);
        path.classList.toggle('active', Boolean(targets[path.dataset.finger]));
      }
    }
  }

  function highlight() {
    for (const element of keys.querySelectorAll('.next')) element.classList.remove('next');
    const lower = target?.code === 'Enter' ? 'EnterLower' : ''; // the other half of the ISO key
    for (const code of [target?.code, lower, target?.shift?.code]) {
      elements.get(code)?.classList.add('next');
    }
    drawHands();
  }

  function applyHelp() {
    board.classList.toggle('help-off', help === 'off');
    board.classList.toggle('concealed', help === 'mistake' && !revealed);
  }

  new ResizeObserver(drawHands).observe(board);

  return {
    setLayout(layout) {
      elements = new Map();
      const home = new Set(Object.values(HOME_KEYS));
      keys.replaceChildren(...rowsOf(layout).flat().map((key) => {
        const element = document.createElement('div');
        element.className = 'key';
        element.classList.toggle('home', home.has(key.code));
        element.classList.toggle('modifier', Boolean(key.label));
        element.dataset.code = key.code;
        element.style.gridColumn = `span ${key.width * COLUMNS_PER_UNIT}`;
        element.append(...captions(key).map((text) => {
          const span = document.createElement('span');
          span.textContent = text;
          return span;
        }));
        elements.set(key.code, element);
        return element;
      }));
      // The two halves of the ISO Enter key are drawn as one.
      elements.get('Enter').classList.toggle('enter-top', elements.has('EnterLower'));
      // The old target may name a key this layout does not have. The caller sets a new one.
      target = null;
      highlight();
    },
    setTarget(next) {
      target = next;
      highlight();
    },
    showCapsLock(on) {
      board.classList.toggle('caps-on', on); // on the board, so a new layout keeps it
    },
    showHands(shown) {
      hands.classList.toggle('off', !shown);
    },
    // How much of the keyboard shows (SPEC 4.5): 'always', 'mistake' (only while revealed) or 'off'.
    setHelp(next) {
      help = next;
      revealed = false;
      applyHelp();
    },
    reveal(shown) {
      revealed = shown;
      applyHelp();
    },
  };
}
