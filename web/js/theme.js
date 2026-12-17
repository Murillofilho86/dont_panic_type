// Omarchy theme following (SPEC 4.2): turns the colors of GET /api/theme into CSS
// custom properties laid over the default tokens. Gold is never themed.

// The tokens of the style sheet.
export const DEFAULTS = {
  background: '#1a1b26',
  'dark-background': '#13141c',
  'darker-background': '#0e0e14',
  'lighter-background': '#24283b',
  foreground: '#a9b1d6',
  'bright-foreground': '#c0caf5',
  muted: '#414868',
  accent: '#7aa2f7',
  magenta: '#ad8ee6',
  green: '#9ece6a',
  yellow: '#e0af68',
  red: '#f7768e',
  gold: '#d9b56d',
};

const THEMED = Object.keys(DEFAULTS).filter((name) => name !== 'gold');
const INKS = ['gold', 'accent', 'magenta', 'green', 'yellow', 'red']; // text and thin lines
const FILLS = ['accent', 'magenta', 'red']; // filled, with text on top
const MIN_CONTRAST = 4.5; // WCAG AA for text

export const PROPERTIES = [
  ...THEMED.map((name) => `--${name}`),
  ...INKS.map((name) => `--${name}-ink`),
  ...FILLS.map((name) => `--on-${name}`),
];

const channels = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));

function luminance(hex) {
  const [r, g, b] = channels(hex).map((value) => {
    const c = value / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

// WCAG contrast ratio of two #rrggbb colors.
export function contrast(a, b) {
  const [high, low] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (high + 0.05) / (low + 0.05);
}

function mix(from, to, amount) {
  const end = channels(to);
  return `#${channels(from)
    .map((value, i) => Math.round(value + (end[i] - value) * amount).toString(16).padStart(2, '0'))
    .join('')}`;
}

export const isLight = (background) => contrast(background, '#000000') > contrast(background, '#ffffff');

// The color, darkened or lightened (towards end) only as far as needed to be read on every surface.
export function readable(color, surfaces, end) {
  for (let step = 0; step < 20; step += 1) {
    const mixed = mix(color, end, step / 20);
    if (surfaces.every((surface) => contrast(mixed, surface) >= MIN_CONTRAST)) return mixed;
  }
  return end;
}

// The text color on a filled block: the usual one if it can be read, else black or white.
export function textOn(fill, usual) {
  if (contrast(fill, usual) >= MIN_CONTRAST) return usual;
  return contrast(fill, '#000000') > contrast(fill, '#ffffff') ? '#000000' : '#ffffff';
}

// Returns {scheme, vars} to apply; both are empty when there is no theme.
export function themeStyles(colors) {
  const given = Object.fromEntries(Object.entries(colors ?? {})
    .filter(([name, value]) => THEMED.includes(name) && /^#[0-9a-f]{6}$/i.test(value)));
  if (Object.keys(given).length === 0) return { scheme: '', vars: {} };

  const all = { ...DEFAULTS, ...given };
  const light = isLight(all.background);
  const surfaces = [all.background, all['dark-background'], all['darker-background']];

  const vars = Object.fromEntries([
    ...Object.entries(given).map(([name, value]) => [`--${name}`, value]),
    ...INKS.map((name) => [`--${name}-ink`, readable(all[name], surfaces, light ? '#000000' : '#ffffff')]),
    ...FILLS.map((name) => [`--on-${name}`, textOn(all[name], all['darker-background'])]),
  ]);
  return { scheme: light ? 'light' : 'dark', vars };
}

// style is a CSSStyleDeclaration. Overrides that the new theme lacks are removed.
export function applyTheme(style, { scheme, vars }) {
  for (const name of PROPERTIES) {
    if (vars[name]) style.setProperty(name, vars[name]);
    else style.removeProperty(name);
  }
  style.colorScheme = scheme;
}

// Applies the theme now and again each time the window regains the focus.
export function followTheme(getTheme, root, win) {
  let latest = 0;
  async function refresh() {
    const request = ++latest;
    let colors;
    try {
      ({ colors } = await getTheme());
    } catch {
      return; // keep the colors on screen
    }
    if (request === latest) applyTheme(root.style, themeStyles(colors));
  }
  win.addEventListener('focus', refresh);
  return refresh();
}
