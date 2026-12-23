export const prettyHotkey = (hotkey) =>
  hotkey ? hotkey.split('+').map((k) => k[0].toUpperCase() + k.slice(1)).join(' + ') : '';

const compactFormat = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 });
export const compact = (n) => compactFormat.format(n);

export const plainText = (message) => (message.fragments ?? []).map((f) => f.t).join('');

// Returns null if the text is not a web address.
export function webAddress(text) {
  const url = URL.parse(text);
  return /^https?:$/.test(url?.protocol) ? url : null;
}

// Shows enough of an overlay's address to recognize it, but not its secret:
// at most two path segments made of plain words.
export function overlayName(url) {
  const { hostname, pathname } = new URL(url);
  const words = [];
  for (const part of pathname.split('/').filter(Boolean)) {
    if (words.length === 2 || !/^[a-z]{2,12}(-[a-z]{2,12}){0,2}$/.test(part)) break;
    words.push(part);
  }
  return [hostname.replace(/^www\./, ''), ...words].join('/');
}
