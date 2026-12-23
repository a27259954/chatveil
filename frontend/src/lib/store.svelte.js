import { Events } from '/wails/runtime.js';
import { api } from './api.js';
import { duration, errorText, setLanguage, t } from './i18n/i18n.svelte.js';
import { themeOf } from './theme.js';

const KEEP = 200;         // messages kept; the same as in the backend
const KEEP_PAUSED = 600;  // more while the user has scrolled up

class Store {
  config = $state.raw({});
  offline = $state.raw({});      // overlay ID -> its page can't be reached
  status = $state('');
  rooms = $state.raw([]);
  known = $state.raw({});        // channel ID -> name and avatar; old messages need them after a Shared Chat
  messages = $state.raw([]);
  muted = $state.raw(new Set());
  vanished = $state(false);
  hidden = $state(false);
  pinned = $state(true);
  hotkeyOk = $state(true);
  login = $state('');
  loginCode = $state('');
  loginError = $state('');
  view = $state('chat');         // chat | roster
  previewing = $state(false);    // the look is being changed in the settings window
  page = $state('');             // of the settings window
  now = $state(Date.now());
  reply = $state.raw(null);      // the message being replied to
  draft = $state('');
  sending = $state(false);
  toast = $state.raw(null);      // { text, error, undo }

  main = $derived(this.rooms.find((r) => r.main));
  // Only broadcasters and moderators get to write and moderate.
  canManage = $derived(!!this.login && !!this.main?.role);
  shared = $derived(this.rooms.length > 1);
  light = $derived(
    this.status === 'connecting' || this.status === 'reconnecting' ? 'busy' : this.main?.live ? 'live' : 'off',
  );
  uptime = $derived.by(() => {
    if (!this.main?.live) return '';
    const minutes = Math.max(0, Math.floor((this.now - new Date(this.main.startedAt)) / 60000));
    return `${Math.floor(minutes / 60)}:${String(minutes % 60).padStart(2, '0')}`;
  });

  apply(state) {
    this.config = state.config;
    this.#savedAnimated = state.config.animatedEmotes;
    this.#applyStatus(state);
  }

  #applyStatus(state) {
    this.hotkeyOk = state.hotkeyOk;
    this.login = state.login;
    setLanguage(state.language);
  }

  // Shows a change in both windows. save() also stores it.
  preview(change) {
    this.config = { ...this.config, ...change };
    api('Preview', change);
  }

  theme = $derived(themeOf(this.config));

  setRooms(rooms) {
    this.rooms = rooms ?? [];
    this.now = Date.now();
    const known = { ...this.known };
    for (const r of this.rooms) known[r.id] = { name: r.name, avatar: r.avatar, main: r.main };
    this.known = known;
  }

  receive(items) {
    let next = this.messages;
    for (const it of items) {
      if (it.kind === 'clear') next = it.userId ? next.filter((m) => m.userId !== it.userId) : [];
      else if (it.kind === 'delete') next = next.filter((m) => m.id !== it.id);
      else next = next.concat({ ...it, key: ++this.#seq });
    }
    this.messages = next.slice(-(this.pinned ? KEEP : KEEP_PAUSED));
  }
  #seq = 0;

  toggleMute(id) {
    const next = new Set(this.muted);
    if (!next.delete(id)) next.add(id);
    this.muted = next;
  }

  toggleView(view) {
    this.view = this.view === view ? 'chat' : view;
  }

  #reset() {
    this.messages = [];
    this.pinned = true;
    this.reply = this.toast = null;
  }

  async connect(input) {
    const state = await api('Connect', input);
    this.apply(state);
    this.status = state.status;
    this.rooms = [];
    this.draft = '';
    this.known = {};
    this.muted = new Set();
    this.#reset();
    this.view = 'chat';
  }

  // The settings window has saved a new config.
  configured(state) {
    // The backend then loads the messages again, with the other images.
    if (this.#savedAnimated !== state.config.animatedEmotes) this.#reset();
    this.apply(state);
  }

  // Saves one at a time; changes made meanwhile go into the next round. The
  // config in the response is ignored, as it could undo what the user is changing.
  save(change) {
    this.preview(change);
    this.#dirty = true;
    this.#saving ??= this.#try(() => this.#flush()).finally(() => { this.#saving = null; });
    return this.#saving;
  }
  #dirty = false;
  #saving = null;
  #savedAnimated = false;

  async #flush() {
    while (this.#dirty) {
      this.#dirty = false;
      this.#applyStatus(await api('SaveConfig', this.config));
    }
  }

  showOverlays(overlays) {
    this.config = { ...this.config, overlays };
  }

  saveOverlays(overlays) {
    this.showOverlays(overlays);
    return this.#try(() => api('SaveOverlays', overlays));
  }

  vanish() {
    // Without a shortcut only the tray menu could bring the window back.
    if (this.hotkeyOk && this.config.hotkey) api('ToggleVanish');
    else api('OpenSettings', 'general');
  }

  notify(toast) {
    clearTimeout(this.#toastTimer);
    this.toast = toast;
    this.#toastTimer = setTimeout(() => { this.toast = null; }, toast.undo ? 10000 : 5000);
  }
  #toastTimer = 0;

  async #try(work, toast) {
    try {
      await work();
      if (toast) this.notify(toast);
      return true;
    } catch (e) {
      this.notify({ text: errorText(e), error: true });
      return false;
    }
  }

  // Remove it from the log right away instead of waiting for Twitch.
  async remove(m) {
    if (await this.#try(() => api('DeleteMessage', m.id))) this.receive([{ kind: 'delete', id: m.id }]);
  }

  // 0 seconds is a permanent ban.
  async ban(m, seconds) {
    const { name } = m;
    const done = seconds ? t('timedOut', { name, time: duration(seconds) }) : t('banned', { name });
    const undo = () => this.#try(() => api('Unban', m.userId), { text: t('restored', { name }) });
    if (await this.#try(() => api('Ban', m.userId, seconds), { text: done, undo })) this.receive([{ kind: 'clear', userId: m.userId }]);
  }

  async send() {
    const text = this.draft.trim();
    if (!text || this.sending) return;
    this.sending = true;
    if (await this.#try(() => api('Send', text, this.reply?.id ?? ''))) {
      this.draft = '';
      this.reply = null;
    }
    this.sending = false;
  }

  async signIn() {
    this.loginError = '';
    try {
      const dc = await api('Login');
      this.loginCode = dc.user_code;
      await api('OpenURL', dc.verification_uri);
    } catch (e) {
      this.loginError = e;
    }
  }

  async signOut() {
    await api('Logout');
    this.login = this.loginCode = '';
  }
}

export const store = new Store();

export async function start(settings) {
  Events.On('auth', (e) => {
    store.login = e.data.login ?? '';
    store.loginError = e.data.error ?? '';
    store.loginCode = '';
  });
  if (settings) {
    store.page = location.hash.split('/')[1] ?? '';
    Events.On('page', (e) => { store.page = e.data; });
    Events.On('overlay', (e) => { store.offline = { ...store.offline, [e.data.id]: e.data.offline }; });
    store.apply(await api('State'));
    store.offline = Object.fromEntries((await api('OfflineOverlays')).map((id) => [id, true]));
    return;
  }

  // Wails only reacts within 5 pixels of the window edge, which is hard to hit.
  // It replaces the flags after the page has loaded, so set them on every move,
  // before Wails looks at them.
  window.addEventListener('mousemove', () => {
    const flags = window._wails?.flags;
    if (flags) flags['system.resizeHandleWidth'] = flags['system.resizeHandleHeight'] = 8;
  }, { capture: true, passive: true });
  Events.On('items', (e) => store.receive(e.data));
  Events.On('rooms', (e) => store.setRooms(e.data));
  Events.On('status', (e) => { store.status = e.data; });
  Events.On('hidden', (e) => { store.hidden = e.data; });
  Events.On('vanish', (e) => {
    store.vanished = e.data;
    if (e.data) {
      store.view = 'chat';
      store.pinned = true;
    }
  });
  Events.On('config', (e) => store.configured(e.data));
  Events.On('preview', (e) => { store.config = { ...store.config, ...e.data }; });
  Events.On('previewing', (e) => { store.previewing = e.data; });
  const state = await api('Ready');
  store.apply(state);
  store.status = state.status;
  store.vanished = state.vanished;
  store.setRooms(state.rooms);
  setInterval(() => { if (!store.hidden) store.now = Date.now(); }, 30000);
}
