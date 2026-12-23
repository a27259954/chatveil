<script>
  import Tip from './Tip.svelte';
  let { icon: Icon, label, on = false, onclick, side } = $props();
</script>

<Tip text={label} {side}>
  {#snippet children(props)}
    <button {...props} type="button" class={['icon-btn', on && 'on']} aria-label={label} {onclick}><Icon size={18} /></button>
  {/snippet}
</Tip>
