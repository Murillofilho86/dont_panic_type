import { createApi } from './api.js';
import { loadFonts } from './fonts.js';
import { recipientName, unavailableReason } from './llm.js';
import { PAGES, pageFromHash } from './logic.js';
import { initPractice } from './practice.js';
import { initProgress } from './progress-panel.js';
import { initTexts } from './texts.js';
import { followTheme } from './theme.js';

function showPage() {
  const current = pageFromHash(location.hash);
  document.body.dataset.page = current; // the Practice screen is more compact
  for (const page of PAGES) {
    document.getElementById(`page-${page}`).hidden = page !== current;
  }
  for (const link of document.querySelectorAll('[data-page]')) {
    if (link.dataset.page === current) link.setAttribute('aria-current', 'page');
    else link.removeAttribute('aria-current');
  }
  if (current === 'progress') refreshProgress(); // there may be new sessions
}

const api = createApi();
const status = api.getStatus().catch(() => null);
// Resolves to the reason why the LLM actions are off, or ''.
const availability = status.then(unavailableReason);
status.then((answer) => { document.getElementById('cv-recipient').textContent = recipientName(answer); });
const refreshProgress = initProgress(api);
const practice = initPractice(api, availability, () => {
  // The save may end after the user has moved on to the Progress screen.
  if (!document.getElementById('page-progress').hidden) refreshProgress();
});
loadFonts((path) => fetch(path), document);
followTheme(api.getTheme, document.documentElement, window);
window.addEventListener('hashchange', showPage);
showPage();
initTexts(api, availability, (item) => {
  const error = practice.load(item);
  if (error) return error;
  location.hash = 'practice';
  showPage(); // now, not on hashchange: a hidden field cannot be focused
  window.scrollTo(0, 0);
  practice.focus();
  return '';
});
