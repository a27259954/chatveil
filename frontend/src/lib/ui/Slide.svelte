<script>
  import { Slider } from 'bits-ui';
  // oninput is called while dragging, onpick once a value has been chosen.
  let { value, label, min = 0, max = 100, step = 1, unit = '', oninput, onpick } = $props();
</script>

<Slider.Root type="single" {min} {max} {step} {value} class="slider" onValueChange={oninput} onValueCommit={onpick}>
  <Slider.Range class="slider-range" />
  <Slider.Thumb index={0} class="slider-thumb" aria-label={label} />
</Slider.Root>
<output>{value}{unit}</output>

<style>
  output { width: 40px; flex: none; text-align: right; color: var(--muted); font-size: 13px; font-variant-numeric: tabular-nums; }
  :global(.slider) { position: relative; display: flex; align-items: center; flex: 1; min-width: 60px; height: 22px; touch-action: none; cursor: pointer; }
  :global(.slider)::before { content: ''; position: absolute; inset: 9px 0; border-radius: 4px; background: var(--hover); }
  :global(.slider-range) { position: absolute; height: 4px; border-radius: 4px; background: var(--accent); }
  :global(.slider-thumb) { width: 16px; height: 16px; border-radius: 50%; background: #fff; }
</style>
