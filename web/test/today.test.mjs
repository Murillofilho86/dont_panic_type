import assert from 'node:assert/strict';
import { test } from 'node:test';
import { checksDue, countdown, dateNote, dayText, itemDetails, nothingDue, planText, reviewText } from '../js/today.js';

test('a date is that day in every zone', () => {
  const zone = process.env.TZ;
  try {
    for (const tz of ['America/Sao_Paulo', 'Pacific/Kiritimati', 'UTC']) {
      process.env.TZ = tz;
      assert.equal(dayText('2026-12-24'), 'Dec 24', tz);
    }
  } finally {
    if (zone === undefined) delete process.env.TZ;
    else process.env.TZ = zone;
  }
});

test('the days left, and the note of the last week', () => {
  assert.equal(countdown(null), '');
  assert.equal(countdown(12), '12 days until the interview.');
  assert.equal(countdown(1), 'The interview is tomorrow.');
  assert.equal(countdown(0), 'The interview is today.');
  assert.match(countdown(-1), /has passed/);
  assert.equal(dateNote(7), '');
  assert.match(dateNote(6), /15 minutes a day/);
  assert.match(dateNote(0), /15 minutes a day/);
  assert.match(dateNote(-1), /has passed/);
  assert.match(dateNote(null), /With a date/);
});

test('planned texts are described', () => {
  assert.equal(itemDetails({ stage: 'full', late: 0 }), 'Full text');
  assert.equal(itemDetails({ stage: 'letters', late: 1 }), 'First letters · 1 day late');
  assert.equal(itemDetails({ stage: 'gaps', late: 3 }), 'Gaps · 3 days late');
  const later = [{ id: 'b', stage: 'gaps', next: '2026-12-26' }, { id: 'c', stage: 'letters', next: '' }];
  const report = { daysLeft: 3, due: [{ id: 'a', stage: 'full' }], later };
  assert.equal(planText('a', report), 'Plan: Full text, due today');
  assert.equal(planText('b', report), 'Plan: Gaps, on Dec 26');
  assert.equal(planText('c', report), 'Plan: done');
  assert.equal(planText('c', { ...report, daysLeft: -1 }), 'In the plan');
  assert.equal(planText('z', report), '');
  assert.equal(nothingDue(later), 'Nothing is due. The next review is on Dec 26.');
  assert.equal(nothingDue([later[1]]), 'Nothing is due.');
  assert.equal(nothingDue([]), '');

  assert.equal(reviewText('passed', 'a', report), 'Review passed. It is due again today.');
  assert.equal(reviewText('passed', 'b', report), 'Review passed. It returns on Dec 26.');
  assert.equal(reviewText('passed', 'c', report), 'Review passed. That was its last review.');
  assert.equal(reviewText('failed', 'b', report, 'gaps'), 'Not passed: a review needs 80% of the hidden words. It returns on Dec 26.');
  assert.equal(reviewText('failed', 'b', report, 'question'), 'Not passed: a review needs 80% of the key points. It returns on Dec 26.');
  assert.equal(itemDetails({ stage: 'question', late: 0 }), 'Question only');
});

test('a weekly check is due for the levels checked before', () => {
  const now = new Date(2026, 11, 24, 12);
  const check = (level, day) => ({ kind: 'check', level, date: new Date(2026, 11, day, 9).toISOString() });
  assert.deepEqual(checksDue([], now), [], 'never checked');
  assert.deepEqual(checksDue([check('advanced', 17), check('beginner', 10), check('intermediate', 18)], now), ['beginner', 'advanced']);
});
