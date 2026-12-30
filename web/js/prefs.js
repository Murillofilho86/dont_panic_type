// UI preferences are kept in cookies. localStorage belongs to one origin, and the
// app uses another port when its usual one is busy; cookies ignore the port.

export function readPreference(cookies, name) {
  const prefix = `${name}=`;
  const found = cookies.split('; ').find((part) => part.startsWith(prefix));
  return found ? found.slice(prefix.length) : '';
}

export const preferenceCookie = (name, value) => `${name}=${value}; Max-Age=31536000; Path=/; SameSite=Strict`;

// How much the on-screen keyboard helps while typing (SPEC 4.5): shown always, only after a
// wrong key, or never. It is the same word as `keyboard` of /api/stats.
export const KEYBOARD_PREFERENCE = 'dpt-keyboard';
export const KEYBOARD_HELPS = { always: 'Always', mistake: 'After a mistake', off: 'Off' };

export function keyboardHelp(cookies) {
  const saved = readPreference(cookies, KEYBOARD_PREFERENCE);
  return Object.hasOwn(KEYBOARD_HELPS, saved) ? saved : 'always';
}
