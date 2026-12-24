<script>
  // A channel, ringed in green if it is the connected one. --size sets its size.
  let { room, title } = $props();
</script>

{#if room?.avatar}
  <img class={['avatar', room.main && 'main']} src={room.avatar} alt={room.name} {title}>
{:else}
  <span class={['avatar', room?.main && 'main']} {title}>{room?.name?.[0] ?? '?'}</span>
{/if}

<style>
  .avatar { display: inline-grid; place-items: center; width: var(--size, 20px); height: var(--size, 20px); flex: none; border-radius: 50%; vertical-align: middle; background: #55555f; color: #ededf0; font-size: calc(var(--size, 20px) * .55); line-height: 1; box-shadow: 0 0 0 2px #8b8b96; -webkit-text-stroke: 0; text-shadow: none; }
  .main { box-shadow: 0 0 0 2px var(--live); }
</style>
