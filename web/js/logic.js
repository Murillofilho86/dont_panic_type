// Pure functions: no DOM, no network.

export const CV_LIMIT = 20000;
export const PAGES = ['texts', 'practice', 'progress'];

export function pageFromHash(hash) {
  const page = hash.replace(/^#/, '');
  return PAGES.includes(page) ? page : PAGES[0];
}

// Counts code points, not UTF-16 units, so an emoji is one character.
export function charCount(text) {
  return [...text].length;
}

export function cvCounter(cv) {
  const count = charCount(cv);
  const format = (n) => n.toLocaleString('en-US');
  const over = count > CV_LIMIT;
  const label = `${format(count)} / ${format(CV_LIMIT)} characters`;
  return { over, label: over ? `${label} (too long)` : label };
}

// The validators return an error message, or '' when the input is valid.
export function cvError(cv) {
  if (!cvCounter(cv).over) return '';
  return 'The résumé is too long. Shorten it to 20,000 characters or fewer.';
}

export function textError(title, body) {
  if (!title.trim()) return 'Enter a title.';
  if (!body.trim()) return 'Enter the text body.';
  return '';
}

export function isResumeFile(name) {
  return /\.(txt|md)$/i.test(name);
}

export function preview(body, max = 140) {
  const line = body.replace(/\s+/g, ' ').trim();
  const chars = [...line];
  return chars.length > max ? `${chars.slice(0, max).join('').trimEnd()}...` : line;
}

const KINDS = { own: 'Own text', level: 'Free passage', topic: 'Topic passage', answer: 'Interview answer', drill: 'Drill', code: 'Code' };

export const kindLabel = (kind) => KINDS[kind] ?? kind;
