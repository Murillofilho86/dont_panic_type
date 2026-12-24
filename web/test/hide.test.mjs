import assert from 'node:assert/strict';
import { test } from 'node:test';
import { hide, partWith } from '../js/hide.js';
import { CHECKS, PASSAGES } from '../js/passages.js';

// The text as the screen shows it at the start.
const shown = (text, hidden) => {
  const secret = new Set(hidden.flatMap(({ positions }) => positions));
  return [...text].map((char, i) => (secret.has(i) ? '_' : char)).join('');
};

test('First letters keeps the first letter, the spaces and the punctuation', () => {
  const text = `I don't know "two_sum" (well-known) in 2014.`;
  const hidden = hide(text, 'letters');
  assert.equal(shown(text, hidden), `I d__'_ k___ "t___s__" (w___-k____) i_ 2___.`);
  assert.deepEqual(hidden.map(({ word }) => word), ["don't", 'know', 'two', 'sum', 'well', 'known', 'in', '2014']);
  assert.deepEqual(hide('I a 7 -', 'letters'), [], 'one letter leaves nothing to hide');
});

test('Gaps hides about one long word in five, never two in a row', () => {
  for (const text of [...Object.values(PASSAGES).flat().map(({ body }) => body), ...Object.values(CHECKS)]) {
    const words = text.match(/[A-Za-z0-9]+(?:'[A-Za-z0-9]+)*/g);
    for (let draw = 0; draw < 50; draw += 1) {
      const hidden = hide(text, 'gaps');
      assert.equal(hidden.length, Math.round(words.length / 5));
      hidden.forEach(({ word, start, end }, i) => {
        assert.ok(word.replace(/[^a-z]/gi, '').length >= 4, word);
        assert.equal(text.slice(start, end), word);
        const between = i > 0 && text.slice(hidden[i - 1].end, start);
        assert.ok(i === 0 || /[A-Za-z0-9]/.test(between), `two in a row before ${word}`);
      });
    }
  }
});

test('Gaps hides whole words, another set each time, and at least one if it can', () => {
  const text = 'Some words here, then more words there.';
  const first = hide(text, 'gaps', () => 0);
  const last = hide(text, 'gaps', () => 0.999);
  assert.equal(shown(text, first), '____ words here, then more words there.');
  assert.equal(shown(text, last), 'Some words here, then more words _____.');
  assert.equal(hide('It is so.', 'gaps').length, 0, 'only short words');
  assert.equal(hide("I don't.", 'gaps').length, 1);
  assert.deepEqual(hide(text, 'full'), []);
});

test('a part has the sentences of the words, and hides only those words', () => {
  const text = 'Go is fast (really fast!). It has 3.5 rules. "Why?" Ask Ann. The end';
  const hidden = hide(text, 'letters');
  const pick = (...words) => hidden.filter(({ word }) => words.includes(word));
  const part = partWith(text, pick('really', 'Why', 'end'), false);
  assert.equal(part.text, 'Go is fast (really fast!). "Why?" The end');
  assert.equal(shown(part.text, part.hidden), 'Go is fast (r_____ fast!). "W__?" The e__');
  assert.equal(partWith(text, pick('rules'), false).text, 'It has 3.5 rules.');
  // A part can be repeated again.
  const again = partWith(part.text, part.hidden.slice(-1), false);
  assert.equal(shown(again.text, again.hidden), 'The e__');
});

test('a part of code has its lines, with their indentation', () => {
  const text = 'def f(nums):\n    seen = {}\n\n    for num in nums:\n        return num';
  const missed = hide(text, 'letters').filter(({ word }) => ['seen', 'return'].includes(word));
  const part = partWith(text, missed, true);
  assert.equal(part.text, '    seen = {}\n        return num');
  assert.equal(shown(part.text, part.hidden), '    s___ = {}\n        r_____ num');
});
