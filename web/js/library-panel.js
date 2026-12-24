// DOM code of the library: a tab for each kind of text, and the texts of the chosen
// tab in pages. User text is only inserted with textContent.
import { preview } from './logic.js';
import { preferenceCookie, readPreference } from './prefs.js';
import { stepIndex } from './progress.js';
import { details, groupTexts, pageOf, pageWith } from './review.js';

const byId = (id) => document.getElementById(id);
const SIZE_PREFERENCE = 'dpt-library-size';

function itemButton(label, text, onClick) {
  const button = document.createElement('button');
  button.type = 'button';
  button.textContent = label;
  button.setAttribute('aria-label', `${label} ${text.title}`);
  button.addEventListener('click', () => onClick(text, button));
  return button;
}

// The callbacks receive the text; onDelete and onPlan also get their button. planLine
// says where a text is in the interview plan, or ''.
export function initLibrary({ onDelete, onReview, onPractice, onPlan, planLine }) {
  const tabs = byId('library-tabs');
  const panel = byId('library');
  const size = byId('library-size');
  const previous = byId('library-previous');
  const next = byId('library-next');
  let groups = [];
  let kind = ''; // of the chosen tab
  let page = 0;

  const saved = readPreference(document.cookie, SIZE_PREFERENCE);
  if ([...size.options].some((option) => option.value === saved)) size.value = saved;

  function libraryItem(text) {
    const item = document.createElement('li');
    const info = document.createElement('div');
    info.className = 'library-text';
    const title = document.createElement('h3');
    title.textContent = text.title;
    const about = document.createElement('span');
    about.className = 'details';
    about.textContent = details(text);
    const planned = document.createElement('span');
    planned.className = 'details plan';
    planned.textContent = [planLine(text), text.cameUp && 'Came up in an interview'].filter(Boolean).join(' · ');
    const body = document.createElement('p');
    body.textContent = preview(text.body);
    info.append(title, about, planned, body);
    const plan = itemButton(text.plan?.on ? 'Remove from plan' : 'Add to plan', text, onPlan);
    plan.dataset.plan = text.id;
    item.append(
      info,
      itemButton('Delete', text, onDelete),
      plan,
      itemButton('Review', text, onReview),
      itemButton('Practice', text, onPractice),
    );
    return item;
  }

  function libraryTab(group, index) {
    const tab = document.createElement('button');
    const chosen = group.kind === kind;
    tab.type = 'button';
    tab.id = `library-tab-${index}`;
    tab.setAttribute('role', 'tab');
    tab.setAttribute('aria-controls', 'library');
    tab.setAttribute('aria-selected', String(chosen));
    tab.tabIndex = chosen ? 0 : -1; // the arrow keys reach the others
    tab.textContent = `${group.title} (${group.texts.length})`;
    tab.addEventListener('click', () => choose(index));
    return tab;
  }

  function draw() {
    const index = Math.max(groups.findIndex((group) => group.kind === kind), 0);
    const group = groups[index] ?? { kind: '', texts: [] };
    kind = group.kind;
    const shown = pageOf(group.texts, page, Number(size.value));
    page = shown.page;
    tabs.replaceChildren(...groups.map(libraryTab));
    tabs.hidden = panel.hidden = groups.length === 0;
    panel.setAttribute('aria-labelledby', `library-tab-${index}`);
    panel.querySelector('ul').replaceChildren(...shown.items.map(libraryItem));
    // One page of the smallest size needs no controls.
    byId('library-pager').hidden = group.texts.length <= Number(size.options[0].value);
    byId('library-range').textContent = shown.range;
    previous.disabled = page === 0;
    next.disabled = page === shown.pages - 1;
  }

  function choose(index) {
    kind = groups[index].kind;
    page = 0;
    draw();
    tabs.children[index].focus(); // the tabs were drawn again
  }

  tabs.addEventListener('keydown', (event) => {
    const index = stepIndex(event.key, groups.findIndex((group) => group.kind === kind), groups.length);
    if (index === null) return;
    event.preventDefault(); // Home and End would scroll the page
    choose(index);
  });

  size.addEventListener('change', () => {
    document.cookie = preferenceCookie(SIZE_PREFERENCE, size.value);
    page = 0;
    draw();
  });

  // At the last page the button turns off, which would drop the keyboard focus.
  function turn(step, button, other) {
    page += step;
    draw();
    if (button.disabled) other.focus();
  }
  previous.addEventListener('click', () => turn(-1, previous, next));
  next.addEventListener('click', () => turn(1, next, previous));

  return {
    // The list was drawn again: back to the button that was used.
    focusPlan(id) {
      panel.querySelector(`[data-plan="${CSS.escape(id)}"]`)?.focus();
    },
    // Shows the texts. If one was just saved, goes to its tab and page.
    render(texts, savedText) {
      groups = groupTexts(texts);
      if (savedText) {
        kind = savedText.kind || 'own';
        const members = groups.find((group) => group.kind === kind).texts;
        page = pageWith(members, savedText.id, Number(size.value));
      }
      draw();
    },
  };
}
