// DOM code of saying a text aloud after a recall stage, in three steps (SPEC 3.5):
// say it from memory, listen to it, repeat it a sentence at a time. Nothing is
// recorded: only step 1 saves anything, the time and the rating.
import { formatTime } from './engine.js';
import { speakGuide } from './free.js';
import { SLOWER_PREFERENCE, preferenceCookie, speechRate } from './prefs.js';
import { sentences } from './say.js';
import { showStatus } from './status.js';

const byId = (id) => document.getElementById(id);

export function initSpeak(api, listen) {
  const panel = byId('speak');
  const button = byId('speak-start');
  const showButton = byId('speak-show');
  const rating = byId('speak-rating');
  const status = byId('speak-status');
  const hearing = [byId('speak-hear'), byId('speak-repeat')]; // steps 2 and 3
  const secret = [byId('result-recall-lists'), byId('typing-area')]; // what gives the text away
  let session = null; // the saved session that was practised
  let steps = null; // step 3 of its text
  let began = null; // when the speaking started
  let spoken = 0; // seconds
  let timer = null;

  const show = (seconds) => {
    byId('speak-clock').textContent = formatTime(seconds);
    byId('speak-guide').textContent = speakGuide(seconds);
  };

  // The text stays hidden until the user asks, so that it is said from memory.
  function conceal(on) {
    for (const element of secret) element.classList.toggle('concealed', on);
    showButton.textContent = on ? 'Show the text' : 'Hide the text';
    showButton.setAttribute('aria-pressed', String(!on));
  }

  function reset() {
    clearInterval(timer);
    began = null;
    button.textContent = 'Start speaking';
    rating.hidden = true;
    for (const input of rating.querySelectorAll('input')) input.checked = false;
    showStatus(status, '');
    show(0);
  }

  // Steps 2 and 3 follow the button of Listen: Chrome, and an English voice.
  function render() {
    if (!session) return;
    const { usable, speaking, note, failure } = listen.state();
    for (const step of hearing) step.hidden = !usable;
    byId('speak-listen').textContent = speaking ? 'Stop' : 'Listen to the whole text';
    byId('speak-hear-note').textContent = failure || note;
    byId('speak-hear-note').classList.toggle('error', Boolean(failure));
    byId('speak-count').textContent = steps.line();
    byId('speak-next').textContent = steps.started() ? 'Next sentence' : 'Start';
    byId('speak-next').disabled = steps.last();
    byId('speak-again').disabled = !steps.started();
  }

  // natural: 0 while not rated.
  async function save(natural, message) {
    const current = session;
    try {
      await api.saveSpoken({ date: current.date, textId: current.textId, spoken, natural });
      if (session === current) showStatus(status, message);
    } catch (error) {
      if (session === current) showStatus(status, error.message, true);
    }
  }

  button.addEventListener('click', () => {
    if (began === null) {
      reset();
      began = performance.now();
      button.textContent = 'Stop';
      timer = setInterval(() => show((performance.now() - began) / 1000), 500);
      return;
    }
    const seconds = (performance.now() - began) / 1000;
    spoken = Math.max(Math.round(seconds), 1);
    reset();
    show(seconds);
    button.textContent = 'Say it again';
    rating.hidden = false;
    save(0, 'Speaking time saved.');
  });

  rating.addEventListener('change', (event) => save(Number(event.target.value), 'Rating saved.'));
  showButton.addEventListener('click', () => conceal(!secret[0].classList.contains('concealed')));

  byId('speak-listen').addEventListener('click', () => {
    if (listen.state().speaking) listen.stop();
    else listen.read(undefined, speechRate(document.cookie));
  });
  byId('speak-next').addEventListener('click', () => {
    listen.read([steps.next()], speechRate(document.cookie));
    render();
  });
  byId('speak-again').addEventListener('click', () => listen.read([steps.again()], speechRate(document.cookie)));
  // Slower is a speed of the voice, kept in a cookie.
  const slower = byId('speak-slower');
  slower.checked = speechRate(document.cookie) !== 1;
  slower.addEventListener('change', () => {
    document.cookie = preferenceCookie(SLOWER_PREFERENCE, slower.checked ? 'on' : 'off');
  });
  listen.watch(render);

  function close() {
    session = null;
    steps = null;
    reset();
    conceal(false);
    panel.hidden = true;
  }

  return {
    // saved: the session of the stage. text: all of its text. passed: the stage was passed.
    offer(saved, { text, passed }) {
      close();
      session = saved;
      steps = sentences(text);
      // After a fail the right version comes first (step 2), and saying it comes last.
      panel.classList.toggle('heard-first', !passed);
      conceal(true);
      panel.hidden = false;
      render();
    },
    close,
  };
}
