<script lang="ts">
  import { onMount } from 'svelte';
  import { getRingkasan, getStatistik } from '$features/laporan/api';
  import BarList from '$features/laporan/components/BarList.svelte';
  import LaporanTabs from '$features/laporan/components/LaporanTabs.svelte';
  import { KATEGORI, total, type Kategori, type KodeRow, type Ringkasan, type Statistik } from '$features/laporan/types';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { muatRef, refText } from '$lib/pekerjaan';
  import { downloadCsv } from '$lib/utils/csv';

  let ringkasan = $state<Ringkasan | null>(null);
  let stat = $state<Statistik | null>(null);
  let kategori = $state<Kategori>('agama');
  let error = $state('');
  const fmt = (n: number) => new Intl.NumberFormat().format(n);
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const kategoriOptions = $derived(KATEGORI.map((k) => ({ value: k, label: $t(`laporan.cat.${k}` as MessageKey) })));

  const label = (s: Statistik, b: KodeRow) => (b.kode === 0 ? tr('laporan.unset') : (b.nama ?? $refText(s.ref, b.kode)));

  async function muat(fresh = false) {
    error = '';
    try {
      [ringkasan, stat] = await Promise.all([getRingkasan(fresh), getStatistik(kategori, fresh)]);
    } catch (e) {
      error = msg(e);
    }
  }
  onMount(() => {
    muatRef();
    muat();
  });

  async function ganti(v: string | number) {
    kategori = v as Kategori;
    try {
      stat = await getStatistik(kategori);
    } catch (e) {
      error = msg(e);
    }
  }

  const rows = $derived(stat ? stat.baris.map((b) => ({ label: label(stat!, b), L: b.L, P: b.P })) : []);
  function csv() {
    if (!stat) return;
    downloadCsv(`statistik-${stat.kategori}`, [
      [tr(`laporan.cat.${stat.kategori}` as MessageKey), tr('sex.L'), tr('sex.P'), tr('laporan.total')],
      ...stat.baris.map((b) => [label(stat!, b), b.L, b.P, b.jumlah])
    ]);
  }

  const cards = $derived(
    ringkasan
      ? [
          { icon: 'fa-users', color: 'bg-cyan-500', label: $t('laporan.sum.population'), value: total(ringkasan.penduduk) },
          { icon: 'fa-mars', color: 'bg-blue-600', label: $t('sex.L'), value: ringkasan.penduduk.L },
          { icon: 'fa-venus', color: 'bg-orange-500', label: $t('sex.P'), value: ringkasan.penduduk.P },
          { icon: 'fa-id-card', color: 'bg-emerald-600', label: $t('laporan.sum.families'), value: ringkasan.keluarga },
          { icon: 'fa-user-slash', color: 'bg-gray-500', label: $t('laporan.sum.no_family'), value: ringkasan.tanpa_keluarga },
          { icon: 'fa-baby', color: 'bg-green-600', label: $t('laporan.sum.born', { year: ringkasan.tahun }), value: total(ringkasan.lahir) },
          { icon: 'fa-cross', color: 'bg-red-600', label: $t('laporan.sum.died', { year: ringkasan.tahun }), value: total(ringkasan.mati) },
          { icon: 'fa-exchange-alt', color: 'bg-indigo-500', label: $t('laporan.sum.moved', { year: ringkasan.tahun }), value: total(ringkasan.masuk) + ' / ' + total(ringkasan.keluar) }
        ]
      : []
  );
</script>

<LaporanTabs />
<div class="mb-3 flex items-center">
  <h1 class="text-xl font-semibold">{$t('laporan.title')}</h1>
  <button class="btn-default ml-auto" onclick={() => muat(true)}><i class="fas fa-sync-alt"></i> {$t('laporan.refresh')}</button>
</div>
{#if error}<div class="alert-danger">{error}</div>{/if}

<div class="mb-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
  {#each cards as c (c.label)}
    <div class="card flex items-center overflow-hidden">
      <span class="flex h-16 w-16 shrink-0 items-center justify-center text-2xl text-white {c.color}"><i class="fas {c.icon}"></i></span>
      <div class="min-w-0 px-3">
        <div class="truncate text-xs text-gray-500">{c.label}</div>
        <div class="text-xl font-bold tabular-nums">{typeof c.value === 'number' ? fmt(c.value) : c.value}</div>
      </div>
    </div>
  {/each}
</div>

<div class="card">
  <div class="card-header gap-3">
    <h3 class="text-lg font-medium">{$t('laporan.by_category')}</h3>
    <div class="w-56"><Select options={kategoriOptions} required value={kategori} onchange={ganti} aria-label={$t('laporan.category')} /></div>
    <button class="btn-default ml-auto" onclick={csv} disabled={!stat}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
  </div>
  <div class="card-body">
    {#if stat}
      <div class="mb-4 flex gap-4 text-xs text-gray-600">
        <span><span class="mr-1 inline-block h-2.5 w-2.5 rounded-sm align-middle" style="background:#2563eb"></span>{$t('sex.L')}</span>
        <span><span class="mr-1 inline-block h-2.5 w-2.5 rounded-sm align-middle" style="background:#ea580c"></span>{$t('sex.P')}</span>
      </div>
      <BarList {rows} hideEmpty />
      <div class="mt-5 overflow-x-auto">
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr><th class="border-b p-2">{$t(`laporan.cat.${stat.kategori}` as MessageKey)}</th><th class="border-b p-2 text-right">{$t('sex.L')}</th><th class="border-b p-2 text-right">{$t('sex.P')}</th><th class="border-b p-2 text-right">{$t('laporan.total')}</th></tr>
          </thead>
          <tbody>
            {#each stat.baris as b (b.kode)}
              <tr class="hover:bg-gray-50 {b.jumlah === 0 ? 'text-gray-400' : ''}">
                <td class="border-b p-2">{label(stat, b)}</td>
                <td class="border-b p-2 text-right tabular-nums">{fmt(b.L)}</td><td class="border-b p-2 text-right tabular-nums">{fmt(b.P)}</td>
                <td class="border-b p-2 text-right font-medium tabular-nums">{fmt(b.jumlah)}</td>
              </tr>
            {/each}
          </tbody>
          <tfoot class="bg-gray-50 font-semibold">
            <tr>
              <td class="p-2">{$t('laporan.total')}</td>
              <td class="p-2 text-right tabular-nums">{fmt(stat.baris.reduce((a, b) => a + b.L, 0))}</td>
              <td class="p-2 text-right tabular-nums">{fmt(stat.baris.reduce((a, b) => a + b.P, 0))}</td>
              <td class="p-2 text-right tabular-nums">{fmt(stat.baris.reduce((a, b) => a + b.jumlah, 0))}</td>
            </tr>
          </tfoot>
        </table>
      </div>
    {/if}
  </div>
</div>
