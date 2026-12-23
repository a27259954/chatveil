<script>
  import Award from '@lucide/svelte/icons/award';
  import CircleUserRound from '@lucide/svelte/icons/circle-user-round';
  import Clock from '@lucide/svelte/icons/clock';
  import Eye from '@lucide/svelte/icons/eye';
  import Hourglass from '@lucide/svelte/icons/hourglass';
  import Smile from '@lucide/svelte/icons/smile';
  import Users from '@lucide/svelte/icons/users-round';
  import Row from '../ui/Row.svelte';
  import Toggle from '../ui/Toggle.svelte';
  import { t } from '../i18n/i18n.svelte.js';
  import { store } from '../store.svelte.js';
</script>

{#snippet toggle(icon, key, tip)}
  <Row {icon} label={t(key)} {tip}><Toggle checked={store.config[key]} label={t(key)} onpick={(v) => store.save({ [key]: v })} /></Row>
{/snippet}

<h2>{t('topBar')}</h2>
{@render toggle(CircleUserRound, 'showName')}
{@render toggle(Eye, 'showViewers')}
{@render toggle(Hourglass, 'showUptime')}

<h2>{t('messages')}</h2>
{@render toggle(Users, 'showSources', t('showSourcesTip'))}
{@render toggle(Clock, 'showTimestamps')}
{@render toggle(Award, 'showBadges')}
{@render toggle(Smile, 'animatedEmotes', t('animatedTip'))}
