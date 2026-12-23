import { mount } from 'svelte';
import App from './App.svelte';
import './app.css';
import { start } from './lib/store.svelte.js';

await start();
mount(App, { target: document.body });
