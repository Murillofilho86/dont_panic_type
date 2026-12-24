// The model of the Review panel and the library (SPEC 4.5). Pure: no DOM, no network.
// An entry is what Review was opened with: a library text, or a new one without an id.
import { kindLabel, preview } from './logic.js';
import { LEVELS } from './passages.js';

export const newEntry = () => ({ id: '', kind: 'own', level: '', title: '', body: '' });

const lineFeeds = (text) => text.replace(/\r\n?/g, '\n');

// A library text as the fields will show it: an input drops line breaks and a
// textarea keeps only "\n". Without this, opening a text could look like an edit.
export const entryOf = (text) => ({
  ...text,
  title: lineFeeds(text.title).replaceAll('\n', ''),
  body: lineFeeds(text.body),
});

export const isDirty = (entry, title, body) => title !== entry.title || body !== entry.body;

// What Save or Practice must do first: 'create', 'update' or 'none'. Practising
// never adds to the library, and an entry is updated in place, never copied.
export function savePlan(entry, title, body, practising) {
  if (!entry.id) return practising ? 'none' : 'create';
  return isDirty(entry, title, body) ? 'update' : 'none';
}

// Replaces the text with the same id, or appends it.
export function upsert(texts, text) {
  const index = texts.findIndex((other) => other.id === text.id);
  return index < 0 ? [...texts, text] : texts.with(index, text);
}

// Stands in for the saved entry when the library cannot be read after generating.
export const generatedEntry = ({ id, kind, level, input, context, text }) => ({
  id, kind, level, input, context, body: text, title: preview(input, 60) || kindLabel(kind),
});

// The interview question that a text answers, or ''.
export const questionOf = ({ kind, input }) => (kind === 'answer' && input ? input : '');

// Kind, level and context, for example "Interview answer · Beginner · HR interview".
export const describe = ({ kind, level, context = '' }) => (
  [kindLabel(kind), LEVELS[level], preview(context, 60)].filter(Boolean).join(' · '));
