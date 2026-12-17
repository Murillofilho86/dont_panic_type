// DOM code of the layout selector: the manual choice, detection and what is shown about it.
import { CHOICES, detectLayout, layoutMessage } from './detect.js';
import { preferenceCookie, readPreference } from './prefs.js';

const byId = (id) => document.getElementById(id);
const PREFERENCE = 'dpt-layout';

// onChange receives the layout in effect and whether it has no dead keys. Returns detect(), which looks again.
export function initLayoutPicker(api, onChange) {
  const select = byId('layout');
  const status = byId('layout-status');
  const saved = readPreference(document.cookie, PREFERENCE);
  let choice = CHOICES.includes(saved) ? saved : 'auto';
  let detected = null;

  function apply() {
    const message = layoutMessage(choice, detected);
    // Rewriting the same text would make screen readers repeat it.
    if (status.textContent !== message) status.textContent = message;
    status.classList.toggle('warning', choice === 'auto' && detected?.source === '');
    const auto = choice === 'auto';
    onChange(auto ? detected?.layout ?? 'us' : choice, auto && Boolean(detected?.noDeadKeys));
  }

  async function detect() {
    if (choice !== 'auto') return;
    detected = await detectLayout(api.getLayout, () => navigator.keyboard?.getLayoutMap());
    apply();
  }

  select.value = choice;
  select.addEventListener('change', () => {
    choice = select.value;
    document.cookie = preferenceCookie(PREFERENCE, choice);
    apply();
    detect();
  });
  apply();
  detect();
  return { detect };
}
