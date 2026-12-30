// The words typed before a text as a warm-up (SPEC 4.5). Pure: no DOM, no network.
import { sessionOf } from './review.js';

export const WARMUP_WORDS = 5;

// The words of a text that can be warmed up, in lower case and in the order they come:
// four letters or more, without digits or punctuation, each once.
export function wordsOf(body) {
  const words = body.split(/\s+/)
    .map((word) => word.replace(/^["'([{]+|["')\]}.,;:!?]+$/g, '').toLowerCase())
    .filter((word) => /^[a-z]{4,}$/.test(word));
  return [...new Set(words)];
}

// Up to five words of a text, the hardest first: those missed in earlier sessions of this
// text (if it is in the library), then its words among the weak words of the user, then those with a key that the
// drill trains. sessions: all of them. targets: the keys of drillTargets().
export function warmupWords(item, body, { weakWords }, sessions, targets) {
  const words = wordsOf(body);
  const missed = new Map();
  // Only a library text has sessions of its own: the title of a passage is shared.
  for (const session of item.id ? sessions.filter(sessionOf(item)) : []) {
    for (const [word, count] of Object.entries(session.words ?? {})) missed.set(word, (missed.get(word) ?? 0) + count);
  }
  const hits = (word) => [...word].filter((char) => targets.some((key) => key.toLowerCase() === char)).length;
  const order = [
    words.filter((word) => missed.has(word)).sort((a, b) => missed.get(b) - missed.get(a)),
    weakWords.map(({ name }) => name).filter((name) => words.includes(name)),
    words.filter((word) => hits(word) > 0).sort((a, b) => hits(b) - hits(a)),
  ];
  return [...new Set(order.flat())].slice(0, WARMUP_WORDS);
}

// What is typed: the words, then the same words in the opposite order.
export const warmupText = (words) => [...words, ...words.toReversed()].join(' ');

// Whether a text is warmed up: a full prose text of the library, a built-in passage or
// an own text, never a drill, a weekly check or a part of a text.
export const warmable = ({ stage, code, kind, whole }) => stage === 'full' && !code && whole
  && kind !== 'check' && kind !== 'drill';
