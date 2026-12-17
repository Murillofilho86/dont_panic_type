// Layout detection on the browser side (SPEC 3.4). Pure: the sources are passed in.
import { LAYOUT_NAMES } from './layouts.js';

export const CHOICES = ['auto', ...Object.keys(LAYOUT_NAMES)];

const SOURCE_NAMES = { hyprland: 'Hyprland', x11: 'X11', localectl: 'localectl', browser: 'the browser' };

// Recognizes a layout from navigator.keyboard.getLayoutMap(), or returns ''.
export function classifyLayoutMap(map) {
  if (map.get('KeyQ') !== 'q') return '';
  const semicolon = map.get('Semicolon');
  const backslash = map.get('Backslash');
  // Portuguese (Portugal) also has a c with cedilla there, but not this bracket.
  if (semicolon === 'ç') return backslash === ']' ? 'abnt2' : '';
  if (semicolon !== ';' || map.get('BracketLeft') !== '[' || backslash !== '\\') return '';
  const quote = map.get('Quote');
  if (quote === "'") return 'us';
  // A dead key is reported as "Dead", as its accent, or not at all.
  return [undefined, 'Dead', '´', '́'].includes(quote) ? 'us-intl' : '';
}

// Asks the server, then the browser. The source is '' when neither knows.
export async function detectLayout(askServer, askBrowser) {
  try {
    const { layout, source, noDeadKeys } = await askServer();
    if (Object.hasOwn(LAYOUT_NAMES, layout)) return { layout, source, ...(noDeadKeys && { noDeadKeys }) };
  } catch {
    // The browser may still know.
  }
  try {
    const map = await askBrowser();
    const layout = map ? classifyLayoutMap(map) : '';
    if (layout) return { layout, source: 'browser' };
  } catch {
    // Not supported or not allowed.
  }
  return { layout: 'us', source: '' };
}

// Tells the user which layout is in effect and why. detected is null while detecting.
export function layoutMessage(choice, detected) {
  if (choice !== 'auto') return `${LAYOUT_NAMES[choice]} layout, chosen by you.`;
  if (!detected) return 'Detecting the keyboard layout...';
  if (!detected.source) return 'No supported layout detected, using US. Choose yours in the list.';
  return `${LAYOUT_NAMES[detected.layout]} layout, detected by ${SOURCE_NAMES[detected.source] ?? detected.source}.`;
}
