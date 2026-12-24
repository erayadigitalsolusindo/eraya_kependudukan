<script lang="ts">
  import { onDestroy } from 'svelte';
  import Lightbox from '$lib/components/Lightbox.svelte';
  import { t } from '$lib/i18n';

  // Pas foto 3x4: dipotong tengah & dikecilkan di browser (JPEG) sebelum diunggah.
  let {
    file = $bindable<Blob | null>(null),
    removed = $bindable(false),
    src = ''
  }: { file?: Blob | null; removed?: boolean; src?: string } = $props();

  const W = 450;
  const H = 600;
  let preview = $state('');
  let err = $state('');
  let zoom = $state<number | null>(null);

  const url = $derived(preview || (removed ? '' : src));

  function crop(img: HTMLImageElement): Promise<Blob> {
    const c = document.createElement('canvas');
    c.width = W;
    c.height = H;
    const ctx = c.getContext('2d')!;
    const scale = Math.max(W / img.width, H / img.height);
    const sw = W / scale;
    const sh = H / scale;
    ctx.drawImage(img, (img.width - sw) / 2, (img.height - sh) / 2, sw, sh, 0, 0, W, H);
    return new Promise((res, rej) => c.toBlob((b) => (b ? res(b) : rej(new Error('encode'))), 'image/jpeg', 0.85));
  }

  async function pilih(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const f = input.files?.[0];
    input.value = '';
    if (!f) return;
    err = '';
    const obj = URL.createObjectURL(f);
    try {
      const img = new Image();
      await new Promise<void>((ok, bad) => {
        img.onload = () => ok();
        img.onerror = () => bad(new Error('decode'));
        img.src = obj;
      });
      file = await crop(img);
      if (preview) URL.revokeObjectURL(preview);
      preview = URL.createObjectURL(file);
      removed = false;
    } catch {
      err = $t('penduduk.photo_fail');
    } finally {
      URL.revokeObjectURL(obj);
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

<div class="flex items-start gap-4">
  <div class="flex h-40 w-[7.5rem] shrink-0 items-center justify-center overflow-hidden rounded border border-dashed border-gray-300 bg-gray-50 text-center text-xs text-gray-400">
    {#if url}<button type="button" class="h-full w-full cursor-zoom-in" onclick={() => (zoom = 0)}><img src={url} alt={$t('penduduk.photo')} class="h-full w-full object-cover" /></button>{:else}<span class="px-2"><i class="fas fa-user mb-1 block text-2xl"></i>{$t('penduduk.photo_none')}</span>{/if}
  </div>
  <div class="space-y-2 text-sm">
    <label class="btn-default cursor-pointer">
      <i class="fas fa-camera"></i> {$t('penduduk.photo_pick')}
      <input type="file" accept="image/jpeg,image/png,image/webp" class="sr-only" onchange={pilih} />
    </label>
    {#if url}<button type="button" class="btn-default text-red-600" onclick={hapus}><i class="fas fa-trash"></i> {$t('penduduk.photo_remove')}</button>{/if}
    <p class="text-xs text-gray-500">{$t('penduduk.photo_hint')}</p>
    {#if err}<p class="text-xs text-red-600">{err}</p>{/if}
  </div>
</div>
<Lightbox images={url ? [{ src: url, alt: $t('penduduk.photo') }] : []} bind:index={zoom} />
