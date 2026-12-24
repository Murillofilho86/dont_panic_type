// DOM code of the LLM actions of the Texts screen. One generation runs at a time.
import { inputError, parseQuestions, usesResume, unavailableReason } from './llm.js';
import { showRunning, showStatus } from './status.js';

const byId = (id) => document.getElementById(id);

// availability resolves to the reason why generation is off, or ''.
// resumeProblem returns why the résumé cannot be used yet, or ''.
// deliver takes a generated practice text and resolves to the message to show.
export function initGenerate(api, availability, { resumeProblem, deliver }) {
  const columns = {
    level: {
      status: byId('level-status'),
      clock: byId('level-clock'),
      reason: byId('level-reason'),
      context: byId('level-context'),
      buttons: [byId('free-generate'), byId('topic-generate'), byId('drill-generate')],
    },
    code: {
      status: byId('code-status'),
      clock: byId('code-clock'),
      reason: byId('code-reason'),
      context: byId('code-context'),
      buttons: [byId('code-generate')],
    },
    interview: {
      status: byId('interview-status'),
      clock: byId('interview-clock'),
      reason: byId('interview-reason'),
      context: byId('interview-context'),
      buttons: [byId('questions-generate'), byId('answer-generate')],
    },
  };
  let off = unavailableReason();
  let busy = null; // the column that is generating

  function update() {
    for (const column of Object.values(columns)) {
      for (const button of column.buttons) button.disabled = Boolean(off || busy);
      column.reason.textContent = off || (busy && busy !== column ? 'Wait for the running generation to finish.' : '');
    }
  }

  async function run(column, button, { kind, input = '', level, message, done }) {
    if (off || busy) return;
    const problem = inputError(kind, input) || (usesResume(kind) ? resumeProblem() : '');
    if (problem) {
      showStatus(column.status, problem, true);
      return;
    }
    const context = column.context.value.trim();
    busy = column;
    update();
    for (const other of Object.values(columns)) showStatus(other.status, ''); // old news
    const stop = showRunning(column.status, column.clock, `${message} This can take up to 3 minutes.`);
    try {
      const result = await api.generate(kind, input.trim(), level, context);
      showStatus(column.status, await done({ ...result, context }));
    } catch (error) {
      showStatus(column.status, error.message, true);
    } finally {
      stop();
      busy = null;
      update();
      // Disabling the button dropped the focus; give it back if it went nowhere else.
      if (document.activeElement === document.body && button.checkVisibility()) button.focus();
    }
  }

  // Any practice text: the server has saved it already.
  function passage(column, button, request) {
    run(column, button, {
      ...request,
      done: ({ id, text, context }) => deliver({
        id, text, context, kind: request.kind, level: request.level, input: (request.input ?? '').trim(),
      }),
    });
  }

  function suggestion(question) {
    const item = document.createElement('li');
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = question;
    button.addEventListener('click', () => {
      byId('question').value = question;
      byId('question').focus();
    });
    item.append(button);
    return item;
  }

  byId('free-generate').addEventListener('click', (event) => {
    passage(columns.level, event.currentTarget, {
      kind: 'level', level: byId('level').value, message: 'Writing a passage...',
    });
  });

  byId('topic-form').addEventListener('submit', (event) => {
    event.preventDefault();
    passage(columns.level, byId('topic-generate'), {
      kind: 'topic', input: byId('topic').value, level: byId('level').value, message: 'Writing a passage...',
    });
  });

  byId('code-form').addEventListener('submit', (event) => {
    event.preventDefault();
    passage(columns.code, byId('code-generate'), {
      kind: 'code', input: byId('code-language').value, level: byId('code-level').value, message: 'Writing code...',
    });
  });

  // The server picks the weak keys and words from the saved sessions.
  byId('drill-generate').addEventListener('click', (event) => {
    passage(columns.level, event.currentTarget, {
      kind: 'drill', level: byId('level').value, message: 'Writing a drill...',
    });
  });

  byId('questions-form').addEventListener('submit', (event) => {
    event.preventDefault();
    run(columns.interview, byId('questions-generate'), {
      kind: 'questions',
      input: byId('role').value,
      level: byId('answer-level').value,
      message: 'Thinking of questions...',
      done({ text }) {
        const questions = parseQuestions(text);
        if (questions.length === 0) throw new Error('No questions came back. Try again.');
        byId('suggestions').replaceChildren(...questions.map(suggestion));
        return 'Pick a question below.';
      },
    });
  });

  byId('answer-form').addEventListener('submit', (event) => {
    event.preventDefault();
    passage(columns.interview, byId('answer-generate'), {
      kind: 'answer', input: byId('question').value, level: byId('answer-level').value, message: 'Writing your answer...',
    });
  });

  update();
  availability.then((reason) => {
    off = reason;
    update();
  });
}
