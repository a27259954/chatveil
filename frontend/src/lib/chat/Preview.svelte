<script>
  // Shown while the look is being changed and there are no real messages.
  import Message from './Message.svelte';
  import { t } from '../i18n/i18n.svelte.js';

  const at = Date.now();
  const here = { name: 'A', main: true };
  const there = { name: 'B' };
  const samples = $derived([
    ['Amy', '#ff69b4', here, t('sample1')], ['Bob', '#1e90ff', there, t('sample2')], ['Leo', '#00c875', here, t('sample3')],
  ].map(([name, color, source, text]) => ({ kind: 'msg', name, color, source, shared: true, fragments: [{ t: text }], time: at })));
</script>

<section aria-label={t('preview')}>
  <div class="chat-text outlined">
    {#each samples as message}<Message {message} />{/each}
  </div>
</section>

<style>
  section { padding: 8px 0; overflow: hidden; pointer-events: none; }
</style>
