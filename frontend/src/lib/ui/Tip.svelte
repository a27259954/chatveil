<script>
  import { Tooltip } from 'bits-ui';
  // children receives the attributes to spread on the trigger element.
  let { text, side = 'bottom', children } = $props();
</script>

<Tooltip.Root>
  <Tooltip.Trigger>
    {#snippet child({ props })}{@render children(props)}{/snippet}
  </Tooltip.Trigger>
  <Tooltip.Portal>
    <Tooltip.Content class="tip" {side} sideOffset={5} collisionPadding={6}>
      {#if typeof text === 'string'}{text}{:else}{@render text()}{/if}
    </Tooltip.Content>
  </Tooltip.Portal>
</Tooltip.Root>
