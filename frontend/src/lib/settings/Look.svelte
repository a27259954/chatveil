<script>
  import ALargeSmall from '@lucide/svelte/icons/a-large-small';
  import Baseline from '@lucide/svelte/icons/baseline';
  import Blend from '@lucide/svelte/icons/blend';
  import Contrast from '@lucide/svelte/icons/contrast';
  import Layers2 from '@lucide/svelte/icons/layers-2';
  import PaintBucket from '@lucide/svelte/icons/paint-bucket';
  import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
  import SquareDashed from '@lucide/svelte/icons/square-dashed';
  import Type from '@lucide/svelte/icons/type';
  import UnfoldVertical from '@lucide/svelte/icons/unfold-vertical';
  import { onMount } from 'svelte';
  import ColorPicker from '../ui/ColorPicker.svelte';
  import FontPicker from './FontPicker.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Row from '../ui/Row.svelte';
  import Slide from '../ui/Slide.svelte';
  import { api } from '../api.js';
  import { t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';

  const KEYS = ['fontFamily', 'fontSize', 'textColor', 'bgColor', 'outlineColor', 'outlineWidth', 'outlineOpacity', 'shadowColor', 'shadow', 'spacing', 'opacity'];

  // The chat window shows the look over the real desktop or game meanwhile.
  onMount(() => {
    api('Previewing', true);
    return () => api('Previewing', false);
  });

  async function reset() {
    const defaults = await api('Defaults');
    store.save(Object.fromEntries(KEYS.map((k) => [k, defaults[k]])));
  }
</script>

{#snippet slide(key, label, min, max, step, unit)}
  <Slide value={store.config[key]} {label} {min} {max} {step} {unit} oninput={(v) => store.preview({ [key]: v })} onpick={(v) => store.save({ [key]: v })} />
{/snippet}
{#snippet color(key)}
  <ColorPicker value={store.config[key]} label={t(key)} onpreview={(v) => store.preview({ [key]: v })} onpick={(v) => store.save({ [key]: v })} />
{/snippet}

<h2>{t('text')}<IconButton icon={RotateCcw} side="left" label={t('resetLook')} onclick={reset} /></h2>
<Row icon={Type} label={t('font')}><FontPicker onpick={(fontFamily) => store.save({ fontFamily })} /></Row>
<Row icon={ALargeSmall} label={t('fontSize')}>{@render slide('fontSize', t('fontSize'), 10, 40)}</Row>
<Row icon={UnfoldVertical} label={t('spacing')}>{@render slide('spacing', t('spacing'), 0, 16)}</Row>
<Row icon={Baseline} label={t('textColor')}>{@render color('textColor')}</Row>
<Row icon={SquareDashed} label={t('outline')}>{@render color('outlineColor')}{@render slide('outlineWidth', t('outlineWidth'), 0, 3, 0.5)}</Row>
<Row icon={Blend} label={t('outlineOpacity')}>{@render slide('outlineOpacity', t('outlineOpacity'), 0, 100, 5, '%')}</Row>
<Row icon={Layers2} label={t('shadow')}>{@render color('shadowColor')}{@render slide('shadow', t('shadowStrength'), 0, 100, 5, '%')}</Row>

<h2>{t('background')}</h2>
<Row icon={PaintBucket} label={t('bgColor')}>{@render color('bgColor')}</Row>
<Row icon={Contrast} label={t('opacity')} tip={t('opacityTip')}>{@render slide('opacity', t('opacity'), 0, 100, 5, '%')}</Row>
