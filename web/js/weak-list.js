// DOM code of a list of weak keys or words, used by the result and the Progress screen.
import { weakest } from './engine.js';

export function showWeak(list, counts, label) {
  const entries = weakest(counts).map(([name, count]) => {
    const item = document.createElement('li');
    item.textContent = `${label(name)}: ${count} ${count === 1 ? 'error' : 'errors'}`;
    return item;
  });
  if (entries.length === 0) {
    const none = document.createElement('li');
    none.textContent = 'None';
    entries.push(none);
  }
  list.replaceChildren(...entries);
}
