<script>
  import ALargeSmall from '@lucide/svelte/icons/a-large-small';
  import Award from '@lucide/svelte/icons/award';
  import Baseline from '@lucide/svelte/icons/baseline';
  import CircleAlert from '@lucide/svelte/icons/circle-alert';
  import Clock from '@lucide/svelte/icons/clock';
  import Contrast from '@lucide/svelte/icons/contrast';
  import PanelTop from '@lucide/svelte/icons/panel-top';
  import Info from '@lucide/svelte/icons/info';
  import Keyboard from '@lucide/svelte/icons/keyboard';
  import Languages from '@lucide/svelte/icons/languages';
  import LogIn from '@lucide/svelte/icons/log-in';
  import LogOut from '@lucide/svelte/icons/log-out';
  import PaintBucket from '@lucide/svelte/icons/paint-bucket';
  import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
  import Smile from '@lucide/svelte/icons/smile';
  import SquareDashed from '@lucide/svelte/icons/square-dashed';
  import Type from '@lucide/svelte/icons/type';
  import UnfoldVertical from '@lucide/svelte/icons/unfold-vertical';
  import UserRound from '@lucide/svelte/icons/user-round';
  import { Slider, Switch } from 'bits-ui';
  import ColorPicker from '../ui/ColorPicker.svelte';
  import FontPicker from './FontPicker.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Select from '../ui/Select.svelte';
  import Tip from '../ui/Tip.svelte';
  import { api } from '../api.js';
  import { prettyHotkey } from '../format.js';
  import { errorText, t } from '../i18n/i18n.svelte.js';
  import { LANGUAGES } from '../i18n/locales.js';
  import { store } from '../store.svelte.js';

  const LOOK = ['fontFamily', 'fontSize', 'textColor', 'bgColor', 'outlineColor', 'outlineWidth', 'spacing', 'opacity'];
  const BAR = ['showName', 'showViewers', 'showUptime', 'showSources'];

  let recording = $state(false);
  let error = $state('');

  async function save(change) {
    try {
      await store.save(change);
      error = '';
    } catch (e) {
      error = e;
    }
  }

  async function resetLook() {
    const defaults = await api('Defaults');
    save(Object.fromEntries(LOOK.map((k) => [k, defaults[k]])));
  }

  function record(e) {
    if (e.key === 'Tab') return;
    e.preventDefault();
    if (e.key === 'Escape') return e.currentTarget.blur();
    if (['Control', 'Shift', 'Alt', 'Meta'].includes(e.key)) return;
    const mods = [e.ctrlKey && 'ctrl', e.altKey && 'alt', e.shiftKey && 'shift'].filter(Boolean);
    if (!mods.length) return;
    const key = e.code.replace(/^(Key|Digit)/, '').toLowerCase();
    save({ hotkey: [...mods, key].join('+') });
    e.currentTarget.blur();
  }
</script>

{#snippet label(Icon, text, tip)}
  <span class="label"><Icon size={17} />{text}
    {#if tip}
      <Tip text={tip}>{#snippet children(props)}<span {...props} class="info"><Info size={14} /></span>{/snippet}</Tip>
    {/if}
  </span>
{/snippet}

{#snippet slider(key, name, min, max, step = 1, unit = '')}
  <Slider.Root type="single" {min} {max} {step} value={store.config[key]} class="slider"
    onValueChange={(v) => store.preview({ [key]: v })} onValueCommit={(v) => save({ [key]: v })}>
    <Slider.Range class="slider-range" />
    <Slider.Thumb index={0} class="slider-thumb" aria-label={name} />
  </Slider.Root>
  <output>{store.config[key]}{unit}</output>
{/snippet}

{#snippet sliderRow(Icon, key, min, max, step, unit)}
  <div class="row">{@render label(Icon, t(key))}<span class="control">{@render slider(key, t(key), min, max, step, unit)}</span></div>
{/snippet}

{#snippet color(key)}
  <ColorPicker value={store.config[key]} label={t(key)} onpreview={(v) => store.preview({ [key]: v })} onpick={(v) => save({ [key]: v })} />
{/snippet}

{#snippet colorRow(Icon, key)}
  <div class="row">{@render label(Icon, t(key))}{@render color(key)}</div>
{/snippet}

{#snippet switchRow(Icon, key, tip)}
  <div class="row">{@render label(Icon, t(key), tip)}
    <Switch.Root class="switch" aria-label={t(key)} checked={store.config[key]} onCheckedChange={(v) => save({ [key]: v })}>
      <Switch.Thumb class="switch-thumb" />
    </Switch.Root>
  </div>
{/snippet}

{#snippet problem(text)}<p class="error"><CircleAlert size={14} />{text}</p>{/snippet}

<div class="settings">
  <h2>{t('look')}<IconButton icon={RotateCcw} side="left" label={t('resetLook')} onclick={resetLook} /></h2>
  <div class="row">
    {@render label(Type, t('font'))}
    <FontPicker onpick={(fontFamily) => save({ fontFamily })} />
  </div>
  {@render sliderRow(ALargeSmall, 'fontSize', 10, 40)}
  {@render sliderRow(UnfoldVertical, 'spacing', 0, 16)}
  <div class="row">{@render label(SquareDashed, t('outline'))}
    <span class="control">{@render color('outlineColor')}{@render slider('outlineWidth', t('outlineWidth'), 0, 3, 0.5)}</span>
  </div>
  {@render colorRow(Baseline, 'textColor')}
  {@render colorRow(PaintBucket, 'bgColor')}

  <h2>{t('show')}</h2>
  <div class="row wrap">
    {@render label(PanelTop, t('topBar'))}
    <span class="chips">
      {#each BAR as key}
        <button class={{ on: store.config[key] }} aria-pressed={store.config[key]} onclick={() => save({ [key]: !store.config[key] })}>{t(key)}</button>
      {/each}
    </span>
  </div>
  {@render switchRow(Clock, 'showTimestamps')}
  {@render switchRow(Award, 'showBadges')}
  {@render switchRow(Smile, 'animatedEmotes', t('animatedTip'))}

  <h2>{t('clickThrough')}</h2>
  {@render sliderRow(Contrast, 'opacity', 0, 100, 5, '%')}
  <div class="row">
    {@render label(Keyboard, t('hotkey'))}
    <button class={['key', !store.hotkeyOk && 'bad', recording && 'recording']} onfocus={() => (recording = true)} onblur={() => (recording = false)} onkeydown={record}>
      {recording ? 'Ctrl / Alt / Shift + …' : prettyHotkey(store.config.hotkey) || t('noHotkey')}
    </button>
  </div>
  {#if !store.hotkeyOk}{@render problem(t('hotkeyTaken'))}{/if}

  <h2>{t('general')}</h2>
  <div class="row">
    {@render label(Languages, t('language'))}
    <Select value={store.config.language} label={t('language')} options={[['auto', t('systemLanguage')], ...LANGUAGES]} onpick={(language) => save({ language })} />
  </div>
  <div class="row">
    {@render label(UserRound, store.login || 'Twitch', store.login ? '' : t('accountTip'))}
    {#if store.login}
      <IconButton icon={LogOut} label={t('signOut')} onclick={() => store.signOut()} />
    {:else}
      <button class="primary" onclick={() => store.signIn()}><LogIn size={16} />{t('signIn')}</button>
    {/if}
  </div>
  {#if store.loginCode}<div class="code">{store.loginCode}</div>{/if}
  {#if store.loginError || error}{@render problem(errorText(store.loginError || error))}{/if}
</div>

<style>
  .settings { overflow-y: auto; padding: 0 9px 16px 14px; margin-right: 7px; }
  h2 { display: flex; align-items: center; justify-content: space-between; min-height: 32px; margin-top: 10px; font-size: 13px; font-weight: 600; color: var(--accent); }
  .row { display: flex; align-items: center; justify-content: space-between; gap: 14px; min-height: 42px; }
  .wrap { flex-wrap: wrap; padding: 5px 0; gap: 6px 14px; }
  .label { display: inline-flex; align-items: center; gap: 10px; white-space: nowrap; }
  .label > :global(svg) { color: var(--muted); }
  .info { display: grid; color: var(--muted); margin-left: -3px; }
  .control { display: flex; align-items: center; gap: 11px; flex: 1; max-width: 230px; }
  output { width: 40px; text-align: right; color: var(--muted); font-size: 13px; font-variant-numeric: tabular-nums; }

  .chips { display: flex; flex-wrap: wrap; gap: 4px; }
  .chips button, .key { height: 30px; padding: 0 10px; border-radius: 7px; background: var(--raised); border: 1px solid transparent; font-size: 13px; color: var(--muted); }
  .chips button:hover, .key:hover { background: var(--hover); }
  .chips .on { background: color-mix(in srgb, var(--accent) 26%, var(--bg)); border-color: var(--accent); color: var(--text); }
  .key { color: var(--text); }
  .key.bad { border-color: var(--off); }
  .key.recording { border-color: var(--accent); color: var(--muted); }

  .primary { display: inline-flex; align-items: center; gap: 7px; height: 32px; padding: 0 14px; border-radius: 7px; background: var(--accent); color: #17171c; font-weight: 600; }
  .code { margin: 6px 0; padding: 8px; border-radius: 7px; background: var(--raised); text-align: center; font: 600 22px/1.3 Consolas, monospace; letter-spacing: 3px; user-select: text; }
  .error { display: flex; align-items: center; gap: 6px; color: var(--off); font-size: 13px; padding-bottom: 6px; }

  .settings :global(.slider) { position: relative; display: flex; align-items: center; flex: 1; min-width: 60px; height: 22px; touch-action: none; cursor: pointer; }
  .settings :global(.slider)::before { content: ''; position: absolute; inset: 9px 0; border-radius: 4px; background: var(--hover); }
  .settings :global(.slider-range) { position: absolute; height: 4px; border-radius: 4px; background: var(--accent); }
  .settings :global(.slider-thumb) { width: 16px; height: 16px; border-radius: 50%; background: #fff; }
  .settings :global(.switch) { width: 38px; height: 22px; padding: 2px; border-radius: 99px; background: #4b4b56; flex: none; }
  .settings :global(.switch[data-state=checked]) { background: var(--accent); }
  .settings :global(.switch-thumb) { display: block; width: 18px; height: 18px; border-radius: 50%; background: #fff; }
  .settings :global(.switch-thumb[data-state=checked]) { transform: translateX(16px); }
</style>
