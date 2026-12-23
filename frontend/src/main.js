import { mount } from 'svelte';
import App from './App.svelte';
import './app.css';
import Settings from './lib/settings/Settings.svelte';
import { start } from './lib/store.svelte.js';

// Both windows load this page; the settings window at #settings/<page>.
const settings = location.hash.startsWith('#settings');
await start(settings);
mount(settings ? Settings : App, { target: document.body });
