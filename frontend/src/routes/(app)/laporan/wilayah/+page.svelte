<script lang="ts">
  import { onMount } from 'svelte';
  import { getStatistikWilayah } from '$features/laporan/api';
  import LaporanTabs from '$features/laporan/components/LaporanTabs.svelte';
  import type { StatistikWilayah, WilayahStat } from '$features/laporan/types';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';

  interface Node extends WilayahStat {
    anak: Node[];
  }

  let data = $state<StatistikWilayah | null>(null);
  let error = $state('');
  let tutup = $state<Set<number>>(new Set()); // wilayah yang sub-barisnya disembunyikan
  const fmt = (n: number) => new Intl.NumberFormat().format(n);
  const ICON: Record<number, string> = { 1: 'fa-map-marked-alt', 2: 'fa-layer-group', 3: 'fa-home' };

  const pohon = $derived.by(() => {
    const kids = new Map<number, WilayahStat[]>();
    for (const w of data?.wilayah ?? []) kids.set(w.parent_id ?? 0, [...(kids.get(w.parent_id ?? 0) ?? []), w]);
    const build = (pid: number): Node[] => (kids.get(pid) ?? []).map((w) => ({ ...w, anak: build(w.id) }));
    return build(0);
  });
  const grand = $derived(
    data
      ? {
          L: data.wilayah.filter((w) => w.level === 1).reduce((a, w) => a + w.penduduk.L, 0) + data.tanpa_wilayah.penduduk.L,
          P: data.wilayah.filter((w) => w.level === 1).reduce((a, w) => a + w.penduduk.P, 0) + data.tanpa_wilayah.penduduk.P,
          kk: data.wilayah.filter((w) => w.level === 1).reduce((a, w) => a + w.keluarga, 0) + data.tanpa_wilayah.keluarga
        }
      : { L: 0, P: 0, kk: 0 }
  );

  async function muat(fresh = false) {
    error = '';
    try {
      data = await getStatistikWilayah(fresh);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(() => muat());

  function toggle(id: number) {
    const s = new Set(tutup);
    if (s.has(id)) s.delete(id);
    else s.add(id);
    tutup = s;
  }

  function csv() {
    if (!data) return;
    const rows: (string | number)[][] = [[tr('laporan.area.name'), tr('wilayah.area'), tr('sex.L'), tr('sex.P'), tr('laporan.total'), tr('laporan.area.families')]];
    const walk = (ns: Node[], path: string[]) =>
      ns.forEach((n) => {
        rows.push([[...path, n.nama].join(' / '), tr(`wilayah.level.${n.level}` as MessageKey), n.penduduk.L, n.penduduk.P, n.jumlah, n.keluarga]);
        walk(n.anak, [...path, n.nama]);
      });
    walk(pohon, []);
    rows.push([tr('laporan.area.none'), '', data.tanpa_wilayah.penduduk.L, data.tanpa_wilayah.penduduk.P, data.tanpa_wilayah.jumlah, data.tanpa_wilayah.keluarga]);
    downloadCsv('statistik-wilayah', rows);
  }
</script>

{#snippet node(n: Node, depth: number)}
  <tr class="hover:bg-gray-50">
    <td class="border-b p-2" style="padding-left: {0.5 + depth * 1.5}rem">
      {#if n.anak.length}
        <button class="mr-1 w-4 text-gray-500" onclick={() => toggle(n.id)} aria-label={tutup.has(n.id) ? $t('laporan.expand') : $t('laporan.collapse')}>
          <i class="fas {tutup.has(n.id) ? 'fa-chevron-right' : 'fa-chevron-down'} text-[10px]"></i>
        </button>
      {:else}<span class="mr-1 inline-block w-4"></span>{/if}
      <i class="fas {ICON[n.level]} mr-2 text-gray-400"></i>{n.nama}
    </td>
    <td class="border-b p-2 text-right tabular-nums">{fmt(n.penduduk.L)}</td>
    <td class="border-b p-2 text-right tabular-nums">{fmt(n.penduduk.P)}</td>
    <td class="border-b p-2 text-right font-medium tabular-nums">{fmt(n.jumlah)}</td>
    <td class="border-b p-2 text-right tabular-nums">{fmt(n.keluarga)}</td>
  </tr>
  {#if !tutup.has(n.id)}{#each n.anak as a (a.id)}{@render node(a, depth + 1)}{/each}{/if}
{/snippet}

<LaporanTabs />
<div class="mb-3 flex items-center gap-2">
  <h1 class="text-xl font-semibold">{$t('laporan.tab_area')}</h1>
  <button class="btn-default ml-auto" onclick={() => muat(true)}><i class="fas fa-sync-alt"></i> {$t('laporan.refresh')}</button>
  <button class="btn-default" onclick={csv} disabled={!data}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
</div>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if data}
  <div class="card">
    <div class="card-body overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('laporan.area.name')}</th><th class="border-b p-2 text-right">{$t('sex.L')}</th><th class="border-b p-2 text-right">{$t('sex.P')}</th>
            <th class="border-b p-2 text-right">{$t('laporan.total')}</th><th class="border-b p-2 text-right">{$t('laporan.area.families')}</th>
          </tr>
        </thead>
        <tbody>
          {#each pohon as d (d.id)}{@render node(d, 0)}{/each}
          {#if data.tanpa_wilayah.jumlah > 0}
            <tr class="text-gray-500">
              <td class="border-b p-2 italic">{$t('laporan.area.none')}</td>
              <td class="border-b p-2 text-right tabular-nums">{fmt(data.tanpa_wilayah.penduduk.L)}</td><td class="border-b p-2 text-right tabular-nums">{fmt(data.tanpa_wilayah.penduduk.P)}</td>
              <td class="border-b p-2 text-right tabular-nums">{fmt(data.tanpa_wilayah.jumlah)}</td><td class="border-b p-2 text-right tabular-nums">{fmt(data.tanpa_wilayah.keluarga)}</td>
            </tr>
          {/if}
        </tbody>
        <tfoot class="bg-gray-50 font-semibold">
          <tr>
            <td class="p-2">{$t('laporan.total')}</td>
            <td class="p-2 text-right tabular-nums">{fmt(grand.L)}</td><td class="p-2 text-right tabular-nums">{fmt(grand.P)}</td>
            <td class="p-2 text-right tabular-nums">{fmt(grand.L + grand.P)}</td><td class="p-2 text-right tabular-nums">{fmt(grand.kk)}</td>
          </tr>
        </tfoot>
      </table>
    </div>
  </div>
{/if}
