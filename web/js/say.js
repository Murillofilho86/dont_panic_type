// Saying a text aloud after a recall stage, in three steps (SPEC 3.5). Pure: no DOM.
import { chunks } from './listen.js';

// Whether the result offers the steps: after a recall stage of the whole text, and
// never in Full text (which includes the weekly check) or in code.
export const offersSteps = ({ stage, code, whole }) => stage !== 'full' && !code && whole;

// Step 3: one sentence at a time, the sentences that Listen reads. Nothing is played
// until the first call of next().
export function sentences(text) {
  const pieces = chunks(text);
  let at = -1;
  return {
    started: () => at >= 0,
    // The last sentence is being read, or was.
    last: () => at >= 0 && at === pieces.length - 1,
    // The sentence to read: the one after this, or none at the end.
    next() {
      if (at < pieces.length - 1) at += 1;
      return pieces[at];
    },
    // The sentence that was read last, again.
    again: () => pieces[at],
    line: () => {
      const count = `${pieces.length} sentence${pieces.length === 1 ? '' : 's'}`;
      return at < 0 ? count : `Sentence ${at + 1} of ${pieces.length}`;
    },
  };
}
