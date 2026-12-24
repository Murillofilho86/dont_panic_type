// DOM code of the Texts screen: the résumé, the library and the built-in passages.
// User text is only inserted with textContent or value.
import { initGenerate } from './generate-panel.js';
import { resumeError } from './llm.js';
import { cvCounter, cvError, isResumeFile, preview } from './logic.js';
import { LEVELS, pickPassage } from './passages.js';
import { initReview } from './review-panel.js';
import { details, generatedEntry, groupTexts, upsert } from './review.js';
import { showStatus } from './status.js';

const byId = (id) => document.getElementById(id);

// startPractice opens the Practice screen with a text, of which only title and body
// are required; it returns an error message or ''.
export async function initTexts(api, availability, startPractice) {
  const cv = byId('cv');
  const cvFields = byId('cv-fields');
  const cvStatus = byId('cv-status');
  const library = byId('library');
  const libraryStatus = byId('library-status');
  let texts = [];
  let savedCv = null; // unknown until loaded
  let loaded = false;
  let lastPassage = '';

  const review = initReview(api, {
    startPractice,
    onSaved(saved) {
      texts = upsert(texts, saved);
      renderLibrary();
    },
  });

  // Adds a generated text, already saved by the server, and opens it in Review.
  async function deliver(generated) {
    let saved;
    try {
      saved = (await api.getData()).texts.find((text) => text.id === generated.id);
    } catch {
      // the text itself is here, so it can still be reviewed
    }
    saved ??= generatedEntry({ ...generated, created: new Date().toISOString() });
    texts = upsert(texts, saved);
    renderLibrary();
    return review.receive(saved)
      ? 'Saved to the library and opened in Review.'
      : 'Saved to the library. Review has unsaved changes, so it was not replaced.';
  }

  initGenerate(api, availability, { resumeProblem: () => resumeError(cv.value, savedCv), deliver });

  function updateCount() {
    const { label, over } = cvCounter(cv.value);
    byId('cv-count').textContent = label;
    byId('cv-count').classList.toggle('over', over);
  }

  function itemButton(label, name, onClick) {
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = label;
    button.setAttribute('aria-label', name);
    button.addEventListener('click', () => onClick(button));
    return button;
  }

  function libraryItem(text) {
    const item = document.createElement('li');
    const info = document.createElement('div');
    info.className = 'library-text';
    const title = document.createElement('h4');
    title.textContent = text.title;
    const about = document.createElement('span');
    about.className = 'details';
    about.textContent = details(text);
    const body = document.createElement('p');
    body.textContent = preview(text.body);
    info.append(title, about, body);

    item.append(
      info,
      itemButton('Delete', `Delete ${text.title}`, (button) => deleteText(text, button)),
      itemButton('Review', `Review ${text.title}`, () => {
        if (review.open(text)) byId('review-heading').focus();
      }),
      itemButton('Practice', `Practice ${text.title}`, () => {
        const error = startPractice(text);
        if (error) showStatus(libraryStatus, error, true);
      }),
    );
    return item;
  }

  function libraryGroup({ title, texts: members }) {
    const group = document.createElement('section');
    group.className = 'library-group';
    const heading = document.createElement('h3');
    heading.textContent = `${title} (${members.length})`;
    const list = document.createElement('ul');
    list.className = 'library';
    list.append(...members.map(libraryItem));
    group.append(heading, list);
    return group;
  }

  function renderLibrary(message = '') {
    library.replaceChildren(...groupTexts(texts).map(libraryGroup));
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
    review.forget(text.id);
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

  byId('cv-form').addEventListener('submit', async (event) => {
    event.preventDefault();
    const value = cv.value;
    const error = cvError(value);
    if (error) {
      showStatus(cvStatus, error, true);
      return;
    }
    // Disabling drops the keyboard focus, so remember where it was.
    const focused = document.activeElement;
    cvFields.disabled = true; // no double submits
    showStatus(cvStatus, 'Saving...');
    try {
      await api.saveCv(value);
      savedCv = value;
      showStatus(cvStatus, 'Résumé saved.');
    } catch (failure) {
      showStatus(cvStatus, failure.message, true);
    } finally {
      cvFields.disabled = false;
      if (cvFields.contains(focused)) focused.focus();
    }
  });

  byId('builtin-practice').addEventListener('click', () => {
    const level = byId('level').value;
    const passage = pickPassage(level, lastPassage);
    lastPassage = passage.title;
    startPractice({ title: `${LEVELS[level]}: ${passage.title}`, body: passage.body });
  });

  updateCount();
  try {
    const data = await api.getData();
    // A text saved while loading may already be in the response.
    const known = new Set((data.texts ?? []).map((text) => text.id));
    texts = [...(data.texts ?? []), ...texts.filter((text) => !known.has(text.id))];
    cv.value = data.cv ?? '';
    savedCv = cv.value; // as the field holds it, with "\n" line breaks
    loaded = true;
    cvFields.disabled = false; // stays disabled on failure, so a stored résumé is not overwritten
    updateCount();
    renderLibrary();
  } catch (error) {
    showStatus(libraryStatus, `${error.message} Reload the page to try again.`, true);
    showStatus(cvStatus, 'The saved résumé could not be loaded.', true);
  }
}
