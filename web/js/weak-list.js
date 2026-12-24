// DOM code of the lists of weak keys and words, used by the result and the Progress screen.
import { weakest } from './engine.js';
import { errorsText } from './progress.js';

// none is shown when there are no lines.
export function showLines(list, lines, none = 'None') {
  list.replaceChildren(...(lines.length > 0 ? lines : [none]).map((line) => {
    const item = document.createElement('li');
    item.textContent = line;
    return item;
  }));
}

export function showWeak(list, counts, label) {
  showLines(list, weakest(counts).map(([name, count]) => errorsText(label(name), count)));
}
