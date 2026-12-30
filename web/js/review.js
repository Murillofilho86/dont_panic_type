// The model of the Review panel and the library (SPEC 4.5). Pure: no DOM, no network.
// An entry is what Review was opened with: a library text, or a new one without an id.
import { kindLabel, preview } from './logic.js';
import { LEVELS } from './passages.js';
import { formatDate, formatDay } from './progress.js';

export const newEntry = () => ({ id: '', kind: 'own', level: '', title: '', body: '', points: '' });

const lineFeeds = (text) => text.replace(/\r\n?/g, '\n');

// A library text as the fields will show it: an input drops line breaks and a
// textarea keeps only "\n". Without this, opening a text could look like an edit.
export const entryOf = (text) => ({
  ...text,
  kind: text.kind || 'own',
  title: lineFeeds(text.title).replaceAll('\n', ''),
  body: lineFeeds(text.body),
  points: lineFeeds(text.points ?? ''),
});

// Only a text of the user can switch between prose and code. Generated ones have a level.
export const isOwn = (entry) => !entry.level;

// draft is what the fields hold: title, body, kind and key points. The kind alone does
// not make a new text worth keeping.
export const isDirty = (entry, { title, body, kind, points = '' }) => (
  title !== entry.title || body !== entry.body || points !== (entry.points ?? '')
  || Boolean(entry.id && kind !== entry.kind));

// The body as it is saved. The first line of code keeps its indentation.
export const tidyBody = ({ kind, body }) => (kind === 'code' ? body.replace(/^\s*\n/, '').trimEnd() : body.trim());

// What Save or Practice must do first: 'create', 'update' or 'none'. Practising
// never adds to the library, and an entry is updated in place, never copied.
export function savePlan(entry, draft, practising) {
  if (!entry.id) return practising ? 'none' : 'create';
  return isDirty(entry, draft) ? 'update' : 'none';
}

// Replaces the text with the same id, or appends it.
export function upsert(texts, text) {
  const index = texts.findIndex((other) => other.id === text.id);
  return index < 0 ? [...texts, text] : texts.with(index, text);
}

// Stands in for the saved entry when the library cannot be read after generating.
export const generatedEntry = ({ id, kind, level, input, context, created, text }) => ({
  id, kind, level, input, context, created, body: text, title: preview(input, 60) || kindLabel(kind),
});

// The interview question that a text answers, or ''.
export const questionOf = ({ kind, input }) => (kind === 'answer' && input ? input : '');

// Kind, level and context, for example "Interview answer · Beginner · HR interview".
export const describe = ({ kind, level, context = '' }) => (
  [kindLabel(kind), LEVELS[level], preview(context, 60)].filter(Boolean).join(' · '));

// Level, context and date, for the library, where the heading already tells the kind.
// Texts saved by older versions have no date.
export const details = ({ level, context = '', created }) => (
  [LEVELS[level], preview(context, 60), created && formatDate(created)].filter(Boolean).join(' · '));

// Says whether a session was of this library text. Sessions of older versions did not
// save which text it was: they match by title, unless older than the text.
export const sessionOf = ({ id, title, created }) => (session) => session.textId === id
  || (!session.stage && session.title === title && !(Date.parse(session.date) < Date.parse(created)));

// The stage of the latest session of a library text, or '' if it has none. sessions: in any order.
export function lastStage(sessions, text) {
  const own = sessions.filter(sessionOf(text));
  const last = own.reduce((best, session) => ((Date.parse(session.date) || 0) >= (Date.parse(best.date) || 0) ? session : best), own[0]);
  return last ? last.stage || 'full' : '';
}

// Says whether a library text was ever practised to the end.
export const practisedBy = (sessions) => (text) => sessions.some(sessionOf(text));

// The library texts that have sessions, the one practised last first, each with its
// sessions. sessions: oldest first. A title used twice also says when its text was made.
export function practisedTexts(texts, sessions) {
  const repeated = (title) => texts.filter((text) => text.title === title).length > 1;
  const latest = (entry) => Date.parse(entry.sessions.at(-1).date) || 0;
  return texts
    .map((text) => ({
      id: text.id,
      label: repeated(text.title) && text.created ? `${text.title} (${formatDay(text.created)})` : text.title,
      sessions: sessions.filter(sessionOf(text)),
    }))
    .filter((entry) => entry.sessions.length > 0)
    .sort((a, b) => latest(b) - latest(a));
}

const GROUPS = {
  answer: 'Interview answers', code: 'Code', topic: 'Topic passages', level: 'Free passages', drill: 'Drills', own: 'Own texts',
};

// The library by kind, without empty groups. The newest text, which is the last one
// saved, comes first in its group.
export function groupTexts(texts) {
  const groups = new Map(Object.keys(GROUPS).map((kind) => [kind, []]));
  for (const text of texts.toReversed()) {
    const kind = text.kind || 'own';
    groups.set(kind, [...(groups.get(kind) ?? []), text]);
  }
  return [...groups].filter(([, members]) => members.length > 0)
    .map(([kind, members]) => ({ kind, title: GROUPS[kind] ?? kindLabel(kind), texts: members }));
}

// One page of items. A page past the end, as after deleting, becomes the last one.
export function pageOf(items, wanted, size) {
  const pages = Math.max(Math.ceil(items.length / size), 1);
  const page = Math.min(wanted, pages - 1);
  const start = page * size;
  const end = Math.min(start + size, items.length);
  return { items: items.slice(start, end), page, pages, range: `${start + 1}-${end} of ${items.length}` };
}

// The page where the item with this id is.
export const pageWith = (items, id, size) => Math.floor(Math.max(items.findIndex((item) => item.id === id), 0) / size);
