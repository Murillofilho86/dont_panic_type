// Reading a text aloud with the browser's voice (SPEC 4.5). Pure: no DOM.

export const NOT_CHROME = 'Listen is only available in Google Chrome.';
export const LOOKING = 'Looking for an English voice...';
export const NO_VOICE = 'Chrome has no English voice. Check your connection and reload the page.';
export const AFTER_RESULT = 'Listen is available once you finish the text.';

// Chrome names itself in its brands. Chromium, Brave, Edge and Firefox do not, and
// on Linux they have no voice that reads English well.
export const isChrome = (navigator) => Boolean(navigator?.userAgentData?.brands?.some(({ brand }) => brand === 'Google Chrome'));

// Google US English, else another US English voice, else any English one, else null.
export function pickVoice(voices) {
  const english = voices.filter(({ lang }) => /^en([-_]|$)/i.test(lang));
  return english.find(({ name }) => name === 'Google US English')
    ?? english.find(({ lang }) => /^en[-_]us$/i.test(lang))
    ?? english[0]
    ?? null;
}

// Why the text cannot be heard now, or ''. loaded: the browser has said which voices
// it has. A recall stage and the weekly check are heard only once finished, so that
// the text is not given away and the check stays comparable.
export function listenReason({ chrome, loaded, voice, stage, check, done }) {
  if (!chrome) return NOT_CHROME;
  if (!voice) return loaded ? NO_VOICE : LOOKING;
  if (!done && (stage !== 'full' || check)) return AFTER_RESULT;
  return '';
}

// Chrome's Google voices are online: say where the text goes.
export const voiceNote = (voice) => (voice && !voice.localService
  ? 'Online voice: Chrome sends the text to Google.' : '');

// Chrome's online voices stop after about 15 seconds of one utterance, so the text is
// read in sentences, and a long sentence in pieces of at most this many characters.
const PIECE = 200;

export function chunks(text) {
  const pieces = [];
  for (const [sentence] of text.matchAll(/\S.*?(?:[.!?]+["')\]]*(?=\s|$)|$)/gs)) {
    let rest = sentence.replace(/\s+/g, ' ').trim();
    while (rest.length > PIECE) {
      const comma = rest.lastIndexOf(', ', PIECE);
      const space = rest.lastIndexOf(' ', PIECE);
      const cut = comma > PIECE / 2 ? comma + 1 : space > 0 ? space : PIECE;
      pieces.push(rest.slice(0, cut).trim());
      rest = rest.slice(cut).trim();
    }
    if (rest) pieces.push(rest);
  }
  return pieces;
}
