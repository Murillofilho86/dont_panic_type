// DOM code of the status lines.
import { formatTime } from './engine.js';

export function showStatus(element, message, isError = false) {
  element.classList.toggle('error', isError);
  element.textContent = isError ? `Error: ${message}` : message;
}

// Shows that a call is still running: the message, and a clock next to it. The clock
// is outside the live region, so screen readers are not told every second. Returns stop().
export function showRunning(element, clock, message) {
  const began = Date.now();
  const tick = () => { clock.textContent = formatTime((Date.now() - began) / 1000); };
  showStatus(element, message);
  tick();
  const timer = setInterval(tick, 1000);
  return () => {
    clearInterval(timer);
    clock.textContent = '';
  };
}
