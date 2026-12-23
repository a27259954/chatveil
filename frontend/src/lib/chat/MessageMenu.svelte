<script>
  // One menu for the whole log, instead of one per message.
  import Ban from '@lucide/svelte/icons/ban';
  import Reply from '@lucide/svelte/icons/reply';
  import Timer from '@lucide/svelte/icons/timer';
  import Trash2 from '@lucide/svelte/icons/trash-2';
  import { ContextMenu } from 'bits-ui';
  import Avatar from '../ui/Avatar.svelte';
  import { plainText } from '../format.js';
  import { duration, t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  let { children } = $props();
  const TIMEOUTS = [60, 600, 3600, 86400];

  let m = $state.raw(null);
  let wasPinned = true;

  function open(e, show) {
    if (!store.canManage) return;
    const key = Number(e.target.closest('[data-key]')?.dataset.key);
    m = store.messages.find((x) => x.key === key);
    if (m) show(e);
    else e.preventDefault();
  }
  // Hold the log still while the menu is open.
  function toggled(isOpen) {
    if (isOpen) {
      wasPinned = store.pinned;
      store.pinned = false;
    } else if (wasPinned) store.pinned = true;
  }
</script>

<ContextMenu.Root onOpenChange={toggled}>
  <ContextMenu.Trigger>
    {#snippet child({ props })}{@render children({ ...props, oncontextmenu: (e) => open(e, props.oncontextmenu) })}{/snippet}
  </ContextMenu.Trigger>
  <ContextMenu.Portal>
    <!-- Below the pointer, so that it can move sideways to stay inside a narrow window. -->
    <ContextMenu.Content class="menu" side="bottom" collisionPadding={8} onCloseAutoFocus={(e) => e.preventDefault()}>
      {#if m}
        <div class="menu-head">
          <div class="who"><b>{m.name}</b>{#if m.shared}<Avatar room={store.known[m.room]} /><span>{store.known[m.room]?.name}</span>{/if}</div>
          <!-- In a fast chat the click may land on another message, so show which one it is. -->
          <div class="quote">{plainText(m) || m.notice}</div>
          {#if m.foreign && !m.protected}<p>{t('otherChannel')}</p>{/if}
          {#if m.protected}<p>{t('protected')}</p>{/if}
        </div>
        {#if m.kind === 'msg'}
          <ContextMenu.Item class="menu-item" onSelect={() => (store.reply = m)}><Reply size={16} />{t('reply')}</ContextMenu.Item>
        {/if}
        {#if !m.protected}
          <ContextMenu.Item class="menu-item" onSelect={() => store.remove(m)}><Trash2 size={16} />{t('delete')}</ContextMenu.Item>
          <div class="menu-row"><Timer size={16} />{t('timeout')}
            {#each TIMEOUTS as seconds}
              <ContextMenu.Item class="menu-chip" aria-label="{t('timeout')} {duration(seconds)}" onSelect={() => store.ban(m, seconds)}>{duration(seconds)}</ContextMenu.Item>
            {/each}
          </div>
          <ContextMenu.Item class="menu-item danger" onSelect={() => store.ban(m, 0)}><Ban size={16} />{t('ban')}</ContextMenu.Item>
        {/if}
      {/if}
    </ContextMenu.Content>
  </ContextMenu.Portal>
</ContextMenu.Root>

<style>
  :global(.menu) { z-index: 40; width: 268px; padding: 4px; border: 1px solid var(--line); border-radius: 9px; background: var(--raised); font-size: 14px; outline: none; }
  :global(.menu-item), .menu-row { display: flex; align-items: center; gap: 9px; height: 32px; padding: 0 9px; border-radius: 6px; }
  :global(.menu-item) { cursor: pointer; outline: none; }
  :global(.menu-item[data-highlighted]) { background: var(--hover); }
  :global(.menu .danger) { color: var(--off); }
  .menu-row { gap: 4px; padding-right: 4px; white-space: nowrap; }
  .menu-row > :global(svg) { margin-right: 5px; }
  :global(.menu-chip) { flex: 1; padding: 2px 0; border-radius: 5px; background: var(--bg); text-align: center; font-size: 12.5px; cursor: pointer; outline: none; }
  :global(.menu-chip:first-of-type) { margin-left: 5px; }
  :global(.menu-chip[data-highlighted]) { background: var(--accent); color: #17171c; }
  .menu-head { padding: 5px 9px 7px; margin-bottom: 4px; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
  .who { --size: 17px; display: flex; align-items: center; gap: 7px; }
  .who span { color: var(--muted); font-size: 12.5px; }
  .quote { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .menu-head p { color: var(--muted); font-size: 12px; }
</style>
