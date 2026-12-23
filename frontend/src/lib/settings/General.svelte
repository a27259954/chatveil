<script>
  import CircleAlert from '@lucide/svelte/icons/circle-alert';
  import Ghost from '@lucide/svelte/icons/ghost';
  import Languages from '@lucide/svelte/icons/languages';
  import LogIn from '@lucide/svelte/icons/log-in';
  import LogOut from '@lucide/svelte/icons/log-out';
  import UserRound from '@lucide/svelte/icons/user-round';
  import Row from '../ui/Row.svelte';
  import Select from '../ui/Select.svelte';
  import { prettyHotkey } from '../format.js';
  import { errorText, t } from '../i18n/i18n.svelte.js';
  import { LANGUAGES } from '../i18n/locales.js';
  import { store } from '../store.svelte.js';

  let recording = $state(false);

  function record(e) {
    if (e.key === 'Tab') return;
    e.preventDefault();
    if (e.key === 'Escape') return e.currentTarget.blur();
    if (['Control', 'Shift', 'Alt', 'Meta'].includes(e.key)) return;
    const mods = [e.ctrlKey && 'ctrl', e.altKey && 'alt', e.shiftKey && 'shift'].filter(Boolean);
    if (!mods.length) return;
    const key = e.code.replace(/^(Key|Digit)/, '').toLowerCase();
    store.save({ hotkey: [...mods, key].join('+') });
    e.currentTarget.blur();
  }
</script>

{#snippet problem(text)}<p class="problem"><CircleAlert size={14} />{text}</p>{/snippet}

<h2>{t('general')}</h2>
<Row icon={Languages} label={t('language')}>
  <Select value={store.config.language} label={t('language')} options={[['auto', t('systemLanguage')], ...LANGUAGES]} onpick={(language) => store.save({ language })} />
</Row>
<Row icon={Ghost} label={t('hotkey')}>
  <button class={['key', !store.hotkeyOk && 'bad', recording && 'recording']} onfocus={() => (recording = true)} onblur={() => (recording = false)} onkeydown={record}>
    {recording ? 'Ctrl / Alt / Shift + …' : prettyHotkey(store.config.hotkey) || t('noHotkey')}
  </button>
</Row>
{#if !store.hotkeyOk}{@render problem(t('hotkeyTaken'))}{/if}

<h2>{t('account')}</h2>
<Row icon={UserRound} label={store.login || 'Twitch'}>
  {#if store.login}
    <button class="button" onclick={() => store.signOut()}><LogOut size={16} />{t('signOut')}</button>
  {:else}
    <button class="button primary" onclick={() => store.signIn()}><LogIn size={16} />{t('signIn')}</button>
  {/if}
</Row>
{#if !store.login}<p class="note">{t('accountTip')}</p>{/if}
{#if store.loginCode}<div class="code">{store.loginCode}</div>{/if}
{#if store.loginError}{@render problem(errorText(store.loginError))}{/if}

<style>
  .key { height: 34px; padding: 0 14px; border-radius: 7px; background: var(--raised); border: 1px solid transparent; }
  .key:hover { background: var(--hover); }
  .key.bad { border-color: var(--off); }
  .key.recording { border-color: var(--accent); color: var(--muted); }
  .note { color: var(--muted); font-size: 13px; }
  .code { margin: 10px 0; padding: 10px; border-radius: 8px; background: var(--raised); text-align: center; font: 600 24px/1.3 Consolas, monospace; letter-spacing: 3px; user-select: text; }
</style>
