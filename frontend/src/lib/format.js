export const prettyHotkey = (hotkey) =>
  hotkey ? hotkey.split('+').map((k) => k[0].toUpperCase() + k.slice(1)).join(' + ') : '';

const compactFormat = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 });
export const compact = (n) => compactFormat.format(n);

export const plainText = (message) => (message.fragments ?? []).map((f) => f.t).join('');
