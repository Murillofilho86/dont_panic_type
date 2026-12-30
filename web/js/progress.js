// Numbers and geometry of the Progress screen (SPEC 4.5). Pure: no DOM.
import { formatTime, keyLabel, round1 } from './engine.js';
import { isFree } from './free.js';
import { LAYOUT_NAMES } from './layouts.js';
import { LEVELS } from './passages.js';

export const RECENT = 30;

// A copy, oldest first.
export const byDate = (sessions) => [...sessions].sort((a, b) => (Date.parse(a.date) || 0) - (Date.parse(b.date) || 0));

// Counted sessions are the ones that can be compared: full texts that are not drills.
// internal/stats has the same rule.
const isCounted = ({ kind, stage }) => kind !== 'drill' && (!stage || stage === 'full');

// The help the on-screen keyboard gave while a session was typed. Older sessions have none saved.
export const helpOf = ({ keyboard }) => keyboard || 'always';

// The counted sessions of a scope: a level of prose, 'code', or '' for all prose. With help,
// only those typed with that keyboard help; without it, every one (see keyboardNote).
export const counted = (sessions, scope, help = '') => sessions.filter((session) => isCounted(session)
  && (session.kind === 'code' ? scope === 'code' : scope === '' || session.level === scope)
  && (!help || helpOf(session) === help));

export const isFull = ({ stage }) => !stage || stage === 'full';

// The scope of the latest counted session. sessions: oldest first.
export function latestScope(sessions) {
  const last = sessions.findLast(isCounted);
  if (last?.kind === 'code') return 'code';
  return Object.hasOwn(LEVELS, last?.level ?? '') ? last.level : '';
}

// The weekly checks, newest first.
export const checksOf = (sessions) => byDate(sessions).reverse().filter((session) => session.kind === 'check');

// The day when a level can be checked again, or null if it can be now. It is the same
// weekday, from midnight, so a check does not move to a later hour every week.
export function nextCheck(sessions, level, now) {
  const last = checksOf(sessions).find((session) => session.level === level);
  if (!last) return null;
  const next = new Date(last.date);
  next.setDate(next.getDate() + 7);
  next.setHours(0, 0, 0, 0);
  return next > now ? next : null;
}

// What Progress says when sessions of another keyboard help are left out of the numbers, or ''.
// sessions: all of them. help: the current one. The weekly checks follow the same rule.
export function keyboardNote(sessions, scope, help, helps) {
  const plural = (n, noun) => `${n} ${noun}${n === 1 ? '' : 's'}`;
  const others = counted(sessions, scope).length - counted(sessions, scope, help).length;
  const checks = checksOf(sessions).filter((session) => helpOf(session) !== help).length;
  if (others === 0 && checks === 0) return '';
  const parts = [];
  if (others > 0) parts.push(`${plural(others, 'counted session')} typed with other keyboard help ${others === 1 ? 'is' : 'are'} left out, so the averages, the chart and the trend start again`);
  if (checks > 0) parts.push(`${plural(checks, 'weekly check')} typed with other keyboard help ${checks === 1 ? 'is' : 'are'} not listed`);
  return `Keyboard: ${helps[help]}. ${parts.join('; ')}.`;
}

export const errorsText = (name, count) => `${name}: ${count} ${count === 1 ? 'error' : 'errors'}`;

// The lines of weakKeys and slowKeys of /api/stats. average: over all keys, in milliseconds.
export const weakKeyText = ({ name, typed, missed }) => (
  `${keyLabel(name)}: missed ${Math.round((missed / typed) * 100) || '<1'}% (${missed} of ${typed})`);
export const slowKeyText = ({ name, ms }, average) => `${keyLabel(name)}: ${ms} ms, your average is ${average} ms`;

function format(date, options) {
  const time = new Date(date);
  return Number.isNaN(time.getTime()) ? '-' : time.toLocaleString('en-US', options);
}

export const formatDay = (date) => format(date, { month: 'short', day: 'numeric' });
export const formatDate = (date) => format(date, { dateStyle: 'medium', timeStyle: 'short' });

// A total, such as "3 h 20 min". formatTime is for a single session.
export function formatDuration(seconds) {
  if (seconds < 60) return `${Math.floor(seconds)} s`;
  const minutes = Math.round(seconds / 60);
  return minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`;
}

// trend is that of /api/stats: null under all levels, and until both weeks have a session.
export function trendText(trend) {
  if (!trend) return '';
  const signed = (n) => (n > 0 ? `+${n}` : String(n));
  return `Change in the last 7 days, against the 7 days before: ${signed(trend.wpm)} WPM, `
    + `${signed(trend.accuracy)} accuracy points.`;
}

export const STAGES = {
  full: 'Full text', gaps: 'Gaps', letters: 'First letters', points: 'Key points', question: 'Question only',
};

function stageText({ stage, asked, recalled = 0, spoken, natural }) {
  const recall = asked ? `: ${recalled} of ${asked} ${isFree(stage) ? 'points' : 'words'}` : '';
  const aloud = spoken ? ` · said aloud ${formatTime(spoken)}${natural ? `, natural ${natural}/5` : ''}` : '';
  return (STAGES[stage || 'full'] ?? stage) + recall + aloud;
}

// How one text went from its first session to its latest: a line for each stage, and one
// for saying it aloud. sessions: of that text, oldest first.
export function textLines(sessions) {
  const line = (name, list, value, noun) => {
    const count = `${list.length} ${noun}${list.length === 1 ? '' : 's'}`;
    const first = value(list[0]);
    return `${name} (${count}): ${list.length === 1 ? first : `from ${first} to ${value(list.at(-1))}`}.`;
  };
  const result = ({ stage, wpm, accuracy, asked, recalled = 0 }) => (asked
    ? `${recalled} of ${asked} ${isFree(stage) ? 'points' : 'words'}`
    : `${round1(wpm)} WPM at ${accuracy}%`);
  const aloud = ({ spoken, natural }) => `${formatTime(spoken)}${natural ? `, natural ${natural}/5` : ''}`;
  const lines = Object.entries(STAGES)
    .map(([stage, name]) => [name, sessions.filter((session) => (session.stage || 'full') === stage)])
    .filter(([, list]) => list.length > 0)
    .map(([name, list]) => line(name, list, result, 'session'));
  const said = sessions.filter((session) => session.spoken);
  const warm = warmupLine(sessions);
  return [...lines, ...(said.length > 0 ? [line('Said aloud', said, aloud, 'time')] : []), ...(warm ? [warm] : [])];
}

// Sessions of each kind needed before the warm-up is compared.
const WARMUP_SESSIONS = 3;

// How often the words of the warm-up were missed in a full session of this text, with a
// warm-up and without one. '' while no session had a warm-up. sessions: of one text.
export function warmupLine(sessions) {
  const full = sessions.filter(isFull);
  const warmed = full.filter(({ warmup }) => warmup);
  const cold = full.filter(({ warmup }) => !warmup);
  if (warmed.length === 0) return '';
  const lack = (list) => Math.max(0, WARMUP_SESSIONS - list.length);
  if (lack(warmed) > 0 || lack(cold) > 0) {
    const need = (n, kind) => (n > 0 ? `${n} more ${n === 1 ? 'session' : 'sessions'} ${kind}` : '');
    return `Warm-up: ${[need(lack(warmed), 'with a warm-up'), need(lack(cold), 'without one')].filter(Boolean).join(' and ')} to compare.`;
  }
  const words = [...new Set(warmed.flatMap(({ warmup }) => warmup.split(' ')))];
  const missed = (list) => round1(list.reduce(
    (sum, { words: seen = {} }) => sum + words.reduce((count, word) => count + (seen[word] ?? 0), 0), 0) / list.length);
  return `Warm-up (${words.join(', ')}): missed ${missed(warmed)} times a session with a warm-up, ${missed(cold)} without.`;
}

// The numbers at the top for one text, in the shape of /api/stats. Every full session of
// a text compares with the others, even if the text is a drill.
export function summaryOf(sessions) {
  const full = sessions.filter(isFull);
  const mean = (key) => round1(full.reduce((sum, session) => sum + session[key], 0) / full.length);
  return {
    sessions: sessions.length,
    seconds: sessions.reduce((sum, session) => sum + session.seconds, 0),
    counted: full.length,
    avgWpm: mean('wpm'), // only shown if something was counted
    bestWpm: round1(Math.max(0, ...full.map((session) => session.wpm))),
    avgAccuracy: mean('accuracy'),
    trend: null,
  };
}

// A drilled key, before its last drill and after it, from /api/stats.
export function drilledText({ name, before, after, missing }) {
  const rate = (percent) => {
    if (percent === null) return 'not typed';
    return `${percent > 0 && percent < 1 ? '<1' : Math.round(percent)}%`;
  };
  const start = `${keyLabel(name)}: ${rate(before)} before`;
  if (missing === 0) return `${start}, ${rate(after)} after`;
  return `${start}, ${missing} more ${missing === 1 ? 'session' : 'sessions'} to compare`;
}

// The cells of one row of the session table. Speed means nothing while remembering.
export const sessionRow = (s) => [
  formatDate(s.date),
  s.title,
  stageText(s),
  LAYOUT_NAMES[s.layout] ?? (s.layout || '-'),
  s.asked ? '-' : String(round1(s.wpm)),
  s.asked ? '-' : `${s.accuracy}%`,
  formatTime(s.seconds),
];

// The cells of one row of the list of weekly checks.
export const checkRow = (s) => [formatDate(s.date), LEVELS[s.level] ?? '-', String(round1(s.wpm)), `${s.accuracy}%`];

// The smallest of 1, 2 or 5 (times a power of ten) that is at least the given step.
export function niceStep(step) {
  const unit = 10 ** Math.floor(Math.log10(step));
  return [1, 2, 5, 10].find((n) => n * unit >= step) * unit;
}

// An axis from min to max in about four clean steps.
export function axis(min, max) {
  const step = niceStep((max - min) / 4);
  const from = Math.floor(min / step) * step;
  const to = Math.ceil(max / step) * step;
  const ticks = [];
  for (let value = from; value <= to; value += step) ticks.push(value);
  return { min: from, max: to, ticks };
}

// Two plots, one above the other, each with its own axis; they share the sessions axis.
const PLOT = { left: 44, right: 64, inset: 8, top: 26, height: 120, between: 48, bottom: 28 };

export const SERIES = [
  { key: 'wpm', title: 'WPM', unit: '', axis: (values) => axis(0, Math.max(10, ...values)) },
  // Accuracy lives near 100, so this axis does not start at zero. It is a line, not a bar.
  { key: 'accuracy', title: 'Accuracy', unit: '%', axis: (values) => axis(Math.max(0, Math.min(90, ...values)), 100) },
];

// sessions: oldest first, at least one. width: of the drawing, in pixels.
export function chartModel(sessions, width) {
  const left = PLOT.left + PLOT.inset;
  const right = Math.max(left, width - PLOT.right - PLOT.inset);
  const xs = sessions.map((_, i) => (sessions.length === 1
    ? (left + right) / 2
    : left + ((right - left) * i) / (sessions.length - 1)));

  const panels = SERIES.map((series, n) => {
    const top = PLOT.top + n * (PLOT.height + PLOT.between);
    const bottom = top + PLOT.height;
    const values = sessions.map((s) => s[series.key]);
    const { min, max, ticks } = series.axis(values);
    const y = (value) => bottom - ((value - min) / (max - min)) * PLOT.height;
    const points = values.map((value, i) => ({ x: xs[i], y: y(value) }));
    return {
      key: series.key,
      title: series.title,
      top,
      bottom,
      ticks: ticks.map((value) => ({ y: y(value), label: `${value}${series.unit}` })),
      points,
      path: points.map((p, i) => `${i ? 'L' : 'M'}${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join(''),
      last: `${round1(values.at(-1))}${series.unit}`,
    };
  });

  const ends = sessions.length === 1 ? [0] : [0, sessions.length - 1];
  return {
    width,
    height: panels.at(-1).bottom + PLOT.bottom,
    left: PLOT.left,
    right: Math.max(left, width - PLOT.right),
    xs,
    panels,
    xLabels: ends.map((i) => ({ x: xs[i], label: formatDay(sessions[i].date) })),
  };
}

export function nearestIndex(xs, x) {
  return xs.reduce((best, value, i) => (Math.abs(value - x) < Math.abs(xs[best] - x) ? i : best), 0);
}

// The session an arrow, Home or End key moves to, or null for another key.
export function stepIndex(key, index, count) {
  const to = { ArrowLeft: index - 1, ArrowRight: index + 1, Home: 0, End: count - 1 }[key];
  return to === undefined ? null : Math.min(Math.max(to, 0), count - 1);
}
