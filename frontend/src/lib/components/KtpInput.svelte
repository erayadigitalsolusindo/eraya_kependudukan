<script lang="ts">
  import { onDestroy } from 'svelte';
  import Lightbox from '$lib/components/Lightbox.svelte';
  import { t } from '$lib/i18n';
  import { watermark } from '$features/penduduk/ktp';

  // Satu sisi KTP: dikecilkan di browser (sisi terpanjang 1600 px, JPEG) sebelum diunggah; disimpan terenkripsi di server.
  let {
    label,
    file = $bindable<Blob | null>(null),
    removed = $bindable(false),
    src = ''
  }: { label: string; file?: Blob | null; removed?: boolean; src?: string } = $props();

  const SISI = 1600;
  let preview = $state('');
  let err = $state('');
  let zoom = $state<number | null>(null);

  const url = $derived(preview || (removed ? '' : src));

  function kecilkan(f: File): Promise<Blob> {
    return new Promise((ok, bad) => {
      const obj = URL.createObjectURL(f);
      const img = new Image();
      img.onload = () => {
        const k = Math.min(1, SISI / Math.max(img.width, img.height));
        const c = document.createElement('canvas');
        c.width = Math.round(img.width * k);
        c.height = Math.round(img.height * k);
        c.getContext('2d')!.drawImage(img, 0, 0, c.width, c.height);
        URL.revokeObjectURL(obj);
        c.toBlob((b) => (b ? ok(b) : bad(new Error('encode'))), 'image/jpeg', 0.88);
      };
      img.onerror = () => {
        URL.revokeObjectURL(obj);
        bad(new Error('decode'));
      };
      img.src = obj;
    });
  }

  async function pilih(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const f = input.files?.[0];
    input.value = '';
    if (!f) return;
    err = '';
    try {
      file = await kecilkan(f);
      if (preview) URL.revokeObjectURL(preview);
      preview = URL.createObjectURL(await watermark(file));
      removed = false;
    } catch {
      err = $t('ktp.fail');
    }
  }

  function hapus() {
    if (preview) URL.revokeObjectURL(preview);
    preview = '';
    file = null;
    removed = !!src;
  }
  onDestroy(() => preview && URL.revokeObjectURL(preview));
</script>

<div>
  <span class="label">{label}</span>
  <div class="flex items-start gap-3">
    <div class="flex h-28 w-44 shrink-0 items-center justify-center overflow-hidden rounded border border-dashed border-gray-300 bg-gray-50 text-center text-xs text-gray-400">
      {#if url}
        <button type="button" class="h-full w-full cursor-zoom-in" onclick={() => (zoom = 0)} aria-label={label}><img src={url} alt={label} class="h-full w-full object-cover" /></button>
      {:else}
        <span class="px-2"><i class="fas fa-id-card mb-1 block text-2xl"></i>{$t('ktp.none')}</span>
      {/if}
    </div>
    <div class="space-y-2 text-sm">
      <label class="btn-default cursor-pointer">
        <i class="fas fa-upload"></i> {$t('ktp.pick')}
        <input type="file" accept="image/jpeg,image/png,image/webp" class="sr-only" onchange={pilih} />
      </label>
      {#if url}<button type="button" class="btn-default text-red-600" onclick={hapus}><i class="fas fa-trash"></i> {$t('common.delete')}</button>{/if}
      {#if err}<p class="text-xs text-red-600">{err}</p>{/if}
    </div>
  </div>
</div>
<Lightbox images={url ? [{ src: url, alt: label }] : []} bind:index={zoom} />
