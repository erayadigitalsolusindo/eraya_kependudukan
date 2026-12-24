<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { addFoto, deleteFoto, getFotoUrl, listFoto } from '../api';
  import Lightbox from '$lib/components/Lightbox.svelte';
  import { t, tr } from '$lib/i18n';
  import { shrinkImage } from '$lib/utils/image';

  // Foto bukti penerimaan (boleh lebih dari satu). `bisaUbah` = boleh unggah/hapus; `onchange` memberi tahu jumlah foto terbaru.
  let { pid, bisaUbah, terkunci = false, onchange }: { pid: number; bisaUbah: boolean; terkunci?: boolean; onchange?: (n: number) => void } = $props();

  let fotos = $state<{ id: number; oleh: string; url: string }[]>([]);
  let error = $state('');
  let busy = $state(false);
  let zoom = $state<number | null>(null);

  async function muat() {
    try {
      const list = (await listFoto(pid)).data;
      const keep = new Set(list.map((x) => x.id));
      for (const x of fotos) if (!keep.has(x.id)) URL.revokeObjectURL(x.url);
      const have = new Map(fotos.map((x) => [x.id, x]));
      const next: typeof fotos = [];
      for (const x of list) next.push(have.get(x.id) ?? { id: x.id, oleh: x.oleh, url: await getFotoUrl(pid, x.id).catch(() => '') });
      fotos = next;
      onchange?.(fotos.length);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(muat);
  onDestroy(() => fotos.forEach((x) => URL.revokeObjectURL(x.url)));

  async function pilih(e: Event) {
    const el = e.currentTarget as HTMLInputElement;
    const files = [...(el.files ?? [])];
    el.value = '';
    if (!files.length) return;
    busy = true;
    error = '';
    try {
      for (const f of files) await addFoto(pid, await shrinkImage(f));
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
    busy = false;
    await muat();
  }

  async function hapus(fid: number) {
    if (!confirm(tr('bantuan.photo_delete_confirm'))) return;
    error = '';
    try {
      await deleteFoto(pid, fid);
      await muat();
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }
</script>

<div>
  <div class="mb-2 flex items-center gap-3">
    <h4 class="text-sm font-medium">{$t('bantuan.proof')}</h4>
    {#if bisaUbah && !terkunci}
      <label class="btn-default cursor-pointer !py-0.5 text-xs">
        <i class="fas fa-camera"></i> {busy ? $t('bantuan.photo_uploading') : $t('bantuan.photo_add')}
        <input type="file" accept="image/jpeg,image/png,image/webp" multiple class="sr-only" disabled={busy} onchange={pilih} />
      </label>
    {/if}
  </div>
  {#if error}<div class="alert-danger">{error}</div>{/if}
  {#if !fotos.length}<p class="text-xs text-gray-500">{$t('bantuan.photo_none')}</p>{/if}
  <div class="grid grid-cols-3 gap-2 md:grid-cols-6">
    {#each fotos as x, i (x.id)}
      <div class="relative overflow-hidden rounded border border-gray-200">
        <button type="button" class="block w-full cursor-zoom-in" onclick={() => (zoom = i)}>
          <img src={x.url} alt={$t('bantuan.proof')} class="aspect-square w-full object-cover" />
        </button>
        {#if bisaUbah}
          <button type="button" class="absolute right-1 top-1 rounded bg-white/90 px-2 py-1 text-xs text-red-600 shadow hover:bg-white" onclick={() => hapus(x.id)} aria-label={$t('common.delete')}><i class="fas fa-trash"></i></button>
        {/if}
      </div>
    {/each}
  </div>
</div>
<Lightbox images={fotos.map((x) => ({ src: x.url, alt: $t('bantuan.proof') }))} bind:index={zoom} />
