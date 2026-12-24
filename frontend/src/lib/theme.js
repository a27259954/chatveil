// CSS variables for the user's look.
export function themeOf(c) {
  if (!c.bgColor) return '';
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(c.bgColor.slice(i, i + 2), 16));
  const light = 0.299 * r + 0.587 * g + 0.114 * b > 140;
  const font = c.fontFamily ? `"${c.fontFamily.replace(/["\\;]/g, '')}", ` : '';
  const fade = (color, percent) => color + Math.round(percent * 2.55).toString(16).padStart(2, '0');
  return Object.entries({
    '--bg': c.bgColor, '--text': c.textColor, '--depth': `${c.opacity}%`,
    '--outline-color': fade(c.outlineColor, c.outlineOpacity), '--outline-width': c.outlineWidth,
    '--shadow': c.shadow ? `0 1px 3px ${fade(c.shadowColor, c.shadow)}` : 'none',
    '--chat-font': `${font}var(--ui-font)`, '--chat-size': `${c.fontSize}px`, '--gap': `${c.spacing}px`,
    // Lightness range that keeps names readable on dark and light backgrounds.
    '--name-min': light ? 0 : 0.74, '--name-max': light ? 0.52 : 1,
    'color-scheme': light ? 'light' : 'dark',
  }).map(([k, v]) => `${k}:${v}`).join(';');
}
