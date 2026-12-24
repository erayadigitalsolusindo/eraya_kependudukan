<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { page } from '$app/state';
  import { addAduanFoto, deleteAduanFoto, getAduan, getAduanFoto, ubahStatus } from '$features/aduan/api';
  import { statusWarna } from '$features/aduan/status';
  import { ADUAN_STATUS, type AduanDetail, type AduanStatus } from '$features/aduan/types';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import Lightbox from '$lib/components/Lightbox.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { fmtTanggal } from '$lib/utils/date';
  import { shrinkImage } from '$lib/utils/image';

  const id = page.params.id as string;
  const key = (p: string, v: string) => `${p}.${v}` as MessageKey;

  let a = $state<AduanDetail | null>(null);
  let error = $state('');
  let busy = $state(false);
  let fotos = $state<{ id: number; tahap: string; url: string }[]>([]);
  let zoom = $state<number | null>(null);
  let f = $state({ status: 'diproses' as AduanStatus, catatan: '', jadwal: '', petugas: '' });

  async function muat() {
    try {
      a = await getAduan(id);
      f.petugas = a.petugas;
      if (a.status === 'baru') f.status = 'diverifikasi';
      else if (a.status !== 'selesai' && a.status !== 'ditolak') f.status = a.status;
      const keep = new Set(a.foto.map((x) => x.id));
      for (const x of fotos) if (!keep.has(x.id)) URL.revokeObjectURL(x.url);
      const have = new Map(fotos.filter((x) => keep.has(x.id)).map((x) => [x.id, x]));
      const next: typeof fotos = [];
      for (const x of a.foto) {
        next.push(have.get(x.id) ?? { id: x.id, tahap: x.tahap, url: await getAduanFoto(id, x.id).catch(() => '') });
      }
      fotos = next;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(muat);
  onDestroy(() => fotos.forEach((x) => URL.revokeObjectURL(x.url)));

  async function simpanStatus(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    busy = true;
    try {
      await ubahStatus(id, f);
      f.catatan = '';
      await muat();
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }

  async function pilihFoto(e: Event, tahap: 'laporan' | 'bukti') {
    const input = e.currentTarget as HTMLInputElement;
    const files = [...(input.files ?? [])];
    input.value = '';
    error = '';
    busy = true;
    try {
      for (const file of files) await addAduanFoto(id, await shrinkImage(file), tahap);
      await muat();
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }

  async function hapusFoto(fid: number) {
    if (!confirm(tr('aduan.photo_delete'))) return;
    try {
      await deleteAduanFoto(id, fid);
      await muat();
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }

  const fotoLaporan = $derived(fotos.filter((x) => x.tahap === 'laporan'));
  const fotoBukti = $derived(fotos.filter((x) => x.tahap === 'bukti'));
</script>

<div class="mb-3"><a class="btn-default" href="/aduan"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a></div>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if a}
  <div class="grid gap-4 lg:grid-cols-3">
    <div class="space-y-4 lg:col-span-2">
      <div class="card">
        <div class="card-header">
          <h3 class="text-lg font-medium">{a.nomor}</h3>
          <span class="ml-3 rounded px-2 py-0.5 text-xs {statusWarna[a.status]}">{$t(key('aduan.status', a.status))}</span>
          {#if a.prioritas === 'mendesak'}<span class="ml-2 rounded bg-red-100 px-2 py-0.5 text-xs text-red-700">{$t('aduan.priority.mendesak')}</span>{/if}
        </div>
        <div class="card-body space-y-3 text-sm">
          <div class="text-base font-medium">{a.judul}</div>
          <p class="whitespace-pre-wrap">{a.deskripsi}</p>
          <dl class="grid grid-cols-[10rem_1fr] gap-y-1 text-gray-700">
            <dt class="text-gray-500">{$t('aduan.kind')}</dt><dd>{$t(key('aduan.kind', a.jenis))} · {$t(key('aduan.cat', a.kategori))}</dd>
            <dt class="text-gray-500">{$t('aduan.location')}</dt><dd>{a.lokasi || '-'}{a.wilayah ? ` (${a.wilayah})` : ''}</dd>
            <dt class="text-gray-500">{$t('aduan.reporter')}</dt>
            <dd>{a.anonim ? $t('aduan.anon_label') : a.pelapor_nama || '-'}{a.kontak ? ` · ${a.kontak}` : ''}{a.anonim && a.pelapor_nama ? ` (${a.pelapor_nama})` : ''}</dd>
            <dt class="text-gray-500">{$t('aduan.sent_at')}</dt><dd>{fmtTanggal(a.dibuat.slice(0, 10), a.dibuat.slice(11, 16))}</dd>
            {#if a.petugas}<dt class="text-gray-500">{$t('aduan.officer')}</dt><dd>{a.petugas}</dd>{/if}
            {#if a.jadwal}<dt class="text-gray-500">{$t('aduan.schedule')}</dt><dd>{fmtTanggal(a.jadwal)}</dd>{/if}
          </dl>
        </div>
      </div>

      {#each [{ tahap: 'laporan', list: fotoLaporan, title: 'aduan.photos' }, { tahap: 'bukti', list: fotoBukti, title: 'aduan.proof' }] as g (g.tahap)}
        <div class="card">
          <div class="card-header">
            <h3 class="font-medium">{$t(g.title as MessageKey)}</h3>
            <label class="btn-default ml-auto cursor-pointer {busy ? 'pointer-events-none opacity-50' : ''}">
              <i class="fas fa-camera"></i> {$t('aduan.photo_add')}
              <input type="file" accept="image/jpeg,image/png,image/webp" multiple class="sr-only" onchange={(e) => pilihFoto(e, g.tahap as 'laporan' | 'bukti')} />
            </label>
          </div>
          <div class="card-body">
            {#if g.list.length}
              <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
                {#each g.list as x (x.id)}
                  <div class="relative">
                    <button type="button" class="block w-full cursor-zoom-in" onclick={() => (zoom = fotos.findIndex((z) => z.id === x.id))}>
                      <img src={x.url} alt={$t('aduan.photos')} class="h-28 w-full rounded border object-cover" />
                    </button>
                    <button type="button" class="absolute right-1 top-1 rounded bg-white/90 px-2 py-1 text-xs text-red-600 shadow hover:bg-white" onclick={() => hapusFoto(x.id)} aria-label={$t('common.delete')}><i class="fas fa-trash"></i></button>
                  </div>
                {/each}
              </div>
            {:else}
              <p class="text-sm text-gray-500">{$t('common.no_data')}</p>
            {/if}
          </div>
        </div>
      {/each}
    </div>

    <div class="space-y-4">
      <div class="card">
        <div class="card-header"><h3 class="font-medium">{$t('aduan.update')}</h3></div>
        <form class="card-body space-y-3" onsubmit={simpanStatus}>
          <div>
            <label class="label" for="s-st">{$t('aduan.new_status')}</label>
            <select id="s-st" class="input" bind:value={f.status}>
              {#each ADUAN_STATUS as s (s)}<option value={s}>{$t(key('aduan.status', s))}</option>{/each}
            </select>
          </div>
          {#if f.status === 'dijadwalkan'}
            <div><label class="label" for="s-jd">{$t('aduan.schedule')}</label><DatePicker id="s-jd" required bind:value={f.jadwal} /></div>
          {/if}
          <div><label class="label" for="s-pt">{$t('aduan.officer')}</label><input id="s-pt" class="input" maxlength="120" bind:value={f.petugas} /></div>
          <div><label class="label" for="s-ct">{$t('aduan.response')}</label><textarea id="s-ct" class="input" rows="3" maxlength="1000" required={f.status === 'ditolak'} bind:value={f.catatan}></textarea></div>
          <button class="btn-primary" disabled={busy}>{$t('common.save')}</button>
        </form>
      </div>

      <div class="card">
        <div class="card-header"><h3 class="font-medium">{$t('aduan.timeline')}</h3></div>
        <ol class="card-body space-y-4 border-l-2 border-gray-200 pl-4 ml-4 text-sm">
          {#each [...a.riwayat].reverse() as r, i (i)}
            <li class="relative">
              <span class="absolute -left-[1.45rem] top-1 h-2.5 w-2.5 rounded-full bg-primary"></span>
              <span class="rounded px-2 py-0.5 text-xs {statusWarna[r.status]}">{$t(key('aduan.status', r.status))}</span>
              <span class="ml-1 text-xs text-gray-500">{fmtTanggal(r.waktu.slice(0, 10), r.waktu.slice(11, 16))}{r.oleh ? ` · ${r.oleh}` : ''}</span>
              {#if r.catatan}<p class="mt-1 whitespace-pre-wrap text-gray-700">{r.catatan}</p>{/if}
            </li>
          {/each}
        </ol>
      </div>
    </div>
  </div>
  <Lightbox images={fotos.map((x) => ({ src: x.url, alt: $t('aduan.photos') }))} bind:index={zoom} />
{/if}
