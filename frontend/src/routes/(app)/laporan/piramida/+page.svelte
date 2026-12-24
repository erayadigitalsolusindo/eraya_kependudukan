<script lang="ts">
  import { onMount } from 'svelte';
  import { getPiramida } from '$features/laporan/api';
  import LaporanTabs from '$features/laporan/components/LaporanTabs.svelte';
  import PopulationPyramid from '$features/laporan/components/PopulationPyramid.svelte';
  import { ageLabel, total, type Piramida } from '$features/laporan/types';
  import { listWilayah } from '$features/wilayah/api';
  import type { Wilayah } from '$features/wilayah/types';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';

  let data = $state<Piramida | null>(null);
  let wilayah = $state<Wilayah[]>([]);
  let wid = $state<number | ''>('');
  let error = $state('');
  const fmt = (n: number) => new Intl.NumberFormat().format(n);

  // Pilihan wilayah dengan jalur lengkap & indentasi tingkat.
  const options = $derived.by(() => {
    const by = new Map(wilayah.map((x) => [x.id, x]));
    const path = (x: Wilayah): string => (x.parent_id && by.get(x.parent_id) ? `${path(by.get(x.parent_id)!)} / ${x.nama}` : x.nama);
    return wilayah.map((x) => ({ value: x.id, label: path(x) }));
  });

  async function muat(fresh = false) {
    error = '';
    try {
      data = await getPiramida(wid, fresh);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(async () => {
    wilayah = await listWilayah().catch(() => []);
    await muat();
  });

  const sum = $derived(data ? data.kelompok.reduce((a, g) => a + total(g), 0) : 0);
  function csv() {
    if (!data) return;
    downloadCsv('piramida-penduduk', [
      [tr('laporan.age_group'), tr('sex.L'), tr('sex.P'), tr('laporan.total')],
      ...data.kelompok.map((g, i) => [ageLabel(i, data!.kelompok.length - 1), g.L, g.P, total(g)])
    ]);
  }
</script>

<LaporanTabs />
<div class="mb-3 flex flex-wrap items-center gap-2">
  <h1 class="text-xl font-semibold">{$t('laporan.tab_pyramid')}</h1>
  <div class="ml-4 w-72">
    <Select {options} placeholder={$t('laporan.all_area')} bind:value={wid} onchange={() => muat()} aria-label={$t('laporan.area_filter')} />
  </div>
  <button class="btn-default ml-auto" onclick={() => muat(true)}><i class="fas fa-sync-alt"></i> {$t('laporan.refresh')}</button>
  <button class="btn-default" onclick={csv} disabled={!data}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
</div>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if data}
  <div class="grid gap-4 lg:grid-cols-[2fr_1fr]">
    <div class="card"><div class="card-body"><PopulationPyramid groups={data.kelompok} /></div></div>
    <div class="card">
      <div class="card-body overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-right text-gray-600"><tr><th class="p-1 text-left">{$t('laporan.age_group')}</th><th class="p-1">{$t('sex.L')}</th><th class="p-1">{$t('sex.P')}</th><th class="p-1">%</th></tr></thead>
          <tbody>
            {#each data.kelompok as g, i (i)}
              <tr class="border-t border-gray-100 text-right tabular-nums">
                <td class="p-1 text-left">{ageLabel(i, data.kelompok.length - 1)}</td><td class="p-1">{fmt(g.L)}</td><td class="p-1">{fmt(g.P)}</td>
                <td class="p-1 text-gray-500">{sum ? ((total(g) / sum) * 100).toFixed(1) : '0.0'}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  </div>
{/if}
