<script>
  import { Tooltip } from 'bits-ui';
  import Chat from './lib/chat/Chat.svelte';
  import GhostBar from './lib/GhostBar.svelte';
  import Preview from './lib/chat/Preview.svelte';
  import Roster from './lib/Roster.svelte';
  import Sources from './lib/Sources.svelte';
  import TitleBar from './lib/TitleBar.svelte';
  import { store } from './lib/store.svelte.js';
</script>

<Tooltip.Provider delayDuration={250} skipDelayDuration={200}>
  <div class={['app', store.vanished ? 'ghost' : 'window']} style={store.theme}>
    {#if store.vanished}
      <GhostBar />
      <main><Chat /></main>
    {:else}
      <TitleBar />
      {#if store.shared && store.config.showSources}<Sources />{/if}
      <main class={{ through: store.previewing }}>
        {#if store.previewing && !store.messages.length}<Preview />
        {:else if store.view === 'roster' && !store.previewing}<Roster />
        {:else}<Chat />{/if}
      </main>
      <svg class="grip" viewBox="0 0 12 12" aria-hidden="true"><path d="M11 3 3 11M11 7l-4 4" /></svg>
      <div class="frame"></div>
    {/if}
  </div>
</Tooltip.Provider>

<style>
  .app { position: relative; display: flex; flex-direction: column; height: 100vh; overflow: hidden; }
  .ghost { background: color-mix(in srgb, var(--bg) var(--depth), transparent); }
  .ghost :global(.log) { scrollbar-width: none; }
  .window { border-radius: 9px; }
  main { position: relative; display: flex; flex-direction: column; flex: 1; min-height: 0; }
  .window main, .window > :global(.sources) { background: var(--bg); }
  .window .through { background: color-mix(in srgb, var(--bg) var(--depth), transparent); }
  .frame { position: absolute; inset: 0; z-index: 10; pointer-events: none; border-radius: 9px; border: 1px solid color-mix(in srgb, var(--text) 42%, var(--bg)); }
  .grip { position: absolute; right: 3px; bottom: 3px; z-index: 10; width: 13px; height: 13px; pointer-events: none; fill: none; stroke: var(--muted); stroke-width: 1.4; stroke-linecap: round; }
</style>
