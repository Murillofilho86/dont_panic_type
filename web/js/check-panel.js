// DOM code of the weekly check in the Levels & Topics panel (SPEC 1.3).
import { CHECKS, LEVELS } from './passages.js';
import { formatDay, nextCheck } from './progress.js';

const byId = (id) => document.getElementById(id);

// Returns refresh(), which reads the sessions again: a check may have been saved, or a
// day may have passed.
export function initCheck(api, startPractice) {
  const level = byId('level');
  const button = byId('check-practice');
  const note = byId('check-next');
  let sessions = null; // unknown until loaded
  let latest = 0;

  function update() {
    if (!sessions) return;
    const next = nextCheck(sessions, level.value, new Date());
    button.disabled = Boolean(next);
    note.textContent = next ? `Next ${LEVELS[level.value].toLowerCase()} check: ${formatDay(next)}.` : '';
  }

  level.addEventListener('change', update);
  button.addEventListener('click', () => {
    startPractice({
      kind: 'check', level: level.value, title: `${LEVELS[level.value]}: Weekly check`, body: CHECKS[level.value],
    });
  });

  return async function refresh() {
    const request = ++latest;
    try {
      const data = await api.getData();
      if (request !== latest) return;
      sessions = data.sessions ?? [];
      update();
    } catch (error) {
      if (request === latest) note.textContent = error.message;
    }
  };
}
