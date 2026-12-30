import assert from 'node:assert/strict';
import { test } from 'node:test';
import { CHOICES, classifyLayoutMap, detectLayout, layoutMessage } from '../js/detect.js';
import {
  keyboardHelp, preferenceCookie, readPreference, speechRate,
} from '../js/prefs.js';

const US = { KeyQ: 'q', Semicolon: ';', BracketLeft: '[', Backslash: '\\', Quote: "'" };
const map = (entries) => new Map(Object.entries(entries));

test('classifyLayoutMap recognizes the supported layouts only', () => {
  assert.equal(classifyLayoutMap(map(US)), 'us');
  for (const quote of ['Dead', '´', '́']) assert.equal(classifyLayoutMap(map({ ...US, Quote: quote })), 'us-intl');
  const { Quote, ...noQuote } = US;
  assert.equal(classifyLayoutMap(map(noQuote)), 'us-intl');
  assert.equal(classifyLayoutMap(map({ KeyQ: 'q', Semicolon: 'ç', Backslash: ']' })), 'abnt2');
  assert.equal(classifyLayoutMap(map({ KeyQ: 'q', Semicolon: 'ç', Backslash: '~' })), ''); // Portugal
  assert.equal(classifyLayoutMap(map({ ...US, Backslash: '#' })), ''); // United Kingdom
  assert.equal(classifyLayoutMap(map({ ...US, KeyQ: 'a' })), ''); // French
  assert.equal(classifyLayoutMap(new Map()), '');
});

const server = (layout, source) => async () => ({ layout, source });
const browser = (entries) => async () => map(entries);
const failing = async () => { throw new Error('no'); };

test('detection asks the server, then the browser, then falls back to US', async () => {
  assert.deepEqual(await detectLayout(server('abnt2', 'hyprland'), failing), { layout: 'abnt2', source: 'hyprland' });
  const fromBrowser = { layout: 'us', source: 'browser' };
  assert.deepEqual(await detectLayout(server('', ''), browser(US)), fromBrowser);
  assert.deepEqual(await detectLayout(failing, browser(US)), fromBrowser);
  assert.deepEqual(await detectLayout(server('toString', 'x11'), browser(US)), fromBrowser);
  const fallback = { layout: 'us', source: '' };
  assert.deepEqual(await detectLayout(server('', ''), async () => undefined), fallback); // no API
  assert.deepEqual(await detectLayout(failing, failing), fallback);
  assert.deepEqual(await detectLayout(server('', ''), browser({})), fallback);
});

test('the message says which layout is in effect and why', () => {
  assert.deepEqual(CHOICES, ['auto', 'us', 'us-intl', 'abnt2']);
  assert.equal(layoutMessage('abnt2', null), 'ABNT2 layout, chosen by you.');
  assert.equal(layoutMessage('auto', null), 'Detecting the keyboard layout...');
  assert.equal(layoutMessage('auto', { layout: 'us-intl', source: 'hyprland' }),
    'US International layout, detected by Hyprland.');
  assert.equal(layoutMessage('auto', { layout: 'us', source: 'browser' }), 'US layout, detected by the browser.');
  assert.match(layoutMessage('auto', { layout: 'us', source: '' }), /using US/);
});

test('preferences are kept in cookies that outlive the port', () => {
  assert.equal(readPreference('', 'dpt-layout'), '');
  assert.equal(readPreference('a=1; dpt-layout=abnt2; dpt-hands=off', 'dpt-layout'), 'abnt2');
  assert.equal(readPreference('xdpt-layout=us', 'dpt-layout'), '');
  const cookie = preferenceCookie('dpt-hands', 'off');
  assert.match(cookie, /^dpt-hands=off; /);
  assert.match(cookie, /Max-Age=\d{7,}/); // survives closing the browser
});

test('the keyboard help is one of three, and Always without a valid choice', () => {
  assert.equal(keyboardHelp(''), 'always');
  assert.equal(keyboardHelp('dpt-keyboard=mistake'), 'mistake');
  assert.equal(keyboardHelp('a=1; dpt-keyboard=off'), 'off');
  assert.equal(keyboardHelp('dpt-keyboard=toString'), 'always');
  assert.equal(keyboardHelp('dpt-keyboard=sometimes'), 'always');
});

test('the voice is slower only when the user chose it', () => {
  assert.equal(speechRate(''), 1);
  assert.equal(speechRate('dpt-slower=on'), 0.8);
  assert.equal(speechRate('a=1; dpt-slower=off'), 1);
  assert.equal(speechRate('dpt-slower=fast'), 1);
});

test('a server layout without dead keys keeps that flag', async () => {
  const server = async () => ({ layout: 'abnt2', source: 'hyprland', noDeadKeys: true });
  assert.deepEqual(await detectLayout(server, async () => null), { layout: 'abnt2', source: 'hyprland', noDeadKeys: true });
});
