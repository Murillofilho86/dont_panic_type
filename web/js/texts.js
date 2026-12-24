// DOM code of the Texts screen: the résumé, the library and the built-in passages.
// User text is only inserted with textContent or value.
import { drillItem } from './drill.js';
import { initGenerate } from './generate-panel.js';
import { resumeError } from './llm.js';
import { initLibrary } from './library-panel.js';
import { cvCounter, cvError, isResumeFile } from './logic.js';
import { LEVELS, pickPassage } from './passages.js';
import { initToday } from './today-panel.js';
import { planText } from './today.js';
import { initReview } from './review-panel.js';
import { generatedEntry, practisedBy, upsert } from './review.js';
import { showStatus } from './status.js';

const byId = (id) => document.getElementById(id);

// startPractice opens the Practice screen with a text, of which only title and body
// are required, and startReview with a planned one; both return an error message or
// ''. Returns refreshPlan(), which reads the interview plan again.
export function initTexts(api, availability, { startPractice, startReview }) {
  const cv = byId('cv');
  const cvFields = byId('cv-fields');
  const cvStatus = byId('cv-status');
  const libraryStatus = byId('library-status');
  let texts = [];
  let savedCv = null; // unknown until loaded
  let loaded = false;
  let practised = null; // says whether a text was practised; unknown until loaded
  let lastPassage = '';
  let report = { due: [], later: [], addPoints: [], daysLeft: null }; // the plan, as last read

  // Opens a drill built here from the saved sessions and texts, without the LLM.
  async function startDrill(fromToday) {
    try {
      const [stats, data] = await Promise.all([api.getStats(), api.getData()]);
      const item = drillItem(stats, data.texts ?? []);
      return item ? startPractice({ ...item, fromToday })
        : 'No key stands out yet: finish a session with mistakes first.';
    } catch (error) {
      return error.message;
    }
  }

  byId('drill-practice').addEventListener('click', async () => {
    const problem = await startDrill(false);
    showStatus(byId('drill-status'), problem, Boolean(problem));
  });

  const today = initToday(api, {
    startDrill: () => startDrill(true),
    startReview,
    startPractice,
    addPoints({ id }) {
      const text = texts.find((other) => other.id === id);
      if (!text) return 'This text is no longer in the library.';
      if (review.open(text)) review.focusPoints();
      return '';
    },
    onChange: refreshPlan,
    onText(saved) {
      texts = upsert(texts, saved);
      library.render(texts);
    },
  });

  const review = initReview(api, {
    availability,
    startPractice,
    onSaved(saved) {
      texts = upsert(texts, saved);
      renderLibrary('', saved);
      refreshPlan(); // its title may be in Today
    },
  });

  const library = initLibrary({
    onDelete: deleteText,
    onReview(text) {
      if (review.open(text)) byId('review-heading').focus();
    },
    onPractice(text) {
      const error = startPractice(text);
      if (error) showStatus(libraryStatus, error, true);
    },
    onPlan: togglePlan,
    planLine: (text) => planText(text.id, report),
    isNew: (text) => practised !== null && !practised(text),
  });

  async function refreshPlan() {
    const next = await today();
    if (!next) return; // it failed, and said so; what was shown stays
    report = next;
    practised = practisedBy(next.sessions);
    library.render(texts);
  }

  async function togglePlan(text, button) {
    button.disabled = true;
    try {
      texts = upsert(texts, await api.setPlan(text.id, !text.plan?.on));
    } catch (error) {
      button.disabled = false;
      button.focus();
      showStatus(libraryStatus, error.message, true);
      return;
    }
    showStatus(libraryStatus, '');
    await refreshPlan();
    library.focusPlan(text.id);
  }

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
    renderLibrary('', saved);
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

  function renderLibrary(message = '', saved = null) {
    library.render(texts, saved);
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
    refreshPlan();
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
    startPractice({ kind: 'builtin', level, title: `${LEVELS[level]}: ${passage.title}`, body: passage.body });
  });

  async function load() {
    try {
      const data = await api.getData();
      // A text saved while loading may already be in the response.
      const known = new Set((data.texts ?? []).map((text) => text.id));
      texts = [...(data.texts ?? []), ...texts.filter((text) => !known.has(text.id))];
      cv.value = data.cv ?? '';
      savedCv = cv.value; // as the field holds it, with "\n" line breaks
      practised = practisedBy(data.sessions ?? []);
      loaded = true;
      cvFields.disabled = false; // stays disabled on failure, so a stored résumé is not overwritten
      updateCount();
      renderLibrary();
      refreshPlan();
    } catch (error) {
      showStatus(libraryStatus, `${error.message} Reload the page to try again.`, true);
      showStatus(cvStatus, 'The saved résumé could not be loaded.', true);
    }
  }

  updateCount();
  load();
  return refreshPlan;
}
