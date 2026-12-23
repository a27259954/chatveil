import { locales } from './locales.js';

let language = $state('en');

export function setLanguage(next) {
  language = locales[next] ? next : 'en';
  document.documentElement.lang = language; // also selects the matching CJK glyphs
}

export const has = (key) => key in locales.en;

// t('watching', { n: 5 }) → "5 watching"
export const t = (key, values = {}) =>
  locales[language][key].replace(/\{(\w+)\}/g, (_, name) => values[name] ?? '');

export const number = (n) => n.toLocaleString(language);

export const clock = (time) =>
  new Date(time).toLocaleTimeString(language, { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });

// duration(600) → "10m", "10分", …
export function duration(seconds) {
  const [size, unit] = [[86400, 'day'], [3600, 'hour'], [60, 'minute']].find(([size]) => seconds >= size);
  return new Intl.NumberFormat(language, { style: 'unit', unit, unitDisplay: 'narrow' }).format(seconds / size);
}

// The backend reports problems as "twitch/<code>: <detail>" (see errors.go).
export function errorText(e) {
  let text = String(e?.message ?? e);
  try { text = JSON.parse(text).message ?? text; } catch { /* not wrapped by Wails */ }
  const [, code, detail = ''] = /^twitch\/(\w*)(?:: (.*))?$/s.exec(text) ?? [];
  if (code === undefined) return text;
  return has(`err_${code}`) ? t(`err_${code}`, { detail }) : t('err_rejected', { detail: detail || code });
}
