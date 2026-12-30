// The goal of a full text and the predictions before a recall (SPEC 4.5). Pure: no DOM.
import { floor1, round1 } from './engine.js';
import { byDate, counted } from './progress.js';

const LAST = 5; // counted sessions that the goal comes from
const NEEDED = 3; // a level has no goal before it has these
const ACCURATE = 96; // below this, accuracy comes before speed

// The goal of a full text, from the sessions saved so far: {goalAccuracy}, {goalWpm}
// or null. item: what is about to be typed. help: the keyboard help it will be typed with;
// only sessions typed with the same help compare (SPEC 4.5).
export function goalFor(sessions, { kind, level }, help = 'always') {
  const scope = kind === 'code' ? 'code' : level;
  if (!scope || kind === 'drill' || kind === 'check') return null;
  const last = byDate(counted(sessions, scope, help)).slice(-LAST);
  if (last.length < NEEDED) return null;
  const mean = (key) => last.reduce((sum, session) => sum + session[key], 0) / last.length;
  const accuracy = mean('accuracy');
  return accuracy < ACCURATE ? { goalAccuracy: floor1(accuracy + 1) } : { goalWpm: Math.round(mean('wpm')) + 2 };
}

export const goalText = ({ goalAccuracy, goalWpm }) => (goalWpm
  ? `Goal: ${goalWpm} WPM, keeping ${ACCURATE}% accuracy` : `Goal: ${goalAccuracy}% accuracy`);

// What the result says about the goal. session: the one that was just typed.
export function goalResult({ goalAccuracy, goalWpm }, { wpm, accuracy }) {
  if (goalWpm && accuracy < ACCURATE) return `Goal missed: ${accuracy}% accuracy is under ${ACCURATE}%.`;
  const goal = goalWpm ?? goalAccuracy;
  const got = goalWpm ? Math.round(wpm) : accuracy;
  const by = round1(got - goal);
  const unit = goalWpm ? 'WPM' : `point${Math.abs(by) === 1 ? '' : 's'}`;
  const shown = goalWpm ? `${got} WPM, goal ${goal}` : `${got}% accuracy, goal ${goal}%`;
  if (by === 0) return `Goal reached: ${shown}.`;
  return `Goal ${by > 0 ? 'reached' : 'missed'} by ${Math.abs(by)} ${unit}: ${shown}.`;
}

// How far off the last ten predictions were, as a share of what was asked; '' if
// there is none.
export function predictionText(sessions) {
  const last = byDate(sessions.filter(({ predicted, asked }) => predicted !== undefined && asked > 0)).slice(-10);
  if (last.length === 0) return '';
  const gap = Math.round((100 / last.length)
    * last.reduce((sum, { predicted, recalled = 0, asked }) => sum + (predicted - recalled) / asked, 0));
  const from = last.length === 1 ? 'your last prediction' : `your last ${last.length} predictions`;
  if (gap === 0) return `You expect as much as you remember, from ${from}.`;
  return `You expect ${Math.abs(gap)}% ${gap > 0 ? 'more' : 'less'} than you remember, from ${from}.`;
}
