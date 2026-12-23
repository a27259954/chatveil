<script>
  import Check from '@lucide/svelte/icons/check';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import { Combobox } from 'bits-ui';
  import { api } from '../api.js';
  import { t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  let { onpick } = $props();
  const SYSTEM = $derived(t('systemFont'));

  let fonts = $state.raw([]);
  let open = $state(false);
  let query = $state('');
  let saved = $state(''); // the font really chosen; while the list is open, config may only be a preview
  api('Fonts').then((list) => (fonts = list ?? []));

  const found = $derived.by(() => {
    const q = query.trim().toLowerCase();
    return [SYSTEM, ...fonts].filter((f) => f.toLowerCase().includes(q));
  });
  const family = (item) => (item === SYSTEM ? '' : item);
  const chosen = $derived((open ? saved : store.config.fontFamily) || SYSTEM);

  function pick(item) {
    if (!item) return;
    saved = family(item);
    onpick(saved);
  }
  function show() {
    if (open) return;
    saved = store.config.fontFamily;
    query = '';
    open = true;
  }
  // Highlighting an option previews it. Closing without a choice reverts that.
  function toggled(next) {
    if (next) return show();
    open = false;
    store.preview({ fontFamily: saved });
  }
</script>

<Combobox.Root type="single" value={chosen} onValueChange={pick} allowDeselect={false} inputValue={open ? query : chosen} bind:open={() => open, toggled}>
  <label class="field font">
    <Combobox.Input aria-label={t('font')} placeholder={chosen} spellcheck={false}
      onfocus={show} onclick={show} oninput={(e) => (query = e.currentTarget.value)} />
    <ChevronDown size={16} />
  </label>
  <Combobox.Portal>
    <Combobox.Content class="options" sideOffset={5} collisionPadding={8}>
      <Combobox.Viewport>
        {#each found as item (item)}
          <Combobox.Item class="option" value={item} label={item} onHighlight={() => open && store.preview({ fontFamily: family(item) })}>
            {#snippet children({ selected })}
              <span>{item}</span>
              {#if selected}<Check size={15} />{:else}<span class="font-sample" style:font-family={`"${family(item)}", var(--ui-font)`}>永 Aa</span>{/if}
            {/snippet}
          </Combobox.Item>
        {:else}
          <div class="font-empty">{t('noFont')}</div>
        {/each}
      </Combobox.Viewport>
    </Combobox.Content>
  </Combobox.Portal>
</Combobox.Root>

<style>
  .font { width: 220px; }
  :global(.option .font-sample) { flex: none; color: var(--muted); font-size: 15px; }
  :global(.font-empty) { padding: 9px; color: var(--muted); font-size: 14px; }
</style>
