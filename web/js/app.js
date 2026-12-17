import { createApi } from './api.js';
import { PAGES, pageFromHash } from './logic.js';
import { initPractice } from './practice.js';
import { initTexts } from './texts.js';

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
}

const api = createApi();
const practice = initPractice(api);
window.addEventListener('hashchange', showPage);
showPage();
initTexts(api, (item) => {
  const error = practice.load(item);
  if (error) return error;
  location.hash = 'practice';
  showPage(); // now, not on hashchange: a hidden field cannot be focused
  window.scrollTo(0, 0);
  practice.focus();
  return '';
});
