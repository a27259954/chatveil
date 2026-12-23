<script>
  import ArrowDown from '@lucide/svelte/icons/arrow-down';
  import SearchX from '@lucide/svelte/icons/search-x';
  import { tick } from 'svelte';
  import ChannelForm from '../ChannelForm.svelte';
  import Composer from './Composer.svelte';
  import Message from './Message.svelte';
  import MessageMenu from './MessageMenu.svelte';
  import { t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  let log = $state();
  const visible = $derived(store.muted.size ? store.messages.filter((m) => !store.muted.has(m.room)) : store.messages);
  const toEnd = () => { if (store.pinned && log) log.scrollTop = log.scrollHeight; };

  $effect(() => {
    visible;
    store.vanished;
    store.config;
    if (store.pinned) tick().then(toEnd);
  });
  $effect(() => {
    if (!log) return;
    const observer = new ResizeObserver(toEnd);
    observer.observe(log);
    return () => observer.disconnect();
  });

  function onwheel(e) {
    if (e.deltaY < 0 && log.scrollHeight > log.clientHeight) store.pinned = false;
  }
  function onscroll() {
    if (!store.pinned && log.scrollHeight - log.scrollTop - log.clientHeight < 30) store.pinned = true;
  }
</script>

{#if !store.config.channel || store.status === 'notfound'}
  <div class="start">
    {#if store.status === 'notfound'}<p><SearchX size={16} />{t('notFound', { name: store.config.channel })}</p>{/if}
    <ChannelForm />
  </div>
{:else}
  <div class="pane">
    <!-- Images change the height once they load; onloadcapture scrolls back to the end. -->
    <MessageMenu>
      {#snippet children(props)}
        <div {...props} class="log chat-text outlined" bind:this={log} {onscroll} {onwheel} onloadcapture={toEnd} role="log">
          {#each visible as message (message.key)}<Message {message} />{/each}
        </div>
      {/snippet}
    </MessageMenu>
    {#if !store.pinned && !store.vanished}
      <button class="latest" aria-label={t('toLatest')} title={t('toLatest')} onclick={() => (store.pinned = true)}><ArrowDown size={18} /></button>
    {/if}
    {#if store.toast && !store.vanished}
      <div class={['toast', store.toast.error && 'error']} role="status">{store.toast.text}
        {#if store.toast.undo}<button onclick={store.toast.undo}>{t('undo')}</button>{/if}
      </div>
    {/if}
  </div>
  {#if store.canManage && !store.vanished}<Composer />{/if}
{/if}

<style>
  .log { height: 100%; overflow-y: auto; padding: 4px 0 8px; margin-right: 7px; }
  .log:focus-visible { outline: none; }
  .pane { position: relative; flex: 1; min-height: 0; }
  .toast { position: absolute; left: 12px; bottom: 12px; max-width: calc(100% - 72px); display: flex; gap: 12px; padding: 6px 12px; border-radius: 7px; background: #3a3a45; color: #ededf0; font-size: 13px; }
  .toast.error { background: #4a2429; }
  .toast button { flex: none; color: var(--accent); font-weight: 600; }
  .latest { position: absolute; right: 14px; bottom: 12px; display: grid; place-items: center; width: 34px; height: 34px; border-radius: 50%; background: var(--accent); color: #17171c; }
  .start { display: flex; flex-direction: column; justify-content: center; gap: 12px; height: 100%; padding: 0 40px 40px; }
  .start :global(form) { flex: none; }
  .start p { display: flex; align-items: center; justify-content: center; gap: 6px; color: var(--off); }
</style>
