<script>
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import { errorText, t } from './i18n/i18n.svelte.js';
  import { store } from './store.svelte.js';

  let { onclose } = $props();
  let value = $state(store.config.channel ?? '');
  let error = $state('');

  async function submit(e) {
    e.preventDefault();
    try {
      await store.connect(value);
      onclose?.();
    } catch (err) {
      error = errorText(err);
    }
  }
  const focus = (node) => { node.focus(); node.select(); };
</script>

<form onsubmit={submit} onfocusout={(e) => !e.currentTarget.contains(e.relatedTarget) && onclose?.()}>
  <div class={['field', error && 'bad']}>
    <input
      bind:value {@attach focus} oninput={() => (error = '')}
      onkeydown={(e) => e.key === 'Escape' && onclose?.()}
      placeholder={t('channel')} aria-label={t('channel')} autocomplete="off" spellcheck="false">
    <button class="go" aria-label={t('connect')}><ArrowRight size={16} /></button>
  </div>
  {#if error}<p role="alert">{error}</p>{/if}
</form>

<style>
  form { position: relative; flex: 1; min-width: 0; --wails-draggable: no-drag; }
  .field { padding-right: 3px; }
  .go { display: grid; place-items: center; width: 24px; height: 24px; border-radius: 5px; background: var(--accent); color: #17171c; }
  p { position: absolute; top: 34px; left: 0; z-index: 5; padding: 4px 9px; border-radius: 6px; background: #4a2429; font-size: 12px; }
</style>
