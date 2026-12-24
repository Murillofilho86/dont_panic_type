// The stages typed freely, and saying an answer aloud (SPEC 3.5). Pure: no DOM.

export const isFree = (stage) => stage === 'points' || stage === 'question';

export const pointLines = (points = '') => points.split('\n').map((line) => line.trim()).filter(Boolean);

// A stage passes with 80% of what it asks for. internal/plan has the same rule.
export const passes = (recalled, asked) => asked > 0 && recalled * 5 >= asked * 4;

export function speakGuide(seconds) {
  if (seconds < 60) return 'Aim for 60 to 120 seconds.';
  return seconds <= 120 ? 'A good length.' : 'Longer than 120 seconds: try to say less.';
}
