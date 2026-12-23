<script>
  import ArrowDown from '@lucide/svelte/icons/arrow-down';
  import ArrowUp from '@lucide/svelte/icons/arrow-up';
  import CircleAlert from '@lucide/svelte/icons/circle-alert';
  import Link from '@lucide/svelte/icons/link';
  import Plus from '@lucide/svelte/icons/plus';
  import RefreshCw from '@lucide/svelte/icons/refresh-cw';
  import Ruler from '@lucide/svelte/icons/ruler';
  import ScreenShareOff from '@lucide/svelte/icons/screen-share-off';
  import Settings2 from '@lucide/svelte/icons/settings-2';
  import Tag from '@lucide/svelte/icons/tag';
  import Trash2 from '@lucide/svelte/icons/trash-2';
  import Volume2 from '@lucide/svelte/icons/volume-2';
  import VolumeX from '@lucide/svelte/icons/volume-x';
  import { onDestroy } from 'svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Row from '../ui/Row.svelte';
  import Select from '../ui/Select.svelte';
  import Slide from '../ui/Slide.svelte';
  import Toggle from '../ui/Toggle.svelte';
  import { api } from '../api.js';
  import { overlayName, webAddress } from '../format.js';
  import { t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  const WIDTHS = [800, 1280, 1920, 2560];
  const list = $derived(store.config.overlays);
  let draft = $state('');
  let bad = $state(false);
  let opened = $state.raw(new Set()); // overlays whose details are shown; they can be moved on the screen

  const nameOf = (o) => o.label || overlayName(o.url);
  function setOpened(ids) {
    opened = new Set(ids);
    api('EditOverlays', [...opened]);
  }
  const toggle = (id) => setOpened(opened.has(id) ? [...opened].filter((o) => o !== id) : [...opened, id]);
  onDestroy(() => setOpened([]));

  function add(text) {
    const urls = text.split(/\s+/).filter(Boolean).map(webAddress);
    bad = !urls.length || urls.includes(null);
    if (bad) return;
    // StreamElements designs whole screens, the others mostly single boxes.
    const added = urls.map((u) => ({
      id: crypto.randomUUID(), label: '', url: u.href, on: true, volume: 0, pageWidth: u.hostname.endsWith('streamelements.com') ? 1920 : 800,
    }));
    store.saveOverlays([...added, ...list]);
    draft = '';
    setOpened([...opened, ...added.map((o) => o.id)]);
  }
  function onpaste(e) {
    // A single-line input would join several addresses into one.
    const text = e.clipboardData.getData('text').trim();
    if (!/\s/.test(text)) return;
    e.preventDefault();
    add(text);
  }

  const change = (id, values) => list.map((o) => (o.id === id ? { ...o, ...values } : o));
  const save = (id, values) => store.saveOverlays(change(id, values));
  function move(i, by) {
    const next = [...list];
    [next[i], next[i + by]] = [next[i + by], next[i]];
    store.saveOverlays(next);
  }
  function remove(id) {
    store.saveOverlays(list.filter((o) => o.id !== id));
    setOpened([...opened].filter((o) => o !== id));
  }
  function changeUrl(e, o) {
    const url = webAddress(e.currentTarget.value.trim());
    if (url) save(o.id, { url: url.href });
    else e.currentTarget.value = o.url;
  }
</script>

<!-- Addresses are hidden like passwords: whoever has one can read the alerts. -->
<h2>{t('overlays')}</h2>
<p class="note">{t('overlaysTip')}</p>
<form onsubmit={(e) => { e.preventDefault(); add(draft); }}>
  <label class={['field', bad && 'bad']}><Link size={15} /><input type="password" autocomplete="off" bind:value={draft} {onpaste} oninput={() => (bad = false)} placeholder={t('overlayUrl')} aria-label={t('overlayUrl')}></label>
  <button class="button primary"><Plus size={16} />{t('add')}</button>
</form>

{#if list.length}
  <h2>{t('layers')}</h2>
  <p class="note">{t('layersTip')}</p>
  <ol>
    {#each list as o, i (o.id)}
      <li class={{ open: opened.has(o.id) }}>
        <div class="layer">
          <span class="order">
            <button aria-label={t('forward')} title={t('forward')} disabled={i === 0} onclick={() => move(i, -1)}><ArrowUp size={15} /></button>
            <button aria-label={t('backward')} title={t('backward')} disabled={i === list.length - 1} onclick={() => move(i, 1)}><ArrowDown size={15} /></button>
          </span>
          <button class={['name', !o.on && 'off']} aria-expanded={opened.has(o.id)} onclick={() => toggle(o.id)}>{nameOf(o)}</button>
          {#if o.on && store.offline[o.id]}<span class="offline" title={t('overlayOffline')} role="img" aria-label={t('overlayOffline')}><CircleAlert size={16} /></span>{/if}
          <IconButton icon={Settings2} label={t('details')} on={opened.has(o.id)} onclick={() => toggle(o.id)} />
          <Toggle checked={o.on} label={nameOf(o)} onpick={(on) => save(o.id, { on })} />
        </div>
        {#if opened.has(o.id)}
          <div class="details">
            {#if o.on && store.offline[o.id]}<p class="problem"><CircleAlert size={14} />{t('overlayOffline')}</p>{/if}
            <Row icon={Tag} label={t('layerName')}>
              <label class="field"><input value={o.label} maxlength="40" placeholder={overlayName(o.url)} aria-label={t('layerName')} onchange={(e) => save(o.id, { label: e.currentTarget.value.trim() })}></label>
            </Row>
            <Row icon={Link} label={t('overlayUrl')}>
              <label class="field"><input type="password" autocomplete="off" value={o.url} aria-label={t('overlayUrl')} onchange={(e) => changeUrl(e, o)}></label>
            </Row>
            <Row icon={o.volume ? Volume2 : VolumeX} label={t('volume')} tip={t('volumeTip')}>
              <Slide value={o.volume} label={t('volume')} step={5} unit="%" oninput={(volume) => store.showOverlays(change(o.id, { volume }))} onpick={(volume) => save(o.id, { volume })} />
            </Row>
            <Row icon={Ruler} label={t('pageWidth')} tip={t('pageWidthTip')}>
              <Select value={String(o.pageWidth)} label={t('pageWidth')} onpick={(w) => save(o.id, { pageWidth: Number(w) })}
                options={[['0', t('asWindow')], ...[...new Set([...WIDTHS, o.pageWidth])].filter(Boolean).sort((a, b) => a - b).map((w) => [String(w), `${w} px`])]} />
            </Row>
            <div class="actions">
              {#if o.on}<button class="button" onclick={() => api('ReloadOverlay', o.id)}><RefreshCw size={15} />{t('reload')}</button>{/if}
              <button class="button danger" onclick={() => remove(o.id)}><Trash2 size={15} />{t('remove')}</button>
            </div>
          </div>
        {/if}
      </li>
    {/each}
  </ol>

  <h2>{t('capture')}</h2>
  <Row icon={ScreenShareOff} label={t('hideFromCapture')} tip={t('hideFromCaptureTip')}>
    <Toggle checked={store.config.hideFromCapture} label={t('hideFromCapture')} onpick={(hideFromCapture) => store.save({ hideFromCapture })} />
  </Row>
{/if}

<style>
  .note { color: var(--muted); font-size: 13px; }
  form { display: flex; gap: 8px; margin-top: 10px; }
  form .field { flex: 1; }
  ol { list-style: none; padding: 0; margin: 10px 0 8px; border: 1px solid var(--line); border-radius: 10px; overflow: hidden; }
  li + li { border-top: 1px solid var(--line); }
  li.open { background: color-mix(in srgb, var(--text) 4%, var(--bg)); }
  .layer { display: flex; align-items: center; gap: 8px; min-height: 48px; padding: 0 12px 0 8px; }
  .order { display: flex; flex: none; }
  .order button { display: grid; place-items: center; width: 26px; height: 30px; border-radius: 6px; color: var(--muted); }
  .order button:hover:enabled { background: var(--hover); color: var(--text); }
  .order button:disabled { opacity: .3; cursor: default; }
  .name { flex: 1; min-width: 0; height: 48px; text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .name.off { color: var(--muted); }
  .offline { display: grid; color: var(--off); }
  .details { padding: 2px 14px 12px; }
  .details .field { flex: 1; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 8px; }
</style>
