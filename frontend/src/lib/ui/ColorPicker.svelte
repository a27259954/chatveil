<script>
  import { Popover } from 'bits-ui';
  import { hexToHsv, hsvToHex } from './color.js';
  import { t } from '../i18n/i18n.svelte.js';

  // onpreview is called while dragging, onpick once a color has been chosen.
  let { value, label, onpreview, onpick } = $props();
  const PRESETS = ['#ffffff', '#ededf0', '#9b9ba7', '#141418', '#000000', '#a78bfa', '#7dd3fc', '#86efac', '#fde047', '#f0616d'];

  let open = $state(false);
  // Kept as HSV, because grays and black lose their hue as a color code.
  let hsv = $state.raw({ h: 0, s: 0, v: 0 });
  let bad = $state(false);
  const hex = $derived(hsvToHex(hsv));

  function toggled(next) {
    if (next) hsv = hexToHsv(value);
    bad = false;
  }
  function change(part, done) {
    hsv = { ...hsv, ...part };
    bad = false;
    (done ? onpick : onpreview)(hsvToHex(hsv));
  }
  function choose(color) {
    hsv = hexToHsv(color);
    bad = false;
    onpick(color);
  }

  const clamp = (n) => Math.min(1, Math.max(0, n));
  const fromArea = (x, y) => ({ s: x, v: 1 - y });
  const fromHue = (x) => ({ h: x * 360 });

  function drag(convert) {
    return (e) => {
      const node = e.currentTarget;
      const read = (ev) => {
        const r = node.getBoundingClientRect();
        return convert(clamp((ev.clientX - r.left) / r.width), clamp((ev.clientY - r.top) / r.height));
      };
      node.setPointerCapture(e.pointerId);
      change(read(e));
      node.onpointermove = (ev) => change(read(ev));
      node.onpointerup = node.onpointercancel = () => {
        node.onpointermove = node.onpointerup = node.onpointercancel = null;
        change({}, true);
      };
    };
  }

  function areaKey(e) {
    const step = e.shiftKey ? 0.1 : 0.01;
    const move = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, step], ArrowDown: [0, -step] }[e.key];
    if (!move) return;
    e.preventDefault();
    change({ s: clamp(hsv.s + move[0]), v: clamp(hsv.v + move[1]) }, true);
  }
  function hueKey(e) {
    const step = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1 }[e.key];
    if (!step) return;
    e.preventDefault();
    change({ h: Math.min(360, Math.max(0, hsv.h + step * (e.shiftKey ? 10 : 1))) }, true);
  }
  function typed(e) {
    const m = /^#?([0-9a-f]{6}|[0-9a-f]{3})$/i.exec(e.currentTarget.value.trim());
    bad = !m;
    if (m) choose(`#${m[1].length === 3 ? [...m[1]].map((c) => c + c).join('') : m[1]}`.toLowerCase());
  }
</script>

<Popover.Root bind:open onOpenChange={toggled}>
  <Popover.Trigger class="swatch" aria-label={label} title={label} style="--c:{value}" />
  <Popover.Portal>
    <Popover.Content class="picker" side="bottom" align="end" sideOffset={6} collisionPadding={8}>
      <div class="area" role="slider" tabindex="0" aria-label={t('saturation')} aria-valuenow={Math.round(hsv.v * 100)}
        aria-valuetext="{Math.round(hsv.s * 100)}%, {Math.round(hsv.v * 100)}%"
        style:--h={hsv.h} onpointerdown={drag(fromArea)} onkeydown={areaKey}>
        <i style:left="{hsv.s * 100}%" style:top="{(1 - hsv.v) * 100}%" style:background={hex}></i>
      </div>
      <div class="hue" role="slider" tabindex="0" aria-label={t('hue')} aria-valuemin="0" aria-valuemax="360" aria-valuenow={Math.round(hsv.h)}
        onpointerdown={drag(fromHue)} onkeydown={hueKey}>
        <i style:left="{hsv.h / 3.6}%" style:background="hsl({hsv.h} 100% 50%)"></i>
      </div>
      <div class="presets">
        {#each PRESETS as c}<button type="button" class={{ on: c === hex }} style:--c={c} aria-label={c} title={c} onclick={() => choose(c)}></button>{/each}
      </div>
      <label class={['field', bad && 'bad']}><span class="dot" style:background={hex}></span>
        <input value={hex} onchange={typed} onkeydown={(e) => e.key === 'Enter' && typed(e)} aria-label={t('hex')} maxlength="7" spellcheck="false" autocomplete="off">
      </label>
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>

<style>
  :global(.swatch) { width: 42px; height: 28px; border-radius: 7px; border: 1px solid var(--muted); background: var(--c); flex: none; }
  :global(.swatch:hover), :global(.swatch[data-state=open]) { border-color: var(--accent); }
  :global(.picker) { z-index: 40; width: 236px; display: grid; gap: 11px; padding: 11px; border: 1px solid var(--line); border-radius: 10px; background: var(--raised); }
  .area, .hue { position: relative; touch-action: none; cursor: crosshair; }
  .area { height: 132px; border-radius: 7px; background: linear-gradient(to top, #000, transparent), linear-gradient(to right, #fff, hsl(var(--h) 100% 50%)); }
  .hue { height: 12px; border-radius: 6px; background: linear-gradient(to right, #f00, #ff0, #0f0, #0ff, #00f, #f0f, #f00); }
  i { position: absolute; width: 16px; height: 16px; margin-left: -8px; border: 2px solid #fff; border-radius: 50%; box-shadow: 0 0 0 1px #0008; pointer-events: none; }
  .area i { margin-top: -8px; }
  .hue i { top: -2px; }
  .presets { display: flex; justify-content: space-between; }
  .presets button { width: 18px; height: 18px; border-radius: 5px; background: var(--c); border: 1px solid #8886; }
  .presets button:hover, .presets .on { outline: 2px solid var(--accent); outline-offset: 1px; }
  .field { background: var(--bg); }
  .dot { width: 14px; height: 14px; border-radius: 4px; border: 1px solid #8886; flex: none; }
  .field input { font-family: Consolas, monospace; user-select: text; }
</style>
