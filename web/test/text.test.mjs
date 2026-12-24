import assert from 'node:assert/strict';
import { test } from 'node:test';
import { normalizeCode, normalizeText } from '../js/text.js';

const same = (input) => assert.equal(normalizeText(input), input);

test('quotes, dashes and ellipses become ASCII', () => {
  assert.equal(normalizeText('‘a’ “b” «c» it´s'), "'a' \"b\" \"c\" it's");
  assert.equal(normalizeText('10–20 non‑stop yes—no wait…'), '10-20 non-stop yes - no wait...');
});

test('accents and unsupported characters are removed', () => {
  assert.equal(normalizeText('résumé naïve São Straße ø'), 'resume naive Sao Strasse o');
  assert.equal(normalizeText('a \u{1F600} b​c €5'), 'a bc 5');
  assert.equal(normalizeText('½'), '1/2');
  assert.equal(normalizeText('1½ cups, a ≠ b'), '1 1/2 cups, a != b');
});

test('markdown markers are removed', () => {
  assert.equal(normalizeText('# Title\n\n> quote\n- one\n* two\n\n---\n'), 'Title quote one two');
  assert.equal(normalizeText('**bold** *it* _em_ __strong__ ~~gone~~ `code`'), 'bold it em strong gone code');
  assert.equal(normalizeText('```js\nx = 1;\n```'), 'x = 1;');
  assert.equal(normalizeText('see [the docs](http://x.test) ![logo](a.png)'), 'see the docs logo');
});

test('ordinary punctuation survives', () => {
  same('2 * 3 * 4 = 24');
  same('a_long_name and C# and x > y');
  same('(1) "quoted"; 50% & $3 - done.');
});

test('whitespace collapses and empty results stay empty', () => {
  assert.equal(normalizeText('  one\t\r\n\ntwo  three four '), 'one two three four');
  assert.equal(normalizeText(' \n '), '');
  assert.equal(normalizeText('日本 \u{1F600}'), '');
  assert.equal(normalizeText('***'), '');
});

test('code keeps its symbols, lines and indentation', () => {
  const code = 'def f(*args, **kw):\n    # a_b `c` > 1\n    return [x * 2 for x in args]\n\nprint(f(1))';
  assert.equal(normalizeCode(code), code);
  assert.equal(normalizeCode('- a\n# b\n* c'), '- a\n# b\n* c');
});

test('code is cleaned: tabs, line ends, blank lines, shared indentation, fences and ASCII', () => {
  assert.equal(normalizeCode('func f() {\r\n\tx := 1  \r\n}\r\n'), 'func f() {\n    x := 1\n}');
  assert.equal(normalizeCode('\n\n    if a:\n        b\n\n\n\n    c\n\n'), 'if a:\n    b\n\nc');
  assert.equal(normalizeCode('```go\nx := 1\n```'), 'x := 1');
  assert.equal(normalizeCode('s = \u201caç\u00e3o\u201d # ok \u{1F600}'), 's = "acao" # ok');
  assert.equal(normalizeCode(' \n\t\n'), '');
});
