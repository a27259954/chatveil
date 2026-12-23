import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [svelte()],
  build: {
    target: 'esnext',
    // Served by Wails inside the exe, so it always matches the backend.
    rollupOptions: { external: ['/wails/runtime.js'] },
  },
});
