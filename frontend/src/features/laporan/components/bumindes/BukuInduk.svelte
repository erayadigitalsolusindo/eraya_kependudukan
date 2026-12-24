<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchAll, getBukuInduk, type IndukRow } from '$features/laporan/bumindes';
  import { listWilayah } from '$features/wilayah/api';
  import type { Wilayah } from '$features/wilayah/types';
  import Pagination from '$lib/components/Pagination.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { muatRef, refText } from '$lib/pekerjaan';
  import { downloadCsv } from '$lib/utils/csv';
  import { fmtTanggal } from '$lib/utils/date';
  import KopBuku from './KopBuku.svelte';
  import TandaTangan from './TandaTangan.svelte';

  const STATUS = ['hidup', 'mati', 'pindah', 'hilang', 'pergi', 'semua'];
  let status = $state('hidup');
  let wilayahId = $state('');
  let cari = $state('');
  let page = $state(1);
  let size = $state(50);
  let wilayah = $state<Wilayah[]>([]);
  let rows = $state<IndukRow[]>([]);
  let total = $state(0);
  let error = $state('');
  let busy = $state(false);

  const ref = (g: string, c: number | null) => $refText(g, c);
  const shdk = (c: number | null) => (c ? tr(`shdk.${c}` as MessageKey) : '');
  const alamat = (r: IndukRow) => [r.alamat, r.dusun, r.rw, r.rt].filter(Boolean).join(', ');
  const ttl = (r: IndukRow) => [r.tempat_lahir, fmtTanggal(r.tanggal_lahir)].filter(Boolean).join(', ');
  const statusLabel = (r: IndukRow) => tr(`status.${r.status_dasar}` as MessageKey) + (r.tgl_status ? ` (${fmtTanggal(r.tgl_status)})` : '');
  const query = (p: number, s: number) => ({ status, wilayah_id: wilayahId, cari: cari.trim(), page: p, size: s });
  const head = () => [
    tr('bumindes.no'), tr('penduduk.f.nama'), tr('penduduk.f.nik'), tr('sex.short'), tr('bumindes.ttl'), tr('bumindes.col.agama'), tr('bumindes.col.pendidikan'),
    tr('bumindes.col.pekerjaan'), tr('bumindes.col.kawin'), tr('bumindes.col.wn'), tr('bumindes.col.no_kk'), tr('bumindes.col.shdk'), tr('bumindes.col.alamat'),
    tr('penduduk.status_dasar'), tr('bumindes.col.ket')
  ];

  async function muat(p = 1) {
    page = p;
    error = '';
    busy = true;
    try {
      const r = await getBukuInduk(query(p, size));
      rows = r.data;
      total = r.total;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }
  onMount(async () => {
    muatRef();
    muat();
    try {
      wilayah = await listWilayah();
    } catch {
      /* filter wilayah opsional */
    }
  });

  const wilayahOptions = $derived.by(() => {
    const kids = new Map<number, Wilayah[]>();
    for (const w of wilayah) kids.set(w.parent_id ?? 0, [...(kids.get(w.parent_id ?? 0) ?? []), w]);
    const out: { id: number; label: string }[] = [];
    const walk = (pid: number, depth: number) =>
      (kids.get(pid) ?? []).forEach((w) => {
        out.push({ id: w.id, label: `${'— '.repeat(depth)}${tr(`wilayah.level.${w.level}` as MessageKey)} ${w.nama}` });
        walk(w.id, depth + 1);
      });
    walk(0, 0);
    return out;
  });

  async function csv() {
    busy = true;
    try {
      const all = await fetchAll((p, s) => getBukuInduk(query(p, s)));
      downloadCsv('buku-induk-penduduk', [
        head(),
        ...all.map((r, i) => [i + 1, r.nama, r.nik, r.jenis_kelamin, ttl(r), ref('agama', r.agama), ref('pendidikan', r.pendidikan), ref('pekerjaan', r.pekerjaan),
          ref('status_kawin', r.status_kawin), ref('warga_negara', r.warga_negara), r.no_kk, shdk(r.hubungan_keluarga), alamat(r), statusLabel(r), r.keterangan])
      ]);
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
      {#each STATUS as s}<option value={s}>{s === 'semua' ? $t('penduduk.status_all') : $t(`status.${s}` as MessageKey)}</option>{/each}
    </select>
  </label>
  <label class="text-sm">{$t('laporan.area_filter')}
    <select class="input" bind:value={wilayahId} onchange={() => muat()}>
      <option value="">{$t('laporan.all_area')}</option>
      {#each wilayahOptions as w (w.id)}<option value={w.id}>{w.label}</option>{/each}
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
    <KopBuku judul={$t('bumindes.induk.title')} sub={status === 'semua' ? $t('penduduk.status_all') : $t(`status.${status}` as MessageKey)} />
    <table class="bumindes w-full border border-gray-300 text-xs">
      <thead class="bg-gray-50"><tr>{#each head() as h}<th class="border p-1.5 text-left">{h}</th>{/each}</tr></thead>
      <tbody>
        {#each rows as r, i (r.no)}
          <tr>
            <td class="border p-1.5 text-right tabular-nums">{(page - 1) * size + i + 1}</td>
            <td class="border p-1.5">{r.nama}</td>
            <td class="border p-1.5 tabular-nums">{r.nik}</td>
            <td class="border p-1.5">{r.jenis_kelamin}</td>
            <td class="border p-1.5">{ttl(r)}</td>
            <td class="border p-1.5">{ref('agama', r.agama)}</td>
            <td class="border p-1.5">{ref('pendidikan', r.pendidikan)}</td>
            <td class="border p-1.5">{ref('pekerjaan', r.pekerjaan)}</td>
            <td class="border p-1.5">{ref('status_kawin', r.status_kawin)}</td>
            <td class="border p-1.5">{ref('warga_negara', r.warga_negara)}</td>
            <td class="border p-1.5 tabular-nums">{r.no_kk}</td>
            <td class="border p-1.5">{shdk(r.hubungan_keluarga)}</td>
            <td class="border p-1.5">{alamat(r)}</td>
            <td class="border p-1.5">{statusLabel(r)}</td>
            <td class="border p-1.5">{r.keterangan}</td>
          </tr>
        {:else}
          <tr><td colspan="15" class="border p-4 text-center text-gray-500">{busy ? '…' : $t('common.no_data')}</td></tr>
        {/each}
      </tbody>
    </table>
    <TandaTangan />
  </div>
  <div class="no-print"><Pagination {page} {total} {size} onchange={muat} /></div>
</div>
