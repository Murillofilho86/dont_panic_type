// Turns the events of the hidden textarea into typed characters (SPEC 3.2).
//
// Dead keys arrive as compositions. Chromium fires the last input event before
// compositionend and Firefox after it. Ignoring input while composing, and always
// emptying the field when reading it, handles both without counting twice.
export function captureTyping(field, onChar) {
  let composing = false;

  function read() {
    const { value } = field;
    field.value = '';
    for (const char of value) {
      if (char !== '\n' && char !== '\r') onChar(char); // texts have no line breaks
    }
  }

  field.addEventListener('compositionstart', () => { composing = true; });
  field.addEventListener('compositionend', () => {
    composing = false;
    read();
  });
  field.addEventListener('input', (event) => {
    if (!composing && !event.isComposing) read();
  });
  for (const type of ['paste', 'drop']) {
    field.addEventListener(type, (event) => event.preventDefault());
  }

  return {
    reset() {
      composing = false;
      field.value = '';
    },
  };
}
