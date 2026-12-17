import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import {
  DEFAULTS, PROPERTIES, applyTheme, contrast, followTheme, isLight, readable, textOn, themeStyles,
} from '../js/theme.js';

const css = readFileSync(new URL('../css/style.css', import.meta.url), 'utf8');

// catppuccin-latte, as shipped by Omarchy.
const LATTE = {
  background: '#eff1f5', 'dark-background': '#e3e4e8', 'darker-background': '#d7d8dc',
  'lighter-background': '#dce0e8', foreground: '#4c4f69', 'bright-foreground': '#4c4f69',
  muted: '#acb0be', accent: '#1e66f5', magenta: '#ea76cb', green: '#40a02b', yellow: '#df8e1d', red: '#d20f39',
};

test('the default tokens are those of the style sheet', () => {
  for (const [name, value] of Object.entries(DEFAULTS)) assert.ok(css.includes(`--${name}: ${value};`), name);
});

test('contrast follows WCAG', () => {
  assert.equal(Math.round(contrast('#000000', '#ffffff')), 21);
  assert.equal(contrast('#777777', '#777777'), 1);
  assert.ok(isLight('#eff1f5'));
  assert.ok(!isLight(DEFAULTS.background));
});

test('a readable color is kept, a faint one is darkened or lightened', () => {
  assert.equal(readable('#9ece6a', ['#1a1b26'], '#ffffff'), '#9ece6a');
  for (const [color, surface, end] of [['#d9b56d', '#eff1f5', '#000000'], ['#565d60', '#101315', '#ffffff']]) {
    const ink = readable(color, [surface], end);
    assert.notEqual(ink, color);
    assert.ok(contrast(ink, surface) >= 4.5, `${ink} on ${surface}`);
  }
});

test('text on a filled block can be read', () => {
  assert.equal(textOn('#7aa2f7', '#0e0e14'), '#0e0e14');
  assert.equal(textOn('#d20f39', '#d7d8dc'), '#ffffff');
  assert.equal(textOn('#ea76cb', '#d7d8dc'), '#000000');
});

test('no theme means no overrides', () => {
  for (const colors of [{}, null, undefined, { gold: '#000000' }]) {
    assert.deepEqual(themeStyles(colors), { scheme: '', vars: {} });
  }
});

test('only known tokens with #rrggbb values are applied, and gold is kept', () => {
  const { vars } = themeStyles({ accent: '#123456', gold: '#000000', nope: '#ffffff', red: 'url(x)' });
  assert.equal(vars['--accent'], '#123456');
  assert.ok(!('--gold' in vars) && !('--nope' in vars) && !('--red' in vars));
  for (const name of Object.keys(vars)) assert.ok(PROPERTIES.includes(name), name);
});

test('a light theme stays readable', () => {
  const { scheme, vars } = themeStyles(LATTE);
  assert.equal(scheme, 'light');
  assert.equal(vars['--background'], '#eff1f5');
  for (const name of ['gold', 'accent', 'magenta', 'green', 'yellow', 'red']) {
    for (const surface of ['background', 'dark-background', 'darker-background']) {
      assert.ok(contrast(vars[`--${name}-ink`], LATTE[surface]) >= 4.5, `${name} on ${surface}`);
    }
  }
  for (const name of ['accent', 'magenta', 'red']) {
    assert.ok(contrast(vars[`--on-${name}`], LATTE[name]) >= 4.5, `text on ${name}`);
  }
});

test('the default colors are not altered by a theme equal to them', () => {
  const { scheme, vars } = themeStyles(DEFAULTS);
  assert.equal(scheme, 'dark');
  for (const name of ['gold', 'accent', 'magenta', 'green', 'yellow', 'red']) {
    assert.equal(vars[`--${name}-ink`], DEFAULTS[name], name);
  }
});

function fakeStyle() {
  const set = new Map();
  return { set, colorScheme: '', setProperty: (n, v) => set.set(n, v), removeProperty: (n) => set.delete(n) };
}

test('overrides that disappear are removed', () => {
  const style = fakeStyle();
  applyTheme(style, themeStyles(LATTE));
  assert.equal(style.set.get('--accent'), '#1e66f5');
  assert.equal(style.colorScheme, 'light');
  applyTheme(style, themeStyles({ accent: '#123456' }));
  assert.ok(!style.set.has('--background'));
  applyTheme(style, themeStyles({}));
  assert.equal(style.set.size, 0);
  assert.equal(style.colorScheme, '');
});

test('the theme is read again on focus, and a failure or a late answer changes nothing', async () => {
  const style = fakeStyle();
  const answers = [];
  const getTheme = () => new Promise((resolve, reject) => answers.push({ resolve, reject }));
  let onFocus;
  const win = { addEventListener: (type, listener) => { assert.equal(type, 'focus'); onFocus = listener; } };

  const first = followTheme(getTheme, { style }, win);
  answers[0].resolve({ colors: { accent: '#111111' } });
  await first;
  assert.equal(style.set.get('--accent'), '#111111');

  const failed = onFocus();
  answers[1].reject(new Error('offline'));
  await failed;
  assert.equal(style.set.get('--accent'), '#111111');

  const stale = onFocus();
  const fresh = onFocus();
  answers[3].resolve({ colors: {} });
  answers[2].resolve({ colors: { accent: '#222222' } });
  await Promise.all([stale, fresh]);
  assert.equal(style.set.size, 0);
});
