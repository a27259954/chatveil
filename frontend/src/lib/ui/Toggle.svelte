<script>
  import { Switch } from 'bits-ui';
  let { checked, label, onpick } = $props();
</script>

<Switch.Root class="switch" aria-label={label} {checked} onCheckedChange={onpick}><Switch.Thumb class="switch-thumb" /></Switch.Root>

<style>
  :global(.switch) { width: 38px; height: 22px; padding: 2px; border-radius: 99px; background: #4b4b56; flex: none; }
  :global(.switch[data-state=checked]) { background: var(--accent); }
  :global(.switch-thumb) { display: block; width: 18px; height: 18px; border-radius: 50%; background: #fff; }
  :global(.switch-thumb[data-state=checked]) { transform: translateX(16px); }
</style>
