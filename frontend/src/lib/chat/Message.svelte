<script>
  import Avatar from '../ui/Avatar.svelte';
  import { clock, t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  let { message: m } = $props();
  const NOTICES = {
    sub: 'sub', primepaidupgrade: 'sub', giftpaidupgrade: 'sub', resub: 'resub',
    subgift: 'gift', submysterygift: 'gift', raid: 'raid', announcement: 'announcement',
  };
  const notice = $derived(NOTICES[m.noticeId]);
  const source = $derived(m.source ?? store.known[m.room]); // the preview brings its own
  const color = $derived(/^#[0-9a-f]{6}$/i.test(m.color ?? '') ? m.color : null);
</script>

<!-- There are many badges and emotes, so they use plain titles instead of Tip. -->
<div class={['m', m.kind === 'notice' && 'notice', m.action && 'action']} data-key={m.key}>
  {#if m.shared && store.config.showSources}<span class="src"><Avatar room={source} title={source?.name} /></span>{/if}
  {#if store.config.showTimestamps}<time>{clock(m.time)}</time>{/if}
  {#if m.kind === 'notice'}
    <span class="event">{t(notice ? `notice_${notice}` : 'notice')}</span>{m.notice}
    {#if m.fragments}<br>{/if}
  {/if}
  {#if m.kind !== 'notice' || m.fragments}
    {#each store.config.showBadges ? (m.badges ?? []) : [] as b}<img class="badge" src={b.url} alt={b.name} title={b.name}>{/each}<b
      style:--user={color} title={m.login}>{m.name}</b>
    <span class="text">
      {#each m.fragments ?? [] as f}{#if f.u}<img src={f.u} alt={f.t} title={f.t}>{:else}{f.t}{/if}{/each}
    </span>
  {/if}
</div>

<style>
  .m { padding: calc(var(--gap) / 2 + 1px) 12px; overflow-wrap: anywhere; contain: content; user-select: text; }
  .m:hover { background: #8882; }
  img { height: 1.7em; vertical-align: middle; }
  .badge { height: 1.15em; margin-right: 3px; border-radius: 2px; }
  time { color: var(--muted); font-size: .8em; margin-right: 4px; }
  b { font-weight: 600; margin-right: 3px; color: oklch(from var(--user, var(--accent)) clamp(var(--name-min), l, var(--name-max)) c h); }
  .action .text { font-style: italic; }
  .src { --size: 1.25em; margin: 0 7px 0 2px; }
  .event { display: inline-block; padding: 0 6px; margin-right: 3px; border-radius: 4px; font-size: .78em; font-weight: 600; background: var(--accent); color: #15151a; -webkit-text-stroke: 0; text-shadow: none; }
  .notice { margin: 3px 8px; padding: 5px 8px; border-radius: 7px; background: #a78bfa24; }
</style>
