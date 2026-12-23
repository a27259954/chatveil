<script>
  import Reply from '@lucide/svelte/icons/reply';
  import SendHorizontal from '@lucide/svelte/icons/send-horizontal';
  import X from '@lucide/svelte/icons/x';
  import { plainText } from '../format.js';
  import { t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  let input = $state();
  // In a Shared Chat, Twitch always delivers to every channel, so say so up front.
  const placeholder = $derived(store.shared ? t('sayEverywhere', { n: store.rooms.length }) : t('say'));

  $effect(() => { if (store.reply) input?.focus(); });

  function submit(e) {
    e.preventDefault();
    store.send();
  }
</script>

<form onsubmit={submit}>
  {#if store.reply}
    <div class="reply"><Reply size={14} /><b>{store.reply.name}</b><span>{plainText(store.reply)}</span>
      <button type="button" aria-label={t('cancelReply')} title={t('cancelReply')} onclick={() => (store.reply = null)}><X size={14} /></button>
    </div>
  {/if}
  <div class="field">
    <input bind:this={input} bind:value={store.draft} {placeholder} aria-label={placeholder} maxlength="500" autocomplete="off"
      onkeydown={(e) => { if (e.key === 'Escape') store.reply = null; }}>
    <button aria-label={t('send')} title={t('send')} disabled={store.sending || !store.draft.trim()}><SendHorizontal size={16} /></button>
  </div>
</form>

<style>
  form { flex: none; padding: 6px 18px 9px 9px; }
  .field { padding-right: 4px; }
  button { display: grid; place-items: center; width: 26px; height: 26px; flex: none; border-radius: 5px; color: var(--accent); }
  button:hover:enabled { background: var(--hover); }
  button:disabled { color: var(--muted); opacity: .5; cursor: default; }
  .reply { display: flex; align-items: center; gap: 6px; padding: 0 0 4px 5px; color: var(--muted); font-size: 13px; }
  .reply > :global(svg) { flex: none; }
  .reply b { color: var(--text); font-weight: 600; white-space: nowrap; }
  .reply span { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .reply button { width: 22px; height: 22px; color: var(--muted); }
</style>
