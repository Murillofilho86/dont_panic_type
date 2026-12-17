// Static checks on the page, because the DOM code itself has no DOM to run in here.
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

const read = (path) => readFileSync(new URL(`../${path}`, import.meta.url), 'utf8');
const html = read('index.html');
const scripts = readdirSync(new URL('../js/', import.meta.url)).map((name) => read(`js/${name}`));
const styles = read('css/style.css');

test('every element id used by the scripts exists', () => {
  const ids = scripts.flatMap((source) => [...source.matchAll(/byId\('([^']+)'\)/g)].map((m) => m[1]));
  assert.ok(ids.length > 0);
  for (const id of ids) assert.match(html, new RegExp(`id="${id}"`), id);
});

test('the page respects the CSP and makes no external requests', () => {
  assert.doesNotMatch(html, /<script(?![^>]*\bsrc=)/);
  assert.doesNotMatch(html, /\son\w+=/);
  for (const source of [html, styles, ...scripts]) assert.doesNotMatch(source, /https?:\/\//);
});

test('user text is never inserted as HTML', () => {
  for (const source of scripts) assert.doesNotMatch(source, /innerHTML|outerHTML|insertAdjacentHTML/);
});

test('ligatures are off, so the text shows the characters to type', () => {
  assert.match(styles, /\*, \*::before, \*::after \{ font-variant-ligatures: none; \}/);
});
