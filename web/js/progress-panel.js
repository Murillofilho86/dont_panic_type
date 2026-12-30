// DOM code of the Progress screen. Titles and words are only inserted with textContent.
import { round1 } from './engine.js';
import { predictionText } from './goal.js';
import { initPager } from './pager.js';
import { KEYBOARD_HELPS, keyboardHelp } from './prefs.js';
import {
  RECENT, byDate, chartModel, checkRow, checksOf, counted, drilledText, errorsText, formatDate, formatDuration, helpOf, isFull,
  keyboardNote, latestScope, nearestIndex, sessionRow, slowKeyText, stepIndex, summaryOf, textLines, trendText, weakKeyText,
} from './progress.js';
import { practisedTexts } from './review.js';
import { showStatus } from './status.js';
import { showLines } from './weak-list.js';

const byId = (id) => document.getElementById(id);

function element(tag, text, className = '') {
  const node = document.createElement(tag);
  node.textContent = text;
  node.className = className;
  return node;
}

function fillRows(id, rows) {
  byId(id).replaceChildren(...rows.map((cells) => {
    const row = document.createElement('tr');
    row.append(...cells.map((cell) => element('td', cell)));
    return row;
  }));
}

// Returns refresh(opened), which reads the sessions again and redraws. opened: the user
// has just come to the screen, so it shows the level of the latest session again.
export function initProgress(api) {
  const chart = byId('chart');
  const svg = byId('chart-svg');
  const tooltip = byId('chart-tooltip');
  const status = byId('progress-status');
  const filter = byId('progress-level');
  const pager = initPager('session', drawSessions);
  let sessions = []; // all of them, newest first
  let scope = ''; // what is drawn: a level, 'code', '' for all prose or 'text:' and an id
  let chosen = null; // the scope the user picked since opening the screen
  let recent = []; // the sessions in the chart, oldest first
  let model = null;
  let crosshair = null;
  let shown = -1; // the session in the tooltip
  let latest = 0;

  function shape(name, attributes, text = '') {
    const node = document.createElementNS(svg.namespaceURI, name);
    for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, value);
    node.textContent = text;
    return node;
  }

  function hide() {
    shown = -1;
    tooltip.hidden = true;
    crosshair?.setAttribute('visibility', 'hidden');
  }

  function show(index) {
    if (!model) return;
    shown = index;
    const x = model.xs[index];
    crosshair.setAttribute('x1', x);
    crosshair.setAttribute('x2', x);
    crosshair.setAttribute('visibility', 'visible');
    const session = recent[index];
    tooltip.replaceChildren(
      element('strong', `${round1(session.wpm)} WPM, ${session.accuracy}% accuracy`),
      element('span', formatDate(session.date)),
      element('span', session.title),
    );
    tooltip.hidden = false;
    // Beside the crosshair, on the side with more room.
    const after = x < model.width / 2;
    tooltip.style.left = after ? `${x + 12}px` : '';
    tooltip.style.right = after ? '' : `${model.width - x + 12}px`;
  }

  function draw() {
    const width = chart.clientWidth;
    if (!width || recent.length === 0) return; // not visible; drawn when it is
    model = chartModel(recent, width);
    const nodes = [];
    for (const panel of model.panels) {
      nodes.push(shape('text', { x: 0, y: panel.top - 12, class: 'title' }, panel.title));
      for (const tick of panel.ticks) {
        nodes.push(
          shape('line', { x1: model.left, x2: model.right, y1: tick.y, y2: tick.y, class: 'grid' }),
          shape('text', { x: model.left - 8, y: tick.y + 4, class: 'tick' }, tick.label),
        );
      }
      const end = panel.points.at(-1);
      nodes.push(
        shape('path', { d: panel.path, class: `line ${panel.key}` }),
        ...panel.points.map((p) => shape('circle', { cx: p.x, cy: p.y, r: 4, class: `dot ${panel.key}` })),
        shape('text', { x: end.x + 10, y: end.y + 5, class: 'last' }, panel.last),
      );
    }
    for (const { x, label } of model.xLabels) {
      nodes.push(shape('text', { x, y: model.height - 6, class: 'day' }, label));
    }
    crosshair = shape('line', { y1: model.panels[0].top, y2: model.panels.at(-1).bottom, class: 'crosshair' });
    svg.setAttribute('height', model.height);
    svg.setAttribute('viewBox', `0 0 ${model.width} ${model.height}`);
    svg.replaceChildren(crosshair, ...nodes);
    hide();
  }

  function drawSessions() {
    fillRows('session-rows', pager.show(sessions).map(sessionRow));
  }

  function renderSummary(stats) {
    byId('stats-wpm').textContent = stats.counted ? stats.avgWpm : '-';
    byId('stats-best').textContent = stats.counted ? stats.bestWpm : '-';
    byId('stats-accuracy').textContent = stats.counted ? `${stats.avgAccuracy}%` : '-';
    byId('stats-sessions').textContent = stats.sessions.toLocaleString('en-US');
    byId('stats-time').textContent = formatDuration(stats.seconds);
    const trend = trendText(stats.trend);
    byId('stats-trend').textContent = trend;
    byId('stats-trend').hidden = !trend;
  }

  function renderWeak(stats) {
    // Sessions of older versions did not count how often a key came up.
    const ranked = recent.some((session) => session.keyStats);
    const later = 'Starts with your next session';
    showLines(byId('progress-keys'), stats.weakKeys.map(weakKeyText), ranked ? 'None' : later);
    showLines(byId('progress-slow'), stats.slowKeys.map((key) => slowKeyText(key, stats.avgKeyMs)), ranked ? 'None yet' : later);
    showLines(byId('progress-words'), stats.weakWords.map(({ name, errors }) => errorsText(name, errors)));
  }

  // The texts that can be chosen, below the levels.
  function listTexts(texts) {
    filter.querySelector('optgroup')?.remove();
    if (texts.length === 0) return;
    const group = document.createElement('optgroup');
    group.label = 'One text';
    group.append(...texts.map(({ id, label }) => new Option(label, `text:${id}`)));
    filter.append(group);
  }

  // all: every session, oldest first. text: the one chosen, of practisedTexts, if any.
  // stats: of the level, or summaryOf the text. help: the keyboard help the numbers are of.
  function render(all, stats, text, help) {
    const shown = text ? text.sessions : all;
    recent = (text ? shown.filter(isFull) : counted(all, scope, help)).slice(-RECENT);
    const checks = checksOf(all).filter((session) => helpOf(session) === help);
    const note = text ? '' : keyboardNote(all, scope, help, KEYBOARD_HELPS);
    byId('progress-keyboard').textContent = note;
    byId('progress-keyboard').hidden = !note;
    const predictions = predictionText(all);
    byId('progress-empty').hidden = all.length > 0;
    byId('progress-content').hidden = all.length === 0;
    byId('progress-counted').hidden = recent.length === 0;
    // Of one text, only its own numbers are shown.
    byId('stats-sessions-label').textContent = text ? 'Sessions' : 'All sessions';
    byId('progress-level-note').hidden = Boolean(text);
    byId('text-progress').hidden = !text;
    byId('progress-none').hidden = Boolean(text) || recent.length > 0;
    byId('progress-weak').hidden = Boolean(text);
    byId('progress-checks').hidden = Boolean(text) || checks.length === 0;
    byId('predictions').hidden = Boolean(text) || !predictions;
    byId('progress-drilled').hidden = Boolean(text) || stats.drilled.length === 0;
    if (text) {
      showLines(byId('text-progress'), textLines(shown));
    } else {
      renderWeak(stats);
      byId('predictions').textContent = predictions;
      showLines(byId('drilled-keys'), stats.drilled.map(drilledText));
      fillRows('check-rows', checks.map(checkRow));
    }
    byId('sessions-caption').textContent = `${text ? 'Sessions of this text' : 'All sessions'}, newest first`;
    sessions = shown.toReversed();
    drawSessions();
    draw();
  }

  chart.addEventListener('pointermove', (event) => {
    if (model) show(nearestIndex(model.xs, event.clientX - svg.getBoundingClientRect().left));
  });
  chart.addEventListener('pointerleave', hide);
  // Only keyboard focus: a click also focuses, and must keep the session under the pointer.
  chart.addEventListener('focus', () => {
    if (chart.matches(':focus-visible')) show(recent.length - 1);
  });
  chart.addEventListener('blur', hide);
  chart.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') hide();
    const index = stepIndex(event.key, shown < 0 ? recent.length - 1 : shown, recent.length);
    if (index === null) return;
    event.preventDefault(); // Home and End would scroll the page
    show(index);
  });
  new ResizeObserver(draw).observe(chart);

  async function refresh(opened = false) {
    if (opened) {
      chosen = null;
      pager.first(); // the newest sessions
    }
    const request = ++latest;
    try {
      const data = await api.getData();
      const all = byDate(data.sessions ?? []);
      const texts = practisedTexts(data.texts ?? [], all);
      let next = chosen ?? latestScope(all);
      const text = texts.find(({ id }) => next === `text:${id}`);
      if (next.startsWith('text:') && !text) next = latestScope(all); // it was deleted
      const help = keyboardHelp(document.cookie);
      const stats = text ? summaryOf(text.sessions) : await api.getStats(next, help);
      if (request !== latest) return;
      scope = next;
      showStatus(status, '');
      listTexts(texts);
      renderSummary(stats);
      render(all, stats, text, help);
    } catch (error) {
      if (request !== latest) return;
      showStatus(status, error.message, true); // what was drawn stays
    }
    filter.value = scope;
  }

  filter.addEventListener('change', () => {
    chosen = filter.value;
    pager.first(); // the table may have other sessions now
    refresh();
  });
  return refresh;
}
