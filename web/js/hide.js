// What a recall stage hides (SPEC 3.5). Pure: no DOM.

// A hidden word: { word, start, end, positions }, where positions are the characters
// that are hidden. Punctuation never is.
const cover = (text, { index, 0: word }, from = index) => {
  const positions = [];
  for (let i = from; i < index + word.length; i += 1) if (/[A-Za-z0-9]/.test(text[i])) positions.push(i);
  return { word, start: index, end: index + word.length, positions };
};

const isLong = (word) => word.replace(/[^A-Za-z]/g, '').length >= 4;

// Returns the hidden words of a text, in order. A text may have none.
export function hide(text, stage, random = Math.random) {
  const words = [...text.matchAll(/[A-Za-z0-9]+(?:'[A-Za-z0-9]+)*/g)];
  if (stage === 'letters') {
    return words.map((word) => cover(text, word, word.index + 1)).filter(({ positions }) => positions.length > 0);
  }
  if (stage !== 'gaps') return [];
  // About one word in five, never two in a row.
  const wanted = Math.max(Math.round(words.length / 5), 1);
  const candidates = words.map((_, i) => i).filter((i) => isLong(words[i][0]));
  const chosen = new Set();
  while (chosen.size < wanted && candidates.length > 0) {
    const [i] = candidates.splice(Math.floor(random() * candidates.length), 1);
    if (!chosen.has(i - 1) && !chosen.has(i + 1)) chosen.add(i);
  }
  return words.filter((_, i) => chosen.has(i)).map((word) => cover(text, word));
}

// The sentences that hold the given hidden words, or the lines if it is code, as a new
// text with those words at their new places.
export function partWith(text, hidden, code) {
  const pieces = text.matchAll(code ? /.+/g : /\S.*?(?:[.!?]+["')\]]*(?=\s|$)|$)/g);
  let part = '';
  const words = [];
  for (const { index, 0: piece } of pieces) {
    const inside = hidden.filter(({ start }) => start >= index && start < index + piece.length);
    if (inside.length === 0) continue;
    if (part) part += code ? '\n' : ' ';
    const shift = part.length - index;
    part += piece;
    words.push(...inside.map(({ word, start, end, positions }) => (
      { word, start: start + shift, end: end + shift, positions: positions.map((i) => i + shift) })));
  }
  return { text: part, hidden: words };
}
