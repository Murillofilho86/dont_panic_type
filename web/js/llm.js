// Rules for the LLM actions (SPEC 1.3, 1.5 and 2.7). Pure: no DOM, no network.
import { weakest } from './engine.js';
import { charCount } from './logic.js';

export const INPUT_LIMIT = 4000;

const MISSING_INPUT = {
  topic: 'Enter a topic.',
  code: 'Enter a programming language.',
  questions: 'Enter the target role.',
  answer: 'Type a question or pick a suggested one.',
  points: 'Write or generate the text first.',
};

// Returns an error message, or ''. A free passage takes no input.
export function inputError(kind, input) {
  if (!MISSING_INPUT[kind]) return '';
  if (!input.trim()) return MISSING_INPUT[kind];
  return charCount(input.trim()) > INPUT_LIMIT ? 'Keep it to 4,000 characters or fewer.' : '';
}

export const usesResume = (kind) => kind === 'questions' || kind === 'answer';

// The server generates from the saved résumé, so anything else must be said.
// saved is null while the stored résumé is unknown.
export function resumeError(current, saved) {
  if (saved === null) return 'The saved résumé is not loaded. Reload the page.';
  if (current !== saved) return 'The résumé has unsaved changes. Save it first: generation uses the saved one.';
  return saved.trim() ? '' : 'Add your résumé and save it first.';
}

// Why the LLM actions are off, or ''. status is the answer of /api/status,
// undefined while it is being asked and null if it could not be asked.
export function unavailableReason(status) {
  if (status === undefined) return 'Checking the connection to the LLM provider...';
  if (status === null) return 'Could not check the connection to the LLM provider. Reload the page to try again.';
  if (status.available) return '';
  return `${recipientName(status)} is not available with the model ${status.model}, so generation is off. `
    + 'Check your connection and reload the page. '
    + 'If you are not signed in, set LLM_API_KEY, or run "ant auth login" to use Claude, then restart the app. '
    + 'Built-in and own text still work.';
}

// Who gets the prompts, résumé included. status is as in unavailableReason.
export const recipientName = (status) => status?.recipient || 'the configured LLM provider';

// One question per line; list markers are dropped.
export function parseQuestions(text) {
  return text.split('\n')
    .map((line) => line.replace(/^\s*(\d+[.)]|[-*•])\s+/, '').trim())
    .filter(Boolean);
}

// The metrics of a finished session for the instructor comment. Only the weakest
// keys and words are sent, and long words are cut, to stay within the input limit.
export function feedbackInput({ wpm, accuracy, seconds, keys, words }) {
  const top = (counts) => Object.fromEntries(weakest(counts).map(([name, count]) => [name.slice(0, 30), count]));
  return JSON.stringify({ wpm, accuracy, seconds, keys: top(keys), words: top(words) });
}
