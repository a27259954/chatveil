<script>
  import Crown from '@lucide/svelte/icons/crown';
  import Gavel from '@lucide/svelte/icons/gavel';
  import Gem from '@lucide/svelte/icons/gem';
  import MessageCircle from '@lucide/svelte/icons/message-circle';
  import Search from '@lucide/svelte/icons/search';
  import Shield from '@lucide/svelte/icons/shield';
  import Users from '@lucide/svelte/icons/users';
  import Avatar from './ui/Avatar.svelte';
  import Tip from './ui/Tip.svelte';
  import { api } from './api.js';
  import { number, t } from './i18n/i18n.svelte.js';
  import { store } from './store.svelte.js';

  const MAX_ROWS = 500;
  const ROLES = {
    broadcaster: { icon: Crown, color: '#f0616d' },
    lead_moderator: { icon: Gavel, color: '#3ecf8e' },
    moderator: { icon: Shield, color: '#3ecf8e' },
    vip: { icon: Gem, color: '#f472b6' },
  };

  let data = $state.raw(null);
  let query = $state('');

  // Only refresh while the list can be seen.
  $effect(() => {
    if (store.hidden) return;
    let active = true;
    const load = () => api('Roster').then((r) => { if (active) data = r; }).catch(console.error);
    load();
    const timer = setInterval(load, 5000);
    return () => { active = false; clearInterval(timer); };
  });

  const groups = $derived.by(() => {
    const q = query.trim().toLowerCase();
    let room = MAX_ROWS;
    return (data?.groups ?? []).map((g, i) => {
      const all = g.viewers ?? [];
      const found = q ? all.filter((v) => v.login.includes(q) || v.name.toLowerCase().includes(q)) : all;
      const rows = found.slice(0, room);
      room -= rows.length;
      return { id: g.room, main: i === 0, count: found.length, rows };
    }).filter((g) => g.count);
  });
  // The channel whose viewers are at the top of the list, shown next to the search.
  let list = $state();
  let topId = $state('');
  const top = $derived(groups.find((g) => g.id === topId) ?? groups[0]);
  function onscroll() {
    const above = [...list.querySelectorAll('h2')].findLast((h) => h.offsetTop <= list.scrollTop);
    topId = above?.dataset.room ?? '';
  }

  const official = $derived(data?.source === 'api');
  const own = $derived(store.login && store.main?.role === 'broadcaster');
  // What the list is based on, and what is missing from it.
  const about = $derived([data?.note && `list_${data.note}`, official ? 'list_official' : 'list_irc', !own && 'list_roles'].filter(Boolean));
</script>

<div class="top">
  {#if top && (groups.length > 1 || !top.main)}
    <span class="room"><Avatar room={store.known[top.id]} /><b>{store.known[top.id]?.name ?? '…'}</b></span>
  {/if}
  <label class="field"><Search size={14} /><input bind:value={query} placeholder={t('search')} aria-label={t('search')} spellcheck="false"></label>
  <Tip text={about.map((key) => t(key)).join(' ').replaceAll('。 ', '。')}>
    {#snippet children(props)}<span {...props} class="stat"><Users size={14} />{number(top && !top.main ? top.count : data?.total ?? 0)}</span>{/snippet}
  </Tip>
</div>

<div class="list" bind:this={list} {onscroll}>
  {#each groups as g (g.id)}
    {#if !g.main}
      <h2 data-room={g.id}>
        <Avatar room={store.known[g.id]} />{store.known[g.id]?.name ?? '…'}
        <span class="stat"><MessageCircle size={12} />{number(g.count)}</span>
      </h2>
    {/if}
    {#each g.rows as v}
      {const role = $derived(ROLES[v.role])}
      <div class={['person', !v.spoke && 'quiet']} title={v.login}>
        <span class="role" title={role && t(`role_${v.role}`)} style:color={role?.color}>{#if role}<role.icon size={13} />{/if}</span>
        <span class="who">{v.name}</span>
        {#if v.spoke && g.main}<span class="spoke" title={t('hasWritten')}><MessageCircle size={12} /></span>{/if}
      </div>
    {/each}
    {#if g.count > g.rows.length}<div class="more">+{number(g.count - g.rows.length)}</div>{/if}
  {/each}
</div>

<style>
  .top { display: flex; align-items: center; gap: 11px; padding: 9px 12px; }
  .field { flex: 1; }
  .room { display: flex; align-items: center; gap: 7px; min-width: 0; max-width: 40%; }
  .room b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 14px; font-weight: 600; }
  .list { position: relative; flex: 1; overflow-y: auto; padding-bottom: 8px; min-height: 0; margin-right: 7px; }
  h2 { display: flex; align-items: center; gap: 7px; padding: 12px 12px 5px; font-size: 13px; font-weight: 600; }
  h2 .stat { font-weight: 400; }
  .person { display: flex; align-items: center; gap: 7px; height: 28px; padding: 0 14px 0 12px; content-visibility: auto; contain-intrinsic-height: 28px; }
  .person:hover { background: #8882; }
  .quiet .who { color: var(--muted); }
  .role { display: grid; width: 14px; flex: none; }
  .who { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; user-select: text; }
  .spoke { display: grid; color: var(--muted); }
  .more { padding: 3px 33px; color: var(--muted); }
</style>
