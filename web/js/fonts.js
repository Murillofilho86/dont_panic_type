// The fonts of SPEC 4.3 are fetched by scripts/fetch-fonts.sh and may be missing.
// Their @font-face rules are loaded only when the files are there, so that a build
// without them uses the fallbacks and logs no 404.

export const FONT_FILES = ['PoiretOne-Regular.ttf', 'JosefinSans.ttf', 'JetBrainsMono.ttf'];

// listing: the directory page the server makes for fonts/.
export const hasFonts = (listing) => FONT_FILES.every((file) => listing.includes(`href="${file}"`));

export async function loadFonts(fetchFn, document) {
  try {
    const response = await fetchFn('fonts/');
    if (!response.ok || !hasFonts(await response.text())) return false;
  } catch {
    return false;
  }
  const sheet = document.createElement('link');
  sheet.rel = 'stylesheet';
  sheet.href = 'css/fonts.css';
  document.head.append(sheet);
  return true;
}
