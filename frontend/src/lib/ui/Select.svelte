<script>
  import Check from '@lucide/svelte/icons/check';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import { Select } from 'bits-ui';

  // options: [[value, label], …]
  let { value, options, label, onpick } = $props();
  const current = $derived(options.find(([v]) => v === value)?.[1]);
</script>

<Select.Root type="single" {value} onValueChange={onpick}>
  <Select.Trigger class="field select" aria-label={label}><span>{current}</span><ChevronDown size={16} /></Select.Trigger>
  <Select.Portal>
    <Select.Content class="options" sideOffset={5} collisionPadding={8}>
      <Select.Viewport>
        {#each options as [v, name] (v)}
          <Select.Item class="option" value={v} label={name}>
            {#snippet children({ selected })}<span>{name}</span>{#if selected}<Check size={15} />{/if}{/snippet}
          </Select.Item>
        {/each}
      </Select.Viewport>
    </Select.Content>
  </Select.Portal>
</Select.Root>

<style>
  :global(.select) { justify-content: space-between; width: 180px; }
  :global(.select span) { color: var(--text); }
</style>
