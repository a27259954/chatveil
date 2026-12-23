<script>
  import Avatar from './ui/Avatar.svelte';
  import Tip from './ui/Tip.svelte';
  import { number, t } from './i18n/i18n.svelte.js';
  import { store } from './store.svelte.js';
</script>

<div class="sources">
  {#each store.rooms as room (room.id)}
    {const off = $derived(store.muted.has(room.id))}
    <Tip text={`${room.live ? `${t('watching', { n: number(room.viewers) })} · ` : ''}${off ? t('clickToShow') : t('clickToHide')}`}>
      {#snippet children(props)}
        <button {...props} class={{ off }} aria-pressed={!off} onclick={() => store.toggleMute(room.id)}>
          <Avatar {room} /><span>{room.name}</span>
        </button>
      {/snippet}
    </Tip>
  {/each}
</div>

<style>
  .sources { display: flex; gap: 5px; padding: 7px 10px; overflow-x: auto; scrollbar-width: none; flex: none; }
  button { display: flex; align-items: center; gap: 5px; padding: 3px 9px 3px 3px; border-radius: 99px; background: var(--raised); font-size: 13px; white-space: nowrap; }
  button:hover { background: var(--hover); }
  .off { opacity: .4; }
  .off span { text-decoration: line-through; }
</style>
