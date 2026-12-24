import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

export default {
  preprocess: vitePreprocess(),
  kit: {
    // SPA: semua rute dirender di klien, fallback ke index.html
    adapter: adapter({ fallback: 'index.html' }),
    alias: {
      $features: 'src/features'
    }
  }
};
