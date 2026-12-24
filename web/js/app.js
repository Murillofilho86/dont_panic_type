import { createApi } from './api.js';
import { initCheck } from './check-panel.js';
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
  // There may be new sessions.
  if (current === 'progress') refreshProgress(true);
  if (current === 'texts') {
    refreshCheck();
    refreshPlan();
  }
}

// Opens the Practice screen with a text. Returns an error message or ''.
function startPractice(item) {
  const error = practice.load(item);
  if (error) return error;
  location.hash = 'practice';
  showPage(); // now, not on hashchange: a hidden field cannot be focused
  window.scrollTo(0, 0);
  practice.focus();
  return '';
}

// Opens a text of the plan in the stage it has reached. item: of /api/today.
async function startReview({ id, stage }) {
  try {
    const text = (await api.getData()).texts.find((other) => other.id === id);
    if (!text) return 'This text is no longer in the library.';
    return startPractice({ ...text, stage, fromToday: true });
  } catch (error) {
    return error.message;
  }
}

const api = createApi();
const status = api.getStatus().catch(() => null);
// Resolves to the reason why the LLM actions are off, or ''.
const availability = status.then(unavailableReason);
status.then((answer) => {
  for (const id of ['cv-recipient', 'points-recipient']) document.getElementById(id).textContent = recipientName(answer);
});
const refreshProgress = initProgress(api);
const practice = initPractice(api, availability, () => {
  // The save may end after the user has moved on to another screen.
  if (!document.getElementById('page-progress').hidden) refreshProgress();
  if (!document.getElementById('page-texts').hidden) {
    refreshCheck();
    refreshPlan();
  }
}, startReview);
const refreshCheck = initCheck(api, startPractice);
const refreshPlan = initTexts(api, availability, { startPractice, startReview });
loadFonts((path) => fetch(path), document);
followTheme(api.getTheme, document.documentElement, window);
window.addEventListener('hashchange', showPage);
showPage();
