// The drill built on the page, without an LLM (SPEC 4.5). Pure: no DOM, no network.
import { PASSAGES } from './passages.js';
import { normalizeText } from './text.js';
import { WORDS } from './words.js';

const WORD_COUNT = 20;
const SENTENCE_COUNT = 2;

// The two keys missed most and the slowest one besides them, from /api/stats.
// Space is left out: every drill has it.
export function drillTargets({ weakKeys, slowKeys }) {
  const usable = (keys) => keys.map(({ name }) => name).filter((name) => /^[!-~]$/.test(name));
  const missed = usable(weakKeys).slice(0, 2);
  const slow = usable(slowKeys).find((name) => !missed.includes(name));
  return slow ? [...missed, slow] : missed;
}

function shuffle(items, random) {
  const out = [...items];
  for (let i = out.length - 1; i > 0; i -= 1) {
    const j = Math.floor(random() * (i + 1));
    [out[i], out[j]] = [out[j], out[i]];
  }
  return out;
}

// The word as it trains a key, or null. A capital is practised at the start of a
// word. No word has a digit or punctuation: those are trained in the sentences.
function fit(word, key) {
  if (/[A-Z]/.test(key)) return word.startsWith(key.toLowerCase()) ? key + word.slice(1) : null;
  return word.includes(key) ? word : null;
}

// About 20 words that contain the keys, the same share for each, in mixed order.
export function drillWords(targets, random = Math.random) {
  const pools = targets.map((key) => shuffle(WORDS.map((word) => fit(word, key)).filter(Boolean), random));
  const chosen = new Set();
  while (chosen.size < WORD_COUNT && pools.some((pool) => pool.length)) {
    for (const pool of pools) if (pool.length && chosen.size < WORD_COUNT) chosen.add(pool.pop());
  }
  return shuffle([...chosen], random);
}

// The two sentences that use the keys most. A tie goes to the one that comes first.
export function drillSentences(targets, texts) {
  const sentences = new Set(texts.flatMap((body) => normalizeText(body).split(/(?<=[.!?]["')]?) /)));
  const uses = (sentence) => [...sentence].filter((char) => targets.includes(char)).length;
  return [...sentences].map((sentence) => [sentence, uses(sentence)]).filter(([, count]) => count > 0)
    .sort((a, b) => b[1] - a[1]).slice(0, SENTENCE_COUNT).map(([sentence]) => sentence);
}

// The drill as a text to practise, or null if no key stands out yet. library: the
// saved texts, whose sentences come before those of the built-in passages.
export function drillItem(stats, library, random = Math.random) {
  const targets = drillTargets(stats);
  if (targets.length === 0) return null;
  const texts = [...library.filter(({ kind }) => kind !== 'code'), ...Object.values(PASSAGES).flat()].map(({ body }) => body);
  const words = drillWords(targets, random);
  // The period sets the words apart from the sentences.
  const body = [words.length > 0 ? `${words.join(' ')}.` : '', ...drillSentences(targets, texts)].filter(Boolean).join(' ');
  return body ? { kind: 'drill', title: `Drill: ${targets.join(' ')}`, body, targets: targets.join(' ') } : null;
}

// The keys that a drill trains, separated by spaces; '' for any other text. A drill
// of the LLM has them in its input, which holds words if no key was known.
export const targetsOf = ({ kind, targets, input = '' }) => (
  kind === 'drill' ? targets ?? input.split(' ').filter((name) => name.length === 1).join(' ') : '');
