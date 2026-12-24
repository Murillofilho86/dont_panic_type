// Tells when Caps Lock goes on or off. The browser only reports it with the key
// events, so a change made elsewhere shows at the next key.
export function watchCapsLock(target, onChange) {
  let on = false;
  let wasOn = false; // when the Caps Lock key went down

  function update(event) {
    if (!event.getModifierState) return; // autofill sends plain events
    let now = event.getModifierState('CapsLock');
    // On Linux the events of the key itself carry the state from before them: when it
    // is turned off, both say "on". So it is on only if it was off as the key went down.
    if (event.key === 'CapsLock') {
      if (event.type === 'keydown') {
        if (!event.repeat) wasOn = now;
        return;
      }
      now = now && !wasOn;
    }
    if (now === on) return;
    on = now;
    onChange(on);
  }

  target.addEventListener('keydown', update);
  target.addEventListener('keyup', update);
}
