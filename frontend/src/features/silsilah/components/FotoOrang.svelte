<script lang="ts">
  import { getFoto } from '$features/penduduk/api';

  let { id, ada, jk }: { id?: number; ada?: boolean; jk?: string } = $props();
  let src = $state('');

  // foto dilindungi autentikasi: ambil sebagai blob lalu tampilkan lewat object URL
  $effect(() => {
    if (!id || !ada) return;
    let url = '';
    let batal = false;
    getFoto(id)
      .then((u) => {
        url = u;
        if (batal) URL.revokeObjectURL(u);
        else src = u;
      })
      .catch(() => (src = ''));
    return () => {
      batal = true;
      src = '';
      if (url) URL.revokeObjectURL(url);
    };
  });
</script>

{#if src}
  <img {src} alt="" class="h-14 w-14 rounded-full border-2 border-white object-cover shadow" />
{:else}
  <div class="flex h-14 w-14 items-center justify-center rounded-full border-2 border-white text-2xl shadow {jk === 'P' ? 'bg-pink-200 text-pink-500' : jk === 'L' ? 'bg-blue-200 text-blue-500' : 'bg-gray-200 text-gray-400'}">
    <i class="fas fa-user"></i>
  </div>
{/if}
