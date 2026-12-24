// DOM code of the Review panel: title, editable text, prose or code, practice and save.
import { inputError, unavailableReason } from './llm.js';
import { textError } from './logic.js';
import { describe, entryOf, isDirty, isOwn, newEntry, savePlan, tidyBody } from './review.js';
import { showRunning, showStatus } from './status.js';

const byId = (id) => document.getElementById(id);

// startPractice returns an error message or ''. onSaved receives the saved library
// text. availability resolves to the reason why the LLM actions are off, or ''.
export function initReview(api, { availability, startPractice, onSaved }) {
  const fields = byId('text-fields');
  const title = byId('text-title');
  const body = byId('text-body');
  const code = byId('text-code');
  const points = byId('text-points');
  const suggestButton = byId('points-suggest');
  const pointsStatus = byId('points-status');
  const status = byId('text-status');
  let off = unavailableReason();
  let suggesting = false;
  let entry = newEntry();
  let pending = null; // a generated text kept back to protect unsaved edits

  function draft() {
    const kind = isOwn(entry) ? (code.checked ? 'code' : 'own') : entry.kind;
    // Code has no key points: it is not said aloud.
    return { title: title.value, body: body.value, kind, points: kind === 'code' ? '' : points.value };
  }
  const dirty = () => isDirty(entry, draft());

  function describeState() {
    body.classList.toggle('code', draft().kind === 'code');
    byId('points-row').hidden = draft().kind === 'code';
    let message = dirty() ? 'New text, not in the library yet.' : 'Type or paste your own text, or generate one.';
    if (entry.id) {
      const saved = dirty() ? 'Unsaved changes: saving updates this library entry.' : 'Saved in the library.';
      message = `${describe(entry)}. ${saved}`;
    }
    const state = byId('review-state');
    // Rewriting the same text would make screen readers repeat it.
    if (state.textContent !== message) state.textContent = message;
  }

  function setPending(next) {
    pending = next;
    byId('review-pending').hidden = !next;
    byId('review-pending-title').textContent = next?.title ?? '';
  }

  function show(next) {
    entry = next;
    title.value = next.title;
    body.value = next.body;
    points.value = next.points ?? '';
    if (!suggesting) showStatus(pointsStatus, '');
    code.checked = next.kind === 'code';
    byId('text-code-row').hidden = !isOwn(next);
    if (pending?.id === next.id) setPending(null);
    showStatus(status, '');
    describeState();
  }

  const mayDiscard = () => !dirty() || confirm('Discard the unsaved changes in Review?');

  function open(next) {
    if (!mayDiscard()) return false;
    show(entryOf(next));
    return true;
  }

  // Creates or updates the library entry if needed. Returns false if that failed.
  async function save(practising) {
    const before = entry;
    const plan = savePlan(before, draft(), practising);
    if (plan === 'none') return true;
    const error = textError(title.value, body.value);
    if (error) {
      showStatus(status, error, true);
      return false;
    }
    // Disabling drops the keyboard focus, so remember where it was.
    const focused = document.activeElement;
    fields.disabled = true; // no double submits
    showStatus(status, 'Saving...');
    try {
      const { kind, points: said } = draft();
      const [name, text] = [title.value.trim(), tidyBody(draft())];
      const saved = plan === 'create'
        ? await api.saveText(name, text, kind, said)
        : await api.updateText(before.id, name, text, kind, said);
      onSaved(saved);
      if (entry === before) show(entryOf(saved)); // unless another text was opened meanwhile
      showStatus(status, plan === 'create' ? 'Saved to the library.' : 'Changes saved.');
      return true;
    } catch (failure) {
      showStatus(status, failure.message, true);
      return false;
    } finally {
      fields.disabled = false;
      if (fields.contains(focused)) focused.focus();
    }
  }

  function updateSuggestButton() {
    suggestButton.disabled = Boolean(off || suggesting);
    byId('points-reason').textContent = off;
  }

  // Fills the field for the user to edit. Nothing is saved here.
  async function suggest() {
    const sent = body.value;
    const problem = inputError('points', sent);
    if (problem) {
      showStatus(pointsStatus, problem, true);
      return;
    }
    if (points.value.trim() && !confirm('Replace the key points in Review?')) return;
    suggesting = true;
    updateSuggestButton();
    const stop = showRunning(pointsStatus, byId('points-clock'), 'Writing key points...');
    try {
      const { text } = await api.generate('points', sent.trim());
      if (body.value.trim() !== sent.trim()) {
        showStatus(pointsStatus, 'The text changed, so the key points were dropped.');
      } else {
        points.value = text;
        describeState();
        showStatus(pointsStatus, 'Edit the key points, then save.');
      }
    } catch (error) {
      showStatus(pointsStatus, error.message, true);
    } finally {
      stop();
      suggesting = false;
      updateSuggestButton();
      if (document.activeElement === document.body && suggestButton.checkVisibility()) suggestButton.focus();
    }
  }

  suggestButton.addEventListener('click', suggest);
  availability.then((reason) => {
    off = reason;
    updateSuggestButton();
  });

  for (const field of [title, body, code, points]) {
    field.addEventListener('input', () => {
      showStatus(status, '');
      describeState();
    });
  }

  byId('text-form').addEventListener('submit', (event) => {
    event.preventDefault();
    if (savePlan(entry, draft(), false) === 'none') showStatus(status, 'No changes to save.');
    else save(false);
  });

  byId('text-practice').addEventListener('click', async () => {
    if (!body.value.trim()) {
      showStatus(status, 'Enter the text body.', true);
      return;
    }
    const { kind } = draft();
    const practised = {
      ...entry, kind, title: title.value.trim() || (kind === 'code' ? 'Own code' : 'Own text'), body: body.value,
      points: draft().points,
    };
    if (!await save(true)) return;
    const error = startPractice(practised);
    if (error) showStatus(status, error, true);
  });

  byId('text-new').addEventListener('click', () => {
    if (!mayDiscard()) return;
    show(newEntry());
    title.focus();
  });

  byId('review-open-pending').addEventListener('click', () => {
    if (open(pending)) byId('review-heading').focus(); // the button disappears
  });

  updateSuggestButton();
  describeState();

  return {
    open,
    focusPoints() {
      points.focus();
    },
    // Takes a generated text. Returns false, and keeps it aside, if edits would be lost.
    receive(text) {
      if (dirty()) {
        setPending(text);
        return false;
      }
      show(entryOf(text));
      return true;
    },
    // A text was deleted from the library.
    forget(id) {
      if (pending?.id === id) setPending(null);
      if (entry.id !== id) return;
      if (!dirty()) {
        show(newEntry());
        return;
      }
      const { kind } = draft();
      entry = newEntry();
      code.checked = kind === 'code';
      byId('text-code-row').hidden = false;
      describeState();
      showStatus(status, 'The library entry was deleted. Your unsaved changes are kept as a new text.');
    },
  };
}
