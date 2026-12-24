// DOM code of the pages of a long list: the size, the range and the two buttons.
import { preferenceCookie, readPreference } from './prefs.js';
import { pageOf, pageWith } from './review.js';

const byId = (id) => document.getElementById(id);

// name: 'library' for #library-pager, #library-size and so on. redraw is called when the
// user turns the page or changes the size, and has to call show again.
export function initPager(name, redraw) {
  const box = byId(`${name}-pager`);
  const size = byId(`${name}-size`);
  const range = byId(`${name}-range`);
  const previous = byId(`${name}-previous`);
  const next = byId(`${name}-next`);
  const preference = `dpt-${name}-size`;
  let page = 0;

  const saved = readPreference(document.cookie, preference);
  if ([...size.options].some((option) => option.value === saved)) size.value = saved;

  size.addEventListener('change', () => {
    document.cookie = preferenceCookie(preference, size.value);
    page = 0;
    redraw();
  });

  // At the last page the button turns off, which would drop the keyboard focus.
  function turn(step, button, other) {
    page += step;
    redraw();
    if (button.disabled) other.focus();
  }
  previous.addEventListener('click', () => turn(-1, previous, next));
  next.addEventListener('click', () => turn(1, next, previous));

  return {
    // Draws the controls, and returns the items of the current page.
    show(items) {
      const shown = pageOf(items, page, Number(size.value));
      page = shown.page;
      // One page of the smallest size needs no controls.
      box.hidden = items.length <= Number(size.options[0].value);
      range.textContent = shown.range;
      previous.disabled = page === 0;
      next.disabled = page === shown.pages - 1;
      return shown.items;
    },
    first() {
      page = 0;
    },
    // Goes to the page of the item with this id.
    goTo(items, id) {
      page = pageWith(items, id, Number(size.value));
    },
  };
}
