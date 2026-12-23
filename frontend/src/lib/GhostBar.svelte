<script>
  // The top bar in click-through mode. The mouse cannot reach it, so it has no
  // buttons or tooltips.
  import Clock from '@lucide/svelte/icons/clock';
  import Eye from '@lucide/svelte/icons/eye';
  import Avatar from './ui/Avatar.svelte';
  import { compact } from './format.js';
  import { store } from './store.svelte.js';

  const c = $derived(store.config);
  const live = $derived(store.main?.live);
</script>

{#if c.showName || (live && (c.showViewers || c.showUptime))}
  <div class="bar outlined">
    {#if c.showName}<span class={['light', store.light]}></span><b>{store.main?.name ?? c.channel}</b>{/if}
    {#if live && c.showViewers}<span class="stat"><Eye size={14} />{compact(store.main.viewers)}</span>{/if}
    {#if live && c.showUptime}<span class="stat"><Clock size={13} />{store.uptime}</span>{/if}
  </div>
{/if}
{#if c.showSources && store.shared}
  <div class="sources outlined">
    {#each store.rooms as r (r.id)}
      <span><Avatar room={r} />{r.name}</span>
    {/each}
  </div>
{/if}

<style>
  .bar { display: flex; align-items: center; gap: 9px; padding: 8px 13px 3px; font-family: var(--chat-font); }
  b { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 600; }
  .stat { color: inherit; font-size: 14px; }
  .bar :global(svg) { filter: drop-shadow(0 0 1px var(--outline-color)); }
  .sources { display: flex; gap: 12px; padding: 3px 13px; font-size: 13px; overflow: hidden; white-space: nowrap; }
  .sources span { display: flex; align-items: center; gap: 5px; }
</style>
