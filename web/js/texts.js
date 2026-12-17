// DOM code of the Texts screen. User text is only inserted with textContent or value.
import { cvCounter, cvError, isResumeFile, kindLabel, preview, textError } from './logic.js';
import { LEVELS, pickPassage } from './passages.js';

const byId = (id) => document.getElementById(id);

function showStatus(element, message, isError = false) {
  element.classList.toggle('error', isError);
  element.textContent = isError ? `Error: ${message}` : message;
}

// Disables the fields while the request runs, to prevent double submits.
async function submit(fields, status, action) {
  // Disabling drops the keyboard focus, so remember where it was.
  const focused = document.activeElement;
  fields.disabled = true;
  showStatus(status, 'Saving...');
  try {
    showStatus(status, await action());
  } catch (error) {
    showStatus(status, error.message, true);
  } finally {
    fields.disabled = false;
    if (fields.contains(focused)) focused.focus();
  }
}

// startPractice opens the Practice screen with {title, body}; it returns an error message or ''.
export async function initTexts(api, startPractice) {
  const cv = byId('cv');
  const cvFields = byId('cv-fields');
  const cvStatus = byId('cv-status');
  const textTitle = byId('text-title');
  const textBody = byId('text-body');
  const textStatus = byId('text-status');
  const library = byId('library');
  const libraryStatus = byId('library-status');
  let texts = [];
  let loaded = false;
  let lastPassage = '';

  function updateCount() {
    const { label, over } = cvCounter(cv.value);
    byId('cv-count').textContent = label;
    byId('cv-count').classList.toggle('over', over);
  }

  function libraryItem(text) {
    const item = document.createElement('li');
    const info = document.createElement('div');
    info.className = 'library-text';
    const title = document.createElement('h3');
    title.textContent = text.title;
    const kind = document.createElement('span');
    kind.className = 'kind';
    kind.textContent = kindLabel(text.kind);
    const body = document.createElement('p');
    body.textContent = preview(text.body);
    info.append(title, kind, body);

    const remove = document.createElement('button');
    remove.type = 'button';
    remove.textContent = 'Delete';
    remove.setAttribute('aria-label', `Delete ${text.title}`);
    remove.addEventListener('click', () => deleteText(text, remove));

    const practice = document.createElement('button');
    practice.type = 'button';
    practice.textContent = 'Practice';
    practice.setAttribute('aria-label', `Practice ${text.title}`);
    practice.addEventListener('click', () => {
      const error = startPractice(text);
      if (error) showStatus(libraryStatus, error, true);
    });
    item.append(info, remove, practice);
    return item;
  }

  function renderLibrary(message = '') {
    library.replaceChildren(...texts.map(libraryItem));
    // Before the first load the list is incomplete, so do not call it empty.
    const empty = loaded && texts.length === 0 ? 'Your library is empty.' : '';
    showStatus(libraryStatus, [message, empty].filter(Boolean).join(' '));
  }

  async function deleteText(text, button) {
    if (!confirm(`Delete "${text.title}" from the library?`)) return;
    button.disabled = true;
    try {
      await api.deleteText(text.id);
    } catch (error) {
      button.disabled = false;
      button.focus();
      showStatus(libraryStatus, error.message, true);
      return;
    }
    texts = texts.filter((other) => other.id !== text.id);
    renderLibrary('Text deleted.');
    byId('library-heading').focus();
  }

  cv.addEventListener('input', () => {
    updateCount();
    showStatus(cvStatus, '');
  });

  byId('cv-file').addEventListener('change', async (event) => {
    const [file] = event.target.files;
    if (!file) return;
    if (!isResumeFile(file.name)) {
      showStatus(cvStatus, 'Choose a .txt or .md file.', true);
    } else {
      try {
        cv.value = await file.text();
        updateCount();
        showStatus(cvStatus, 'File loaded but not saved yet. Review it, then save.');
      } catch {
        showStatus(cvStatus, 'The file could not be read.', true);
      }
    }
    event.target.value = ''; // lets the same file be chosen again
  });

  byId('cv-form').addEventListener('submit', (event) => {
    event.preventDefault();
    const error = cvError(cv.value);
    if (error) {
      showStatus(cvStatus, error, true);
      return;
    }
    submit(cvFields, cvStatus, async () => {
      await api.saveCv(cv.value);
      return 'Résumé saved.';
    });
  });

  byId('text-form').addEventListener('submit', (event) => {
    event.preventDefault();
    const error = textError(textTitle.value, textBody.value);
    if (error) {
      showStatus(textStatus, error, true);
      return;
    }
    submit(byId('text-fields'), textStatus, async () => {
      const saved = await api.saveText(textTitle.value.trim(), textBody.value.trim());
      texts.push(saved);
      renderLibrary();
      textTitle.value = '';
      textBody.value = '';
      return 'Saved to the library.';
    });
  });

  byId('builtin-practice').addEventListener('click', () => {
    const level = byId('level').value;
    const passage = pickPassage(level, lastPassage);
    lastPassage = passage.title;
    startPractice({ title: `${LEVELS[level]}: ${passage.title}`, body: passage.body });
  });

  byId('text-practice').addEventListener('click', () => {
    if (!textBody.value.trim()) {
      showStatus(textStatus, 'Enter the text body.', true);
      return;
    }
    const error = startPractice({ title: textTitle.value.trim() || 'Own text', body: textBody.value });
    showStatus(textStatus, error, Boolean(error));
  });

  updateCount();
  try {
    const data = await api.getData();
    // A text saved while loading may already be in the response.
    const known = new Set((data.texts ?? []).map((text) => text.id));
    texts = [...(data.texts ?? []), ...texts.filter((text) => !known.has(text.id))];
    cv.value = data.cv ?? '';
    loaded = true;
    cvFields.disabled = false; // stays disabled on failure, so a stored résumé is not overwritten
    updateCount();
    renderLibrary();
  } catch (error) {
    showStatus(libraryStatus, `${error.message} Reload the page to try again.`, true);
    showStatus(cvStatus, 'The saved résumé could not be loaded.', true);
  }
}
