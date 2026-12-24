<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchAll, getBukuKk, getBukuKtp, type KkPage, type KkRow, type KtpPage, type KtpRow } from '$features/laporan/bumindes';
  import Pagination from '$lib/components/Pagination.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';
  import { fmtTanggal } from '$lib/utils/date';
  import KopBuku from './KopBuku.svelte';
  import TandaTangan from './TandaTangan.svelte';

  const KTP_CODES = [0, 1, 2, 3, 4]; // 0 = belum diisi
  let sub = $state<'ktp' | 'kk'>('ktp');
  let status = $state(''); // kode ktp_el
  let cetak = $state(''); // sudah | belum
  let cari = $state('');
  let page = $state(1);
  let size = $state(50);
  let ktp = $state<KtpPage | null>(null);
  let kk = $state<KkPage | null>(null);
  let error = $state('');
  let busy = $state(false);

  const ktpLabel = (c: number) => (c === 0 ? tr('laporan.unset') : tr(`ref.ktp_el.${c}` as MessageKey));
  const lokasi = (r: { dusun: string; rw: string; rt: string }) => [r.dusun, r.rw, r.rt].filter(Boolean).join(', ');
  const total = $derived(sub === 'ktp' ? (ktp?.total ?? 0) : (kk?.total ?? 0));
  const ktpQuery = (p: number, s: number) => ({ status, cari: cari.trim(), page: p, size: s });
  const kkQuery = (p: number, s: number) => ({ cetak, cari: cari.trim(), page: p, size: s });
  const ktpHead = () => [tr('bumindes.no'), tr('penduduk.f.nama'), tr('penduduk.f.nik'), tr('sex.short'), tr('bumindes.col.no_kk'), tr('bumindes.ktp.head'),
    tr('bumindes.ktp.scan'), tr('bumindes.kk.printed'), tr('bumindes.col.alamat')];
  const kkHead = () => [tr('bumindes.no'), tr('bumindes.col.no_kk'), tr('bumindes.kk.head'), tr('penduduk.f.nik'), tr('bumindes.kk.members'), tr('bumindes.kk.printed'), tr('bumindes.col.alamat')];
  const ktpLine = (r: KtpRow, i: number) => [i + 1, r.nama, r.nik, r.jenis_kelamin, r.no_kk, ktpLabel(r.ktp_el), r.ada_scan ? tr('bumindes.yes') : '-', fmtTanggal(r.tgl_cetak_kk) || '-', lokasi(r)];
  const kkLine = (r: KkRow, i: number) => [i + 1, r.no_kk, r.kepala_keluarga, r.nik_kepala, r.anggota, fmtTanggal(r.tgl_cetak_kk) || '-', [r.alamat, lokasi(r)].filter(Boolean).join(', ')];

  async function muat(p = 1) {
    page = p;
    error = '';
    busy = true;
    try {
      if (sub === 'ktp') ktp = await getBukuKtp(ktpQuery(p, size));
      else kk = await getBukuKk(kkQuery(p, size));
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }
  onMount(() => muat());

  function pilih(s: 'ktp' | 'kk') {
    sub = s;
    cari = '';
    muat();
  }

  async function csv() {
    busy = true;
    try {
      if (sub === 'ktp') {
        const all = await fetchAll((p, s) => getBukuKtp(ktpQuery(p, s)));
        downloadCsv('buku-ktp', [ktpHead(), ...all.map(ktpLine)]);
      } else {
        const all = await fetchAll((p, s) => getBukuKk(kkQuery(p, s)));
        downloadCsv('buku-kk', [kkHead(), ...all.map(kkLine)]);
      }
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }
</script>

<div class="no-print mb-3 flex flex-wrap items-end gap-2">
  <div class="inline-flex overflow-hidden rounded border border-gray-300 text-sm">
    <button class="px-3 py-1.5 {sub === 'ktp' ? 'bg-primary text-white' : 'bg-white hover:bg-gray-100'}" onclick={() => pilih('ktp')}><i class="fas fa-id-badge"></i> {$t('bumindes.ktp.tab')}</button>
    <button class="px-3 py-1.5 {sub === 'kk' ? 'bg-primary text-white' : 'bg-white hover:bg-gray-100'}" onclick={() => pilih('kk')}><i class="fas fa-id-card"></i> {$t('bumindes.kk.tab')}</button>
  </div>
  {#if sub === 'ktp'}
    <label class="text-sm">{$t('bumindes.ktp.head')}
      <select class="input" bind:value={status} onchange={() => muat()}>
        <option value="">{$t('common.all')}</option>
        {#each KTP_CODES as c}<option value={c}>{ktpLabel(c)}</option>{/each}
      </select>
    </label>
  {:else}
    <label class="text-sm">{$t('bumindes.kk.printed')}
      <select class="input" bind:value={cetak} onchange={() => muat()}>
        <option value="">{$t('common.all')}</option>
        <option value="sudah">{$t('bumindes.kk.done')}</option>
        <option value="belum">{$t('bumindes.kk.not_yet')}</option>
      </select>
    </label>
  {/if}
  <form class="flex gap-2" onsubmit={(e) => { e.preventDefault(); muat(); }}>
    <input class="input !w-56" placeholder={$t('bumindes.search_ph')} bind:value={cari} />
    <button class="btn-default" type="submit"><i class="fas fa-search"></i> {$t('common.search')}</button>
  </form>
  <label class="text-sm">{$t('bumindes.per_page')}
    <select class="input !w-24" bind:value={size} onchange={() => muat()}>{#each [50, 100, 250, 500] as n}<option value={n}>{n}</option>{/each}</select>
  </label>
  <button class="btn-default ml-auto" onclick={() => window.print()}><i class="fas fa-print"></i> {$t('bumindes.print')}</button>
  <button class="btn-default" onclick={csv} disabled={busy || !total}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
</div>
{#if error}<div class="alert-danger no-print">{error}</div>{/if}

<div class="card">
  <div class="card-body overflow-x-auto">
    {#if sub === 'ktp'}
      <KopBuku judul={$t('bumindes.ktp.title')} sub={$t('bumindes.ktp.rule')} />
      {#if ktp}
        <div class="mb-3 flex flex-wrap justify-center gap-x-5 gap-y-1 text-xs text-gray-700">
          {#each KTP_CODES as c}<span>{ktpLabel(c)}: <b class="tabular-nums">{ktp.rekap[String(c)] ?? 0}</b></span>{/each}
        </div>
        <table class="bumindes w-full border border-gray-300 text-xs">
          <thead class="bg-gray-50"><tr>{#each ktpHead() as h}<th class="border p-1.5 text-left">{h}</th>{/each}</tr></thead>
          <tbody>
            {#each ktp.data as r, i (r.id)}
              <tr>{#each ktpLine(r, (page - 1) * size + i) as v, j}<td class="border p-1.5 {j === 0 ? 'text-right' : ''} {j === 2 || j === 4 ? 'tabular-nums' : ''}">{v}</td>{/each}</tr>
            {:else}
              <tr><td colspan="9" class="border p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
            {/each}
          </tbody>
        </table>
      {/if}
    {:else}
      <KopBuku judul={$t('bumindes.kk.title')} />
      {#if kk}
        <div class="mb-3 flex flex-wrap justify-center gap-x-5 gap-y-1 text-xs text-gray-700">
          <span>{$t('bumindes.kk.done')}: <b class="tabular-nums">{kk.rekap.sudah}</b></span>
          <span>{$t('bumindes.kk.not_yet')}: <b class="tabular-nums">{kk.rekap.belum}</b></span>
        </div>
        <table class="bumindes w-full border border-gray-300 text-xs">
          <thead class="bg-gray-50"><tr>{#each kkHead() as h}<th class="border p-1.5 text-left">{h}</th>{/each}</tr></thead>
          <tbody>
            {#each kk.data as r, i (r.id)}
              <tr>{#each kkLine(r, (page - 1) * size + i) as v, j}<td class="border p-1.5 {j === 0 || j === 4 ? 'text-right' : ''} {j === 1 || j === 3 ? 'tabular-nums' : ''}">{v}</td>{/each}</tr>
            {:else}
              <tr><td colspan="7" class="border p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
            {/each}
          </tbody>
        </table>
      {/if}
    {/if}
    <TandaTangan />
  </div>
  <div class="no-print"><Pagination {page} {total} {size} onchange={muat} /></div>
</div>
