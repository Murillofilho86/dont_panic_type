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

// Returns one line of printable ASCII with single spaces, possibly empty.
export function normalizeText(text) {
  const ascii = apply(REPLACEMENTS, text).normalize('NFKD').replace(/\p{M}/gu, '');
  return apply(MARKDOWN, apply(REPLACEMENTS, ascii))
    .replace(/\s+/g, ' ')
    .replace(/[^ -~]/g, '')
    .replace(/ {2,}/g, ' ')
    .trim();
}
