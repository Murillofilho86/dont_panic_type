import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { FONT_FILES, hasFonts, loadFonts } from '../js/fonts.js';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const listing = (files) => `<pre>\n${files.map((f) => `<a href="${f}">${f}</a>`).join('\n')}\n</pre>`;

test('the style sheet and the fetch script name the same files', () => {
  const css = read('../css/fonts.css');
  const script = read('../../scripts/fetch-fonts.sh');
  for (const file of FONT_FILES) {
    assert.ok(css.includes(`url("../fonts/${file}")`), file);
    assert.ok(script.includes(` ${file}\n`), file);
  }
});

test('all three files are needed', () => {
  assert.ok(hasFonts(listing(['README.txt', ...FONT_FILES])));
  assert.ok(!hasFonts(listing(['README.txt', ...FONT_FILES.slice(1)])));
});

function fakeDocument() {
  const links = [];
  return { links, createElement: () => ({}), head: { append: (node) => links.push(node) } };
}

test('the font rules are loaded only when the files are there', async () => {
  const present = fakeDocument();
  assert.equal(await loadFonts(async () => new Response(listing(FONT_FILES)), present), true);
  assert.deepEqual(present.links, [{ rel: 'stylesheet', href: 'css/fonts.css' }]);

  for (const fetchFn of [
    async () => new Response(listing(['README.txt'])),
    async () => new Response('', { status: 404 }),
    async () => { throw new TypeError('offline'); },
  ]) {
    const document = fakeDocument();
    assert.equal(await loadFonts(fetchFn, document), false);
    assert.equal(document.links.length, 0);
  }
});
