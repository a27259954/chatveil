<script>
  import Layers from '@lucide/svelte/icons/layers';
  import Palette from '@lucide/svelte/icons/palette';
  import PanelTop from '@lucide/svelte/icons/panel-top';
  import SlidersHorizontal from '@lucide/svelte/icons/sliders-horizontal';
  import { Tooltip } from 'bits-ui';
  import General from './General.svelte';
  import Look from './Look.svelte';
  import Overlays from './Overlays.svelte';
  import Show from './Show.svelte';
  import { t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  const PAGES = [
    ['look', Palette, Look],
    ['show', PanelTop, Show],
    ['overlays', Layers, Overlays],
    ['general', SlidersHorizontal, General],
  ];
  const [page, , Page] = $derived(PAGES.find(([key]) => key === store.page) ?? PAGES[0]);
</script>

<Tooltip.Provider delayDuration={250} skipDelayDuration={200}>
  <div class="settings">
    <nav>
      {#each PAGES as [key, Icon] (key)}
        <button class={{ on: key === page }} aria-current={key === page ? 'page' : undefined} onclick={() => (store.page = key)}><Icon size={18} />{t(key)}</button>
      {/each}
    </nav>
    {#key page}<main><Page /></main>{/key}
    {#if store.toast}<div class={['toast', store.toast.error && 'error']} role="status">{store.toast.text}</div>{/if}
  </div>
</Tooltip.Provider>

<style>
  .settings { display: flex; height: 100vh; background: var(--bg); }
  nav { display: flex; flex-direction: column; gap: 3px; width: 186px; flex: none; padding: 14px 10px; background: color-mix(in srgb, var(--text) 4%, var(--bg)); border-right: 1px solid var(--line); }
  nav button { display: flex; align-items: center; gap: 11px; min-height: 38px; padding: 4px 11px; border-radius: 8px; color: var(--muted); text-align: left; line-height: 1.25; }
  nav button > :global(svg) { flex: none; }
  nav button:hover { background: var(--raised); color: var(--text); }
  nav .on { background: var(--hover); color: var(--text); font-weight: 600; }
  nav .on > :global(svg) { color: var(--accent); }
  main { flex: 1; min-width: 0; overflow-y: auto; padding: 16px 26px 26px; }
  main :global(h2) { display: flex; align-items: center; justify-content: space-between; min-height: 34px; margin-top: 18px; font-size: 13px; font-weight: 600; color: var(--accent); }
  main :global(h2:first-child) { margin-top: 0; }
  main :global(.problem) { display: flex; align-items: center; gap: 6px; color: var(--off); font-size: 13px; padding-bottom: 6px; }
  .toast { position: fixed; left: 212px; bottom: 16px; z-index: 30; padding: 8px 14px; border-radius: 8px; background: #3a3a45; font-size: 14px; }
  .toast.error { background: #4a2429; }
</style>
