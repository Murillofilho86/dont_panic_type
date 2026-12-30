// DOM code of Listen, which reads the text aloud once with Chrome's voice (SPEC 4.5).
import { chunks, isChrome, listenReason, pickVoice, voiceNote } from './listen.js';

const byId = (id) => document.getElementById(id);

// onRead is called after a reading starts, so that the next key can go to the text.
export function initListen(onRead, win = window) {
  const row = byId('listen-row');
  const button = byId('listen');
  const reasonLine = byId('listen-reason');
  const noteLine = byId('listen-note');
  const synth = win.speechSynthesis;
  const chrome = isChrome(win.navigator) && Boolean(synth);
  let voice = null;
  let loaded = false; // the browser has said which voices it has
  let text = '';
  let rules = { code: false, stage: 'full', check: false, done: false };
  let utterances = []; // kept, or Chrome may drop them before their events
  let failure = '';
  let watcher = () => {}; // told when the button changes

  const speaking = () => utterances.length > 0;

  function render() {
    row.hidden = rules.code || !text;
    const reason = listenReason({ chrome, loaded, voice, ...rules });
    button.disabled = Boolean(reason);
    button.textContent = speaking() ? 'Stop' : 'Listen';
    button.setAttribute('aria-pressed', String(speaking()));
    reasonLine.textContent = failure || reason;
    reasonLine.classList.toggle('error', Boolean(failure));
    // Where the text goes matters only when it can be read; one line at a time fits.
    noteLine.textContent = chrome && !reason && !failure ? voiceNote(voice) : '';
    watcher();
  }

  function stop() {
    if (!speaking()) return;
    utterances = [];
    synth.cancel();
    render();
  }

  // pieces: what to read, the whole text by default. rate: 1 is the normal speed.
  function read(pieces = chunks(text), rate = 1) {
    synth.cancel();
    failure = '';
    const current = pieces.map((piece) => {
      const utterance = new win.SpeechSynthesisUtterance(piece);
      utterance.voice = voice;
      utterance.lang = voice.lang;
      utterance.rate = rate;
      return utterance;
    });
    const finished = () => {
      if (utterances !== current) return; // stopped, or read again
      utterances = [];
      render();
    };
    current.at(-1).addEventListener('end', finished);
    for (const utterance of current) {
      utterance.addEventListener('error', ({ error }) => {
        if (utterances !== current || error === 'interrupted' || error === 'canceled') return;
        failure = `The text could not be read (${error}).`;
        synth.cancel();
        finished();
      });
    }
    utterances = current;
    render();
    current.forEach((utterance) => synth.speak(utterance));
    onRead();
  }

  button.addEventListener('click', () => {
    if (speaking()) stop();
    else if (!button.disabled && text) read();
  });

  if (chrome) {
    const load = () => {
      const voices = synth.getVoices();
      loaded ||= voices.length > 0;
      voice = pickVoice(voices);
      render();
    };
    synth.addEventListener('voiceschanged', () => {
      loaded = true;
      load();
    });
    load();
    // Chrome may say nothing when it has no voice at all.
    setTimeout(() => {
      loaded = true;
      render();
    }, 3000);
  }
  // Leaving the screen or the page ends the reading.
  win.addEventListener('hashchange', stop);
  win.addEventListener('pagehide', stop);
  render();

  return {
    // A new text, or a new run of it. code: never read. check: a weekly check.
    set(nextText, { code = false, stage = 'full', check = false } = {}) {
      stop();
      failure = '';
      text = nextText;
      rules = { code, stage, check, done: false };
      render();
    },
    // The text was typed to the end: a recall stage or a check can now be heard.
    finished() {
      failure = '';
      rules = { ...rules, done: true };
      render();
    },
    stop,
    // The steps of saying a text aloud (SPEC 3.5) read from the result, where the text
    // is no secret: whole text, or the pieces given.
    read(pieces, rate) {
      if (chrome && voice) read(pieces, rate);
    },
    state: () => ({
      usable: chrome && Boolean(voice),
      speaking: speaking(),
      note: chrome && voice ? voiceNote(voice) : '',
      failure,
    }),
    watch(fn) {
      watcher = fn;
    },
  };
}
