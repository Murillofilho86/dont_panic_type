// DOM code of the Today panel and of the interview date (SPEC 4.5). Titles are only
// inserted with textContent.
import { drillTargets } from './drill.js';
import { LEVELS, checkItem } from './passages.js';
import { showStatus } from './status.js';
import { checksDue, countdown, dateNote, itemDetails, nothingDue } from './today.js';

const byId = (id) => document.getElementById(id);

// startReview(item), startPractice(item), startDrill() and addPoints(item) return an
// error message or ''. onChange is called after the date is saved, and onText with a
// text that was changed here.
export function initToday(api, { startReview, startPractice, startDrill, addPoints, onChange, onText }) {
  const status = byId('today-status');
  const date = byId('interview-date');
  const dateStatus = byId('interview-date-status');
  let latest = 0;

  async function start(action) {
    const problem = await action();
    showStatus(status, problem, Boolean(problem));
  }

  function row(title, details, action, [name, label] = ['Start', `Start ${title}`]) {
    const item = document.createElement('li');
    const info = document.createElement('div');
    info.className = 'library-text';
    const heading = document.createElement('h3');
    heading.textContent = title;
    const about = document.createElement('span');
    about.className = 'details';
    about.textContent = details;
    info.append(heading, about);
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = name;
    button.setAttribute('aria-label', label);
    button.addEventListener('click', () => start(action));
    item.append(info, button);
    return item;
  }

  // After the interview: which of the questions did it ask?
  function cameUpBox(text) {
    const label = document.createElement('label');
    label.className = 'check';
    const box = document.createElement('input');
    box.type = 'checkbox';
    box.checked = Boolean(text.cameUp);
    box.addEventListener('change', async () => {
      try {
        onText(await api.setCameUp(text.id, box.checked));
        showStatus(status, '');
      } catch (error) {
        box.checked = !box.checked;
        showStatus(status, error.message, true);
      }
    });
    const title = document.createElement('span');
    title.textContent = text.title;
    label.append(box, title);
    return label;
  }

  // targets: the keys of the drill that is offered, or none.
  function draw(report, { texts, sessions }, targets) {
    const checks = checksDue(sessions, new Date());
    const planned = report.due.length + report.later.length;
    byId('today').hidden = report.daysLeft === null && planned === 0 && checks.length === 0 && targets.length === 0;
    const passed = report.daysLeft < 0;
    byId('today-summary').textContent = [countdown(report.daysLeft), report.due.length === 0 && !passed && nothingDue(report.later)]
      .filter(Boolean).join(' ');
    byId('today-due').replaceChildren(
      ...report.due.map((item) => row(item.title, itemDetails(item), () => startReview(item))),
      ...checks.map((level) => row(`${LEVELS[level]}: Weekly check`, 'Once a week', () => (
        startPractice({ ...checkItem(level), fromToday: true })))),
    );
    // After the reviews.
    const drill = `Drill: ${targets.join(' ')}`;
    byId('today-drill').replaceChildren(...(targets.length === 0 ? [] : [
      row(drill, 'Keys you miss or type slowly', startDrill, ['Start', `Start ${drill}`]),
    ]));
    byId('today-points').replaceChildren(...report.addPoints.map((item) => (
      row(item.title, 'Passed three stages. Key points lead to two more.', () => addPoints(item),
        ['Add key points', `Add key points to ${item.title}`]))));
    const asked = passed ? texts.filter((text) => text.kind === 'answer' || text.plan?.on) : [];
    byId('came-up').hidden = asked.length === 0;
    byId('came-up-list').replaceChildren(...asked.map(cameUpBox));
    // The field keeps what is being typed in it.
    if (document.activeElement !== date) date.value = report.interview;
    byId('interview-note').textContent = dateNote(report.daysLeft);
  }

  byId('interview-form').addEventListener('submit', async (event) => {
    event.preventDefault();
    if (date.validity.badInput) { // half a date reads as none, which would remove it
      showStatus(dateStatus, 'Enter a complete date.', true);
      return;
    }
    try {
      await api.saveInterview(date.value);
      showStatus(dateStatus, date.value ? 'Interview date saved.' : 'Interview date removed.');
      await onChange();
    } catch (error) {
      showStatus(dateStatus, error.message, true);
    }
  });

  // Reads the plan and draws the panel. Returns the answer of /api/today, or null if
  // it failed or a newer refresh has started.
  return async function refresh() {
    const request = ++latest;
    try {
      const [report, data] = await Promise.all([api.getToday(), api.getData()]);
      const targets = report.drill ? drillTargets(await api.getStats()) : [];
      if (request !== latest) return null;
      const sessions = data.sessions ?? [];
      draw(report, { texts: data.texts ?? [], sessions }, targets);
      return { ...report, sessions };
    } catch (error) {
      if (request === latest) showStatus(status, error.message, true);
      return null;
    }
  };
}
