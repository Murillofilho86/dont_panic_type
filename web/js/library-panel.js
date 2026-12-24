// DOM code of the library: a tab for each kind of text, and the texts of the chosen
// tab in pages. User text is only inserted with textContent.
import { preview } from './logic.js';
import { initPager } from './pager.js';
import { stepIndex } from './progress.js';
import { details, groupTexts } from './review.js';

const byId = (id) => document.getElementById(id);

function itemButton(label, text, onClick) {
  const button = document.createElement('button');
  button.type = 'button';
  button.textContent = label;
  button.setAttribute('aria-label', `${label} ${text.title}`);
  button.addEventListener('click', () => onClick(text, button));
  return button;
}

// The callbacks receive the text; onDelete and onPlan also get their button. planLine
// says where a text is in the interview plan, or '', and isNew whether it was never
// practised.
export function initLibrary({ onDelete, onReview, onPractice, onPlan, planLine, isNew }) {
  const tabs = byId('library-tabs');
  const panel = byId('library');
  const pager = initPager('library', draw);
  let groups = [];
  let kind = ''; // of the chosen tab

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
    if (isNew(text)) {
      // The color of the border is not the only sign.
      const mark = document.createElement('span');
      mark.className = 'unpractised-mark';
      mark.textContent = 'Not practiced yet';
      about.after(mark);
      item.className = 'unpractised';
    }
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
    const shown = pager.show(group.texts);
    tabs.replaceChildren(...groups.map(libraryTab));
    tabs.hidden = panel.hidden = groups.length === 0;
    panel.setAttribute('aria-labelledby', `library-tab-${index}`);
    panel.querySelector('ul').replaceChildren(...shown.map(libraryItem));
  }

  function choose(index) {
    kind = groups[index].kind;
    pager.first();
    draw();
    tabs.children[index].focus(); // the tabs were drawn again
  }

  tabs.addEventListener('keydown', (event) => {
    const index = stepIndex(event.key, groups.findIndex((group) => group.kind === kind), groups.length);
    if (index === null) return;
    event.preventDefault(); // Home and End would scroll the page
    choose(index);
  });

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
        pager.goTo(members, savedText.id);
      }
      draw();
    },
  };
}
