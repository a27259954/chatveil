<script>
  // One setting: icon and name on the left, the control on the right.
  import Info from '@lucide/svelte/icons/info';
  import Tip from './Tip.svelte';
  let { icon: Icon, label, tip, children } = $props();
</script>

<div class="row">
  <span class="label"><Icon size={18} />{label}
    {#if tip}
      <Tip text={tip}>{#snippet children(props)}<span {...props} class="info"><Info size={14} /></span>{/snippet}</Tip>
    {/if}
  </span>
  <span class="control">{@render children()}</span>
</div>

<style>
  .row { display: flex; align-items: center; justify-content: space-between; gap: 20px; min-height: 46px; }
  .label { display: inline-flex; align-items: center; gap: 11px; min-width: 0; line-height: 1.3; }
  .label > :global(svg) { flex: none; color: var(--muted); }
  .info { display: grid; color: var(--muted); margin-left: -4px; }
  .control { display: flex; align-items: center; justify-content: flex-end; gap: 12px; flex: none; }
  /* Sliders and fields line up; switches and buttons leave the room to the name. */
  .control:has(> :global(:is(.slider, .field))) { flex: 0 1 260px; min-width: 190px; }
</style>
