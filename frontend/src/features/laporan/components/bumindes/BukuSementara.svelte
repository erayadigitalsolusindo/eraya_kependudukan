<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchAll, getBukuSementara, type SementaraRow } from '$features/laporan/bumindes';
  import Pagination from '$lib/components/Pagination.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { muatRef, refText } from '$lib/pekerjaan';
  import { downloadCsv } from '$lib/utils/csv';
  import { fmtTanggal } from '$lib/utils/date';
  import KopBuku from './KopBuku.svelte';
  import TandaTangan from './TandaTangan.svelte';

  const STATUS = ['hidup', 'mati', 'pindah', 'hilang', 'pergi', 'semua'];
  let status = $state('hidup');
  let cari = $state('');
  let page = $state(1);
  let size = $state(50);
  let rows = $state<SementaraRow[]>([]);
  let total = $state(0);
  let error = $state('');
  let busy = $state(false);

  const ref = (g: string, c: number | null) => $refText(g, c);
  const query = (p: number, s: number) => ({ status, cari: cari.trim(), page: p, size: s });
  const ttl = (r: SementaraRow) => [r.tempat_lahir, fmtTanggal(r.tanggal_lahir)].filter(Boolean).join(', ');
  const wn = (c: number | null) => (c === 2 ? 'WNA' : 'WNI');
  const visited = (r: SementaraRow) => [r.alamat, r.dusun, r.rw, r.rt].filter(Boolean).join(', ');
  const left = (r: SementaraRow) => (r.tgl_pergi ? fmtTanggal(r.tgl_pergi) : r.status_dasar === 'hidup' ? tr('bumindes.sementara.staying') : tr(`status.${r.status_dasar}` as MessageKey));
  const head = () => [tr('bumindes.no'), tr('penduduk.f.nama'), tr('penduduk.f.nik'), tr('sex.short'), tr('bumindes.ttl'), tr('bumindes.col.pekerjaan'), tr('bumindes.col.wn'),
    tr('bumindes.sementara.from'), tr('bumindes.sementara.purpose'), tr('bumindes.sementara.visited'), tr('bumindes.sementara.arrived'), tr('bumindes.sementara.left'), tr('bumindes.col.ket')];
  const line = (r: SementaraRow, i: number) => [i + 1, r.nama, r.nik, r.jenis_kelamin, ttl(r), ref('pekerjaan', r.pekerjaan), wn(r.warga_negara), r.datang_dari, r.maksud,
    visited(r), fmtTanggal(r.tgl_datang) || '-', left(r), r.keterangan];

  async function muat(p = 1) {
    page = p;
    error = '';
    busy = true;
    try {
      const r = await getBukuSementara(query(p, size));
      rows = r.data;
      total = r.total;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }
  onMount(() => {
    muatRef();
    muat();
  });

  async function csv() {
    busy = true;
    try {
      const all = await fetchAll((p, s) => getBukuSementara(query(p, s)));
      downloadCsv('buku-penduduk-sementara', [head(), ...all.map(line)]);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }
</script>

<div class="no-print mb-3 flex flex-wrap items-end gap-2">
  <label class="text-sm">{$t('penduduk.status_dasar')}
    <select class="input" bind:value={status} onchange={() => muat()}>
      {#each STATUS as s}<option value={s}>{s === 'semua' ? $t('penduduk.status_all') : s === 'hidup' ? $t('bumindes.sementara.staying') : $t(`status.${s}` as MessageKey)}</option>{/each}
    </select>
  </label>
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
    <KopBuku judul={$t('bumindes.sementara.title')} sub={$t('bumindes.sementara.rule')} />
    <table class="bumindes w-full border border-gray-300 text-xs">
      <thead class="bg-gray-50"><tr>{#each head() as h}<th class="border p-1.5 text-left">{h}</th>{/each}</tr></thead>
      <tbody>
        {#each rows as r, i (r.id)}
          <tr>{#each line(r, (page - 1) * size + i) as v, j}<td class="border p-1.5 {j === 0 ? 'text-right' : ''} {j === 2 ? 'tabular-nums' : ''}">{v}</td>{/each}</tr>
        {:else}
          <tr><td colspan="13" class="border p-4 text-center text-gray-500">{busy ? '…' : $t('common.no_data')}</td></tr>
        {/each}
      </tbody>
    </table>
    <TandaTangan />
  </div>
  <div class="no-print"><Pagination {page} {total} {size} onchange={muat} /></div>
</div>
