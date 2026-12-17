// UI preferences are kept in cookies. localStorage belongs to one origin, and the
// app uses another port when its usual one is busy; cookies ignore the port.

export function readPreference(cookies, name) {
  const prefix = `${name}=`;
  const found = cookies.split('; ').find((part) => part.startsWith(prefix));
  return found ? found.slice(prefix.length) : '';
}

export const preferenceCookie = (name, value) => `${name}=${value}; Max-Age=31536000; Path=/; SameSite=Strict`;
