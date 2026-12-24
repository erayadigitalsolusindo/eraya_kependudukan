<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchAll, getBukuMutasi, wargaTotal, type MutasiPage, type MutasiRow } from '$features/laporan/bumindes';
  import Pagination from '$lib/components/Pagination.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';
  import { fmtTanggal, today } from '$lib/utils/date';
  import KopBuku from './KopBuku.svelte';
  import TandaTangan from './TandaTangan.svelte';

  const EV = [1, 5, 2, 3, 4, 6]; // penambahan: lahir, datang; pengurangan: mati, pindah, hilang, pergi
  const first = today().slice(0, 8) + '01';
  let dari = $state(first);
  let sampai = $state(today());
  let kode = $state('');
  let page = $state(1);
  let size = $state(50);
  let data = $state<MutasiPage | null>(null);
  let error = $state('');
  let busy = $state(false);

  const query = (p: number, s: number) => ({ dari, sampai, kode, page: p, size: s });
  const wn = (c: number | null) => (c === 2 ? 'WNA' : 'WNI');
  const ttl = (r: MutasiRow) => [r.tempat_lahir, fmtTanggal(r.tanggal_lahir)].filter(Boolean).join(', ');
  /** keterangan buku: alamat asal/tujuan atau sebab kematian, lalu catatan petugas */
  function ket(r: MutasiRow): string {
    const d = r.detail ?? {};
    return [d.alamat_asal, d.alamat_tujuan, d.sebab, d.meninggal_di, r.catatan].filter(Boolean).join(' · ');
  }
  const head = () => [
    tr('bumindes.no'), tr('mutasi.col_event_date'), tr('penduduk.f.nama'), tr('penduduk.f.nik'), tr('sex.short'), tr('bumindes.ttl'), tr('bumindes.col.wn'),
    tr('mutasi.event'), tr('bumindes.col.no_kk'), tr('bumindes.col.ket')
  ];
  const line = (r: MutasiRow, i: number) => [i + 1, fmtTanggal(r.tgl_peristiwa), r.nama, r.nik, r.jenis_kelamin, ttl(r), wn(r.warga_negara),
    tr(`event.${r.kode_peristiwa}` as MessageKey), r.no_kk, ket(r)];

  async function muat(p = 1) {
    page = p;
    error = '';
    busy = true;
    try {
      data = await getBukuMutasi(query(p, size));
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }
  onMount(() => muat());

  async function csv() {
    busy = true;
    try {
      const all = await fetchAll((p, s) => getBukuMutasi(query(p, s)));
      downloadCsv(`buku-mutasi-${dari}_${sampai}`, [head(), ...all.map(line)]);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    } finally {
      busy = false;
    }
  }
</script>

<div class="no-print mb-3 flex flex-wrap items-end gap-2">
  <label class="text-sm">{$t('bumindes.from')}<input type="date" class="input" bind:value={dari} max={sampai} onchange={() => muat()} /></label>
  <label class="text-sm">{$t('bumindes.to')}<input type="date" class="input" bind:value={sampai} min={dari} onchange={() => muat()} /></label>
  <label class="text-sm">{$t('mutasi.event')}
    <select class="input" bind:value={kode} onchange={() => muat()}>
      <option value="">{$t('common.all')}</option>
      {#each EV as k}<option value={k}>{$t(`event.${k}` as MessageKey)}</option>{/each}
    </select>
  </label>
  <label class="text-sm">{$t('bumindes.per_page')}
    <select class="input !w-24" bind:value={size} onchange={() => muat()}>{#each [50, 100, 250, 500] as n}<option value={n}>{n}</option>{/each}</select>
  </label>
  <button class="btn-default ml-auto" onclick={() => window.print()}><i class="fas fa-print"></i> {$t('bumindes.print')}</button>
  <button class="btn-default" onclick={csv} disabled={busy || !data?.total}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
</div>
{#if error}<div class="alert-danger no-print">{error}</div>{/if}

{#if data}
  <div class="card">
    <div class="card-body overflow-x-auto">
      <KopBuku judul={$t('bumindes.mutasi.title')} sub="{fmtTanggal(data.dari)} – {fmtTanggal(data.sampai)}" />
      <table class="bumindes w-full border border-gray-300 text-xs">
        <thead class="bg-gray-50"><tr>{#each head() as h}<th class="border p-1.5 text-left">{h}</th>{/each}</tr></thead>
        <tbody>
          {#each data.data as r, i (r.id)}
            {@const c = line(r, (page - 1) * size + i)}
            <tr>{#each c as v, j}<td class="border p-1.5 {j === 0 ? 'text-right tabular-nums' : ''} {j === 3 ? 'tabular-nums' : ''}">{v}</td>{/each}</tr>
          {:else}
            <tr><td colspan="10" class="border p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>

      <h3 class="mb-1 mt-4 text-sm font-semibold">{$t('bumindes.mutasi.summary')}</h3>
      <table class="bumindes w-full max-w-3xl border border-gray-300 text-xs">
        <thead class="bg-gray-50 text-right">
          <tr>
            <th class="border p-1.5 text-left" rowspan="2">{$t('mutasi.event')}</th>
            <th class="border p-1.5 text-center" colspan="2">WNI</th><th class="border p-1.5 text-center" colspan="2">WNA</th>
            <th class="border p-1.5" rowspan="2">{$t('laporan.total')}</th>
          </tr>
          <tr><th class="border p-1.5">{$t('sex.L')}</th><th class="border p-1.5">{$t('sex.P')}</th><th class="border p-1.5">{$t('sex.L')}</th><th class="border p-1.5">{$t('sex.P')}</th></tr>
        </thead>
        <tbody>
          {#each EV as k}
            {@const w = data.ringkasan[String(k)]}
            <tr class="text-right tabular-nums">
              <td class="border p-1.5 text-left">{$t(`event.${k}` as MessageKey)}</td>
              <td class="border p-1.5">{w?.wni.L ?? 0}</td><td class="border p-1.5">{w?.wni.P ?? 0}</td>
              <td class="border p-1.5">{w?.wna.L ?? 0}</td><td class="border p-1.5">{w?.wna.P ?? 0}</td>
              <td class="border p-1.5 font-medium">{w ? wargaTotal(w) : 0}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    <TandaTangan />
    </div>
    <div class="no-print"><Pagination {page} total={data.total} {size} onchange={muat} /></div>
  </div>
{/if}
