<script lang="ts">
  import '@fortawesome/fontawesome-free/css/all.min.css';
  import '../app.css';
  import type { Snippet } from 'svelte';

  let { children }: { children: Snippet } = $props();
</script>

{@render children()}
