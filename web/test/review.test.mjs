import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  describe, details, entryOf, generatedEntry, groupTexts, isDirty, isOwn, newEntry, pageOf, pageWith, questionOf, savePlan, tidyBody,
  upsert, lastStage, practisedBy, practisedTexts,
} from '../js/review.js';

const saved = { id: '1', kind: 'topic', level: 'beginner', input: 'Bees', title: 'Bees', body: 'Bees fly.' };
const draft = (title, body, kind = 'own') => ({ title, body, kind });

test('an opened text is clean until it is edited', () => {
  const entry = entryOf({ ...saved, title: 'Two\r\nlines', body: 'a\r\nb\rc' });
  assert.equal(entry.title, 'Twolines'); // what an input shows
  assert.equal(entry.body, 'a\nb\nc'); // what a textarea holds
  assert.equal(entry.id, '1');
  assert.equal(isDirty(entry, draft('Twolines', 'a\nb\nc', 'topic')), false);
  assert.equal(isDirty(entry, draft('Twolines', 'a\nb', 'topic')), true);
  assert.equal(isDirty(entry, draft('Other', 'a\nb\nc', 'topic')), true);
  assert.equal(isDirty(newEntry(), draft('', '')), false);
  assert.equal(isDirty(newEntry(), draft('', 'x')), true);
});

test('saving creates a new text once and then updates the same entry', () => {
  assert.equal(savePlan(newEntry(), draft('T', 'B'), false), 'create');
  assert.equal(savePlan(saved, draft('Bees', 'Bees fly high.', 'topic'), false), 'update');
  assert.equal(savePlan(saved, draft('Bees', 'Bees fly.', 'topic'), false), 'none');
});

test('practising updates an edited entry and never adds one', () => {
  assert.equal(savePlan(newEntry(), draft('T', 'B'), true), 'none');
  assert.equal(savePlan(saved, draft('Bees!', 'Bees fly.', 'topic'), true), 'update');
  assert.equal(savePlan(saved, draft('Bees', 'Bees fly.', 'topic'), true), 'none');
});

test('upsert replaces by id and never copies', () => {
  const list = [saved, { id: '2', title: 'x' }];
  const next = upsert(list, { ...saved, title: 'New' });
  assert.deepEqual(next.map((t) => t.title), ['New', 'x']);
  assert.equal(list[0].title, 'Bees'); // not changed in place
  assert.equal(upsert(list, { id: '3' }).length, 3);
});

test('a generated text has a title even without the library', () => {
  assert.deepEqual(generatedEntry({ id: '9', kind: 'topic', level: 'beginner', input: 'Bees', context: 'Zoo', created: 'now', text: 'Body' }),
    { id: '9', kind: 'topic', level: 'beginner', input: 'Bees', context: 'Zoo', created: 'now', title: 'Bees', body: 'Body' });
  assert.equal(generatedEntry({ id: '9', kind: 'level', level: 'advanced', input: '', text: 'B' }).title, 'Free passage');
});

test('only an interview answer has a question', () => {
  assert.equal(questionOf({ kind: 'answer', input: 'Why Go?' }), 'Why Go?');
  assert.equal(questionOf({ kind: 'answer' }), '');
  assert.equal(questionOf(saved), ''); // its input is a topic
  assert.equal(questionOf({ title: 'Built-in', body: 'B' }), '');
});

test('describe shows kind, level and context', () => {
  assert.equal(describe({ kind: 'answer', level: 'beginner', context: 'HR interview' }), 'Interview answer · Beginner · HR interview');
  assert.ok(describe({ kind: 'level', level: 'beginner', context: 'long '.repeat(50) }).length < 100);
  assert.equal(describe(saved), 'Topic passage · Beginner');
  assert.equal(describe({ kind: 'own', level: '' }), 'Own text');
  assert.equal(describe({ kind: 'own' }), 'Own text');
});

test('the library is grouped by kind, newest first, without empty groups', () => {
  const text = (id, kind) => ({ id, kind });
  const texts = [text('1', 'own'), text('2', 'answer'), text('3', 'code'), text('4', 'answer'), text('5', 'odd'), text('6', '')];
  assert.deepEqual(groupTexts(texts).map((g) => [g.title, g.texts.map((t) => t.id).join()]), [
    ['Interview answers', '4,2'], ['Code', '3'], ['Own texts', '6,1'], ['odd', '5'],
  ]);
  assert.equal(texts[0].id, '1', 'the list is not changed');
  assert.deepEqual(groupTexts([]), []);
});

test('details show level, context and date, as far as they are known', () => {
  assert.match(details({ level: 'beginner', context: 'HR interview', created: '2026-03-04T12:00:00Z' }),
    /^Beginner · HR interview · Mar 4, 2026, /);
  assert.equal(details({ level: 'beginner' }), 'Beginner');
  assert.equal(details({}), '');
});

test('an own text can switch between prose and code, a generated one cannot', () => {
  const own = entryOf({ id: '1', kind: '', title: 'T', body: 'B' }); // as in old files
  assert.equal(own.kind, 'own');
  assert.ok(isOwn(own) && isOwn(newEntry()) && !isOwn(saved));
  assert.equal(savePlan(own, draft('T', 'B', 'code'), true), 'update');
  assert.equal(savePlan(own, draft('T', 'B', 'own'), true), 'none');
  assert.equal(isDirty(newEntry(), draft('', '', 'code')), false, 'an empty text is not worth keeping');
});

test('code is saved with the indentation of its first line', () => {
  assert.equal(tidyBody({ kind: 'code', body: '\n  \n    if a:\n        b\n  \n' }), '    if a:\n        b');
  assert.equal(tidyBody({ kind: 'code', body: '  a' }), '  a');
  assert.equal(tidyBody({ kind: 'own', body: '\n  Some text. \n' }), 'Some text.');
});

test('texts are shown in pages, and a page past the end becomes the last one', () => {
  const items = Array.from({ length: 23 }, (_, i) => ({ id: String(i) }));
  const first = pageOf(items, 0, 10);
  assert.deepEqual([first.items.length, first.pages, first.range], [10, 3, '1-10 of 23']);
  const last = pageOf(items, 9, 10);
  assert.deepEqual([last.items[0].id, last.page, last.range], ['20', 2, '21-23 of 23']);
  assert.equal(pageOf(items, 0, 50).pages, 1);
  assert.equal(pageOf(items.slice(0, 20), 2, 10).page, 1);
  assert.deepEqual(pageOf([], 0, 10).items, []);
  assert.equal(pageWith(items, '9', 10), 0);
  assert.equal(pageWith(items, '10', 10), 1);
  assert.equal(pageWith(items, 'gone', 10), 0);
});

test('a text is practised once a session of it is saved', () => {
  const text = { id: 't1', title: 'Why here?', created: '2026-03-02T10:00:00-03:00' };
  const session = (date, more) => ({ date, title: 'Why here?', ...more });
  const practised = (...sessions) => practisedBy(sessions)(text);
  assert.equal(practised(), false);
  assert.equal(practised(session('2026-03-03T10:00:00Z', { textId: 't1', stage: 'gaps', title: 'Old name' })), true);
  assert.equal(practised(session('2026-03-03T10:00:00Z', { textId: 't2', stage: 'full' })), false, 'another text');
  assert.equal(practised(session('2026-03-03T10:00:00Z')), true, 'an older version saved only the title');
  assert.equal(practised(session('2026-03-02T12:00:00Z')), false, 'before the text existed');
  assert.equal(practisedBy([session('2020-01-01T10:00:00Z')])({ id: 't3', title: 'Why here?' }), true, 'a text without a date');
});

test('the texts with sessions come with them, the last practised first', () => {
  const texts = [
    { id: 'a', title: 'Why?', created: '2026-03-01T10:00:00Z' }, { id: 'b', title: 'Why?', created: '2026-03-02T10:00:00Z' },
    { id: 'c', title: 'Bees' }, { id: 'd', title: 'Never' },
  ];
  const session = (day, textId) => ({ date: `2026-03-0${day}T12:00:00Z`, textId, stage: 'full' });
  const sessions = [session(3, 'a'), session(4, 'c'), session(5, 'b'), session(6, 'a')];
  const got = practisedTexts(texts, sessions);
  assert.deepEqual(got.map(({ id, label }) => [id, label]), [['a', 'Why? (Mar 1)'], ['b', 'Why? (Mar 2)'], ['c', 'Bees']]);
  assert.deepEqual(got[0].sessions, [sessions[0], sessions[3]]);
});

test('a text reopens at the stage of its last session', () => {
  const text = { id: 't1', title: 'Why here?', created: '2026-03-02T10:00:00-03:00' };
  const of = (date, more) => ({ date, title: 'Why here?', ...more });
  assert.equal(lastStage([], text), '');
  assert.equal(lastStage([of('2026-03-03T10:00:00Z', { textId: 't2', stage: 'gaps' })], text), '', 'another text');
  const sessions = [
    of('2026-03-05T10:00:00Z', { textId: 't1', stage: 'letters' }),
    of('2026-03-04T10:00:00Z', { textId: 't1', stage: 'gaps' }), // not the last, though it comes later in the list
    of('2026-03-06T10:00:00Z', { title: 'Why here? (part)', stage: 'points' }), // a repeated part is no text of the library
  ];
  assert.equal(lastStage(sessions, text), 'letters');
  assert.equal(lastStage([of('2026-03-03T10:00:00Z')], text), 'full', 'an older version saved no stage');
});
