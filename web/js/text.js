// Text normalization (SPEC 3.1). Pure: no DOM.

// Applied before NFKD, which would turn some of these into something else.
const REPLACEMENTS = [
  [/[‘’‚‛′´]/g, "'"],
  [/[“”„‟″«»]/g, '"'],
  [/[—―]/g, ' - '], // em dash separates clauses
  [/[‐-–−]/g, '-'],
  [/⁄/g, '/'],
  [/≠/g, '!='], // NFKD would leave only "="
  [/(\d)(?=[¼-¾⅐-⅞])/g, '$1 '], // "1½" must not become "11/2"
  // Letters that have no accent to strip with NFKD.
  [/ß/g, 'ss'], [/æ/g, 'ae'], [/Æ/g, 'AE'], [/œ/g, 'oe'], [/Œ/g, 'OE'],
  [/ø/g, 'o'], [/Ø/g, 'O'], [/ł/g, 'l'], [/Ł/g, 'L'], [/đ/g, 'd'], [/Đ/g, 'D'],
];

const MARKDOWN = [
  [/^\s*(```|~~~).*$/gm, ''], // code fences
  [/^\s*([-*_])(\s*\1){2,}\s*$/gm, ''], // horizontal rules
  [/^\s*(>\s*)+/gm, ''], // quotes
  [/^\s*#{1,6}\s+/gm, ''], // headings
  [/^\s*[-*+]\s+/gm, ''], // bullets
  [/!?\[([^\]\n]*)\]\([^)\n]*\)/g, '$1'], // links and images
  [/`/g, ''],
  [/(?<!\w)(\*\*|__|~~)(?=\S)(.+?)(?<=\S)\1(?!\w)/g, '$2'],
  [/(?<![\w*])\*(?=[^\s*])([^*\n]+?)(?<=\S)\*(?![\w*])/g, '$1'],
  [/(?<!\w)_(?=[^\s_])([^_\n]+?)(?<=\S)_(?!\w)/g, '$1'],
];

const apply = (rules, text) => rules.reduce((result, [from, to]) => result.replace(from, to), text);

const toAscii = (text) => apply(REPLACEMENTS, apply(REPLACEMENTS, text).normalize('NFKD').replace(/\p{M}/gu, ''));

// Returns one line of printable ASCII with single spaces, possibly empty.
export function normalizeText(text) {
  return apply(MARKDOWN, toAscii(text))
    .replace(/\s+/g, ' ')
    .replace(/[^ -~]/g, '')
    .replace(/ {2,}/g, ' ')
    .trim();
}

// Returns lines of printable ASCII, possibly none. Everything that means something in
// code stays: symbols, line breaks and indentation, with a tab as four spaces.
export function normalizeCode(text) {
  const lines = toAscii(text.replace(/\r\n?/g, '\n')).replace(/\t/g, '    ').split('\n')
    .map((line) => line.replace(/[^ -~]/g, '').trimEnd())
    .filter((line) => !/^\s*(```|~~~)/.test(line));
  const indents = lines.filter(Boolean).map((line) => line.search(/\S/));
  const common = Math.min(...indents);
  return lines.map((line) => line.slice(common)).join('\n').replace(/\n{3,}/g, '\n\n').replace(/^\n+|\n+$/g, '');
}
