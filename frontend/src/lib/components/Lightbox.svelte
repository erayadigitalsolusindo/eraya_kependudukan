<script lang="ts">
  import { t } from '$lib/i18n';

  /** Penampil gambar layar penuh. `index` null = tertutup; panah kiri/kanan & Esc didukung. */
  let { images, index = $bindable<number | null>(null) }: { images: { src: string; alt?: string }[]; index?: number | null } = $props();

  const open = $derived(index !== null && images[index] !== undefined);
  const cur = $derived(open ? images[index as number] : null);
  const tutup = () => (index = null);
  const geser = (d: number) => {
    if (index === null || images.length < 2) return;
    index = (index + d + images.length) % images.length;
  };

  function key(e: KeyboardEvent) {
    if (!open) return;
    if (e.key === 'Escape') tutup();
    else if (e.key === 'ArrowLeft') geser(-1);
    else if (e.key === 'ArrowRight') geser(1);
  }

  // Kunci scroll halaman selama terbuka.
  $effect(() => {
    if (!open) return;
    const prev = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => (document.body.style.overflow = prev);
  });
</script>

<svelte:window onkeydown={key} />

{#if cur}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/85 p-4" role="dialog" aria-modal="true" tabindex="-1" aria-label={cur.alt ?? ''} onclick={(e) => e.target === e.currentTarget && tutup()}>
    <img src={cur.src} alt={cur.alt ?? ''} class="max-h-full max-w-full rounded object-contain shadow-2xl" />
    <button type="button" class="absolute right-4 top-4 rounded bg-white/15 px-3 py-2 text-white hover:bg-white/30" onclick={tutup} aria-label={$t('lightbox.close')}>
      <i class="fas fa-xmark"></i>
    </button>
    {#if images.length > 1}
      <button type="button" class="absolute left-4 top-1/2 -translate-y-1/2 rounded bg-white/15 px-3 py-3 text-white hover:bg-white/30" onclick={(e) => { e.stopPropagation(); geser(-1); }} aria-label={$t('lightbox.prev')}>
        <i class="fas fa-chevron-left"></i>
      </button>
      <button type="button" class="absolute right-4 top-1/2 -translate-y-1/2 rounded bg-white/15 px-3 py-3 text-white hover:bg-white/30" onclick={(e) => { e.stopPropagation(); geser(1); }} aria-label={$t('lightbox.next')}>
        <i class="fas fa-chevron-right"></i>
      </button>
      <div class="absolute bottom-4 left-1/2 -translate-x-1/2 rounded bg-black/50 px-3 py-1 text-sm text-white">{(index as number) + 1} / {images.length}</div>
    {/if}
  </div>
{/if}
