// DOM code of saying an answer aloud after a pass (SPEC 3.5). Nothing is recorded:
// only the time and the rating are saved.
import { formatTime } from './engine.js';
import { speakGuide } from './free.js';
import { showStatus } from './status.js';

const byId = (id) => document.getElementById(id);

export function initSpeak(api) {
  const panel = byId('speak');
  const button = byId('speak-start');
  const rating = byId('speak-rating');
  const status = byId('speak-status');
  let session = null; // the saved session that was passed
  let began = null; // when the speaking started
  let spoken = 0; // seconds
  let timer = null;

  const show = (seconds) => {
    byId('speak-clock').textContent = formatTime(seconds);
    byId('speak-guide').textContent = speakGuide(seconds);
  };

  function reset() {
    clearInterval(timer);
    began = null;
    button.textContent = 'Start speaking';
    rating.hidden = true;
    for (const input of rating.querySelectorAll('input')) input.checked = false;
    showStatus(status, '');
    show(0);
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
    // The points that were missed would help while speaking from the question alone.
    byId('result-recall-lists').classList.toggle('concealed', began === null);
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

  function close() {
    session = null;
    reset();
    byId('result-recall-lists').classList.remove('concealed');
    panel.hidden = true;
  }

  return {
    offer(saved) {
      close();
      session = saved;
      panel.hidden = false;
    },
    close,
  };
}
