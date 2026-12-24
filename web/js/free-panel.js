// DOM code of the stages typed freely (SPEC 3.5). What is typed stays in the page: it
// is never saved, sent or logged.
import { formatTime } from './engine.js';
import { showStatus } from './status.js';

const byId = (id) => document.getElementById(id);

// onDone receives {asked, recalled, missed, seconds}, once the user has ticked the
// points that were covered.
export function initFree(onDone) {
  const form = byId('free');
  const field = byId('free-input');
  const compare = byId('compare');
  const status = byId('free-status');
  let points = [];
  let began = null; // when the typing started
  let seconds = 0;
  let timer = null;

  const tick = () => {
    byId('metric-time').textContent = formatTime(began === null ? seconds : (performance.now() - began) / 1000);
  };

  function close() {
    clearInterval(timer);
    began = null;
    seconds = 0;
    field.value = '';
    byId('compare-typed').textContent = '';
    byId('compare-answer').textContent = '';
    byId('compare-points').replaceChildren();
    showStatus(status, '');
    form.hidden = true;
    compare.hidden = true;
  }

  function item(point) {
    const li = document.createElement('li');
    li.textContent = point;
    return li;
  }

  function box(point) {
    const label = document.createElement('label');
    label.className = 'check';
    const input = document.createElement('input');
    input.type = 'checkbox';
    const text = document.createElement('span');
    text.textContent = point;
    label.append(input, text);
    return label;
  }

  field.addEventListener('input', () => {
    showStatus(status, '');
    if (began !== null) return;
    began = performance.now();
    timer = setInterval(tick, 500);
  });
  for (const type of ['paste', 'drop']) {
    field.addEventListener(type, (event) => event.preventDefault());
  }

  byId('free-done').addEventListener('click', () => {
    if (began === null || !field.value.trim()) {
      showStatus(status, 'Type your answer first.', true);
      field.focus();
      return;
    }
    seconds = (performance.now() - began) / 1000;
    began = null;
    clearInterval(timer);
    tick();
    byId('compare-typed').textContent = field.value;
    form.hidden = true;
    compare.hidden = false;
    byId('compare-heading').focus();
  });

  byId('compare-save').addEventListener('click', () => {
    const boxes = [...byId('compare-points').querySelectorAll('input')];
    const missed = points.filter((_, i) => !boxes[i].checked);
    const spent = seconds;
    close(); // what comes next, saying it aloud, starts from the question
    onDone({ asked: points.length, recalled: points.length - missed.length, missed, seconds: spent });
  });

  return {
    // Starts over. next: the key points; answer: the saved text; shown: whether the
    // points are on the screen while typing.
    start(next, answer, shown) {
      close();
      points = next;
      tick();
      byId('free-points').replaceChildren(...points.map(item));
      byId('free-points').hidden = !shown;
      byId('compare-answer').textContent = answer;
      byId('compare-points').replaceChildren(...points.map(box));
      form.hidden = false;
    },
    close,
    focus() {
      field.focus({ preventScroll: true });
    },
  };
}
