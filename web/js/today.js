// What the Today panel, the library and a result say about the plan (SPEC 3.6 and
// 4.5). The rule itself is in internal/plan. Pure: no DOM.
import { isFree } from './free.js';
import { LEVELS } from './passages.js';
import { STAGES, checksOf, formatDay, nextCheck } from './progress.js';

// A date without a time, such as "2026-12-24", as that day here.
export const dayText = (date) => formatDay(`${date}T00:00`);

const plural = (n, word) => `${n} ${word}${n === 1 ? '' : 's'}`;

// daysLeft: of /api/today, null without a date.
export function countdown(daysLeft) {
  if (daysLeft === null) return '';
  if (daysLeft < 0) return 'The interview date has passed. Set the date of the next one in the Interview panel.';
  if (daysLeft === 0) return 'The interview is today.';
  return daysLeft === 1 ? 'The interview is tomorrow.' : `${daysLeft} days until the interview.`;
}

// The note under the date field.
export function dateNote(daysLeft) {
  if (daysLeft === null) return 'With a date, reviews are spread over the days left.';
  if (daysLeft < 0) return 'That date has passed. Set the date of your next interview.';
  return daysLeft < 7
    ? 'Less than a week left, so reviews will be close together. One or two sessions of 15 minutes a day work well.'
    : '';
}

export const itemDetails = ({ stage, late }) => (
  [STAGES[stage], late > 0 && `${plural(late, 'day')} late`].filter(Boolean).join(' · '));

// With nothing due: when the next review is. later: the soonest first.
export function nothingDue(later) {
  if (later.length === 0) return '';
  if (later[0].next) return `Nothing is due. The next review is on ${dayText(later[0].next)}.`;
  return 'Nothing is due.';
}

// What the library says about a planned text. report: the answer of /api/today.
export function planText(id, report) {
  const due = report.due.find((item) => item.id === id);
  if (due) return `Plan: ${STAGES[due.stage]}, due today`;
  const later = report.later.find((item) => item.id === id);
  if (!later) return '';
  if (later.next) return `Plan: ${STAGES[later.stage]}, on ${dayText(later.next)}`;
  // Nothing is scheduled: the plan of the text ended, or the interview has passed.
  return report.daysLeft < 0 ? 'In the plan' : 'Plan: done';
}

// What a result says after a review. review: "passed" or "failed", of POST /api/sessions.
export function reviewText(review, id, report, stage) {
  const needed = isFree(stage) ? 'key points' : 'hidden words';
  const outcome = review === 'passed' ? 'Review passed.' : `Not passed: a review needs 80% of the ${needed}.`;
  if (report.due.some((item) => item.id === id)) return `${outcome} It is due again today.`;
  const later = report.later.find((item) => item.id === id);
  if (!later) return outcome;
  return `${outcome} ${later.next ? `It returns on ${dayText(later.next)}.` : 'That was its last review.'}`;
}

// The levels whose weekly check is due: those checked before, seven days ago or more.
export const checksDue = (sessions, now) => Object.keys(LEVELS).filter((level) => (
  checksOf(sessions).some((session) => session.level === level) && !nextCheck(sessions, level, now)));
