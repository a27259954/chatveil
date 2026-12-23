<script>
  import Clock from '@lucide/svelte/icons/clock';
  import Eye from '@lucide/svelte/icons/eye';
  import Ghost from '@lucide/svelte/icons/ghost';
  import Settings from '@lucide/svelte/icons/settings';
  import Users from '@lucide/svelte/icons/users';
  import X from '@lucide/svelte/icons/x';
  import ChannelForm from './ChannelForm.svelte';
  import IconButton from './ui/IconButton.svelte';
  import Tip from './ui/Tip.svelte';
  import { api } from './api.js';
  import { compact, prettyHotkey } from './format.js';
  import { clock, number, t } from './i18n/i18n.svelte.js';
  import { store } from './store.svelte.js';

  let editing = $state(false);
  const LIGHTS = { live: 'live', off: 'offline', busy: 'connecting' };
  const name = $derived(store.main?.name ?? store.config.channel);
  const startedAt = $derived(store.main?.live ? clock(store.main.startedAt) : '');
  const light = $derived(store.status === 'notfound' ? t('notFound', { name: store.config.channel }) : t(LIGHTS[store.light]));
</script>

<header>
  {#if editing}
    <ChannelForm onclose={() => (editing = false)} />
  {:else if store.config.channel}
    <!-- The light always stays, so the channel can be changed even without its name. -->
    <Tip text={channelTip}>
      {#snippet children(props)}
        <button {...props} class="channel" aria-label={`${name}, ${light}. ${t('changeChannel')}`} onclick={() => (editing = true)}>
          <span class={['light', store.light]}></span>{#if store.config.showName}<span class="name">{name}</span>{/if}
        </button>
      {/snippet}
    </Tip>
    {#if store.main?.live && store.config.showViewers}
      <Tip text={t('watching', { n: number(store.main.viewers) })}>
        {#snippet children(props)}<span {...props} class="stat"><Eye size={13} />{compact(store.main.viewers)}</span>{/snippet}
      </Tip>
    {/if}
    {#if store.main?.live && store.config.showUptime}
      <Tip text={t('liveSince', { time: startedAt })}>
        {#snippet children(props)}<span {...props} class="stat time"><Clock size={12} />{store.uptime}</span>{/snippet}
      </Tip>
    {/if}
  {/if}
  {#if !editing}<span class="gap"></span>{/if}
  <nav>
    <IconButton icon={Users} label={t('chatters')} on={store.view === 'roster'} onclick={() => store.toggleView('roster')} />
    <IconButton icon={Settings} label={t('settings')} on={store.view === 'settings'} onclick={() => store.toggleView('settings')} />
    <IconButton icon={Ghost} label={t('clickThroughKey', { key: prettyHotkey(store.config.hotkey) || t('noHotkey') })} onclick={() => store.vanish()} />
    <IconButton icon={X} label={t('hideToTray')} onclick={() => api('HideWindow')} />
  </nav>
</header>

{#snippet channelTip()}
  {#if store.main?.live}
    <div>{store.config.showName ? '' : `${name} · `}{store.main.title}</div>
    <div style="color: #b9b9c4">{store.main.game}</div>
  {:else}{store.config.showName ? '' : `${name} · `}{light}{/if}
{/snippet}

<style>
  header { display: flex; align-items: center; gap: 9px; height: 42px; padding: 0 6px 0 13px; background: var(--raised); flex: none; --wails-draggable: drag; cursor: default; }
  nav { display: flex; flex: none; --wails-draggable: no-drag; }
  .gap { flex: 1; }
  .channel { display: flex; align-items: center; gap: 9px; min-width: 0; height: 28px; margin-left: -5px; padding: 0 5px; border-radius: 6px; font-weight: 600; --wails-draggable: no-drag; }
  .channel:hover { background: var(--hover); }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .stat { font-size: 13px; flex: none; }
  @media (max-width: 360px) { .time { display: none; } }
</style>
