// Fails if a language lacks a string or placeholder, or if the code uses a key
// or error code that does not exist, or no longer uses one that does.
import { readdirSync, readFileSync } from 'node:fs';
import { LANGUAGES, locales } from '../src/lib/i18n/locales.js';

const problems = [];
const placeholders = (s) => (s.match(/\{\w+\}/g) ?? []).sort().join();
const { en } = locales;

for (const [code] of LANGUAGES) {
  const dict = locales[code] ?? {};
  for (const key of new Set([...Object.keys(en), ...Object.keys(dict)])) {
    if (!dict[key] || !en[key]) problems.push(`${code}: "${key}" is ${dict[key] ? 'unknown' : 'missing'}`);
    else if (placeholders(dict[key]) !== placeholders(en[key])) problems.push(`${code}: "${key}" has other placeholders`);
  }
}

const read = (dir, type) => readdirSync(new URL(dir, import.meta.url), { recursive: true })
  .filter((f) => type.test(f) && !/locales\.js|_test\.go|node_modules/.test(f))
  .map((f) => readFileSync(new URL(`${dir}/${f.replaceAll('\\', '/')}`, import.meta.url), 'utf8')).join('\n');

const frontend = read('../src', /\.(js|svelte)$/);
for (const [, key] of frontend.matchAll(/\bt\('(\w+)'/g)) if (!en[key]) problems.push(`unknown key "${key}"`);
for (const [, code] of read('../../internal', /\.go$/).matchAll(/\bError\{(?:Code: )?"(\w+)"/g)) {
  if (!en[`err_${code}`]) problems.push(`unknown error code "${code}"`);
}
// Keys such as role_* and err_* are put together at run time.
for (const key of Object.keys(en)) {
  if (!key.includes('_') && !frontend.includes(`'${key}'`)) problems.push(`"${key}" is never used`);
}

if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log(`i18n ok: ${LANGUAGES.length} languages, ${Object.keys(en).length} strings`);
