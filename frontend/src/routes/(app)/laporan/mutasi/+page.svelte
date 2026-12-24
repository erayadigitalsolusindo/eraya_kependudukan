<script lang="ts">
  import { onMount } from 'svelte';
  import { getMutasiTahunan } from '$features/laporan/api';
  import LaporanTabs from '$features/laporan/components/LaporanTabs.svelte';
  import MovementChart from '$features/laporan/components/MovementChart.svelte';
  import { pengurangan, pertambahan, total, type MutasiTahunan } from '$features/laporan/types';
  import { locale, t, tr } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';

  const now = new Date();
  let tahun = $state(now.getFullYear());
  let data = $state<MutasiTahunan | null>(null);
  let error = $state('');
  const fmt = (n: number) => new Intl.NumberFormat().format(n);
  const mname = (m: number) => new Date(2000, m - 1, 1).toLocaleDateString($locale, { month: 'long' });
  const sampaiBulan = $derived(tahun < now.getFullYear() ? 12 : tahun > now.getFullYear() ? 0 : now.getMonth() + 1);
  const EV = [1, 5, 2, 3, 4, 6]; // urutan kolom: lahir, pindah masuk, mati, pindah keluar, hilang, tidak tetap pergi

  async function muat(fresh = false) {
    error = '';
    try {
      data = await getMutasiTahunan(tahun, fresh);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(() => muat());

  const sum = (k: number) => data?.bulan.reduce((a, b) => a + total(b.kejadian[String(k)] ?? { L: 0, P: 0 }), 0) ?? 0;

  function csv() {
    if (!data) return;
    downloadCsv(`mutasi-${data.tahun}`, [
      [tr('laporan.month'), tr('laporan.begin'), ...EV.map((k) => tr(`event.${k}` as never)), tr('laporan.end')],
      ...data.bulan.map((b) => [mname(b.bulan), total(b.awal), ...EV.map((k) => total(b.kejadian[String(k)] ?? { L: 0, P: 0 })), total(b.akhir)])
    ]);
  }
</script>

<LaporanTabs />
<div class="mb-3 flex flex-wrap items-center gap-2">
  <h1 class="text-xl font-semibold">{$t('laporan.tab_movement')}</h1>
  <label class="ml-4 flex items-center gap-2 text-sm">
    {$t('laporan.year')}
    <input type="number" class="input !w-24" min="2000" max="2100" bind:value={tahun} onchange={() => muat()} />
  </label>
  <button class="btn-default ml-auto" onclick={() => muat(true)}><i class="fas fa-sync-alt"></i> {$t('laporan.refresh')}</button>
  <button class="btn-default" onclick={csv} disabled={!data}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
</div>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if data}
  <div class="card mb-4"><div class="card-body"><MovementChart bulan={data.bulan} {sampaiBulan} /></div></div>

  <div class="card">
    <div class="card-body overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-right">
          <tr>
            <th class="border-b p-2 text-left">{$t('laporan.month')}</th><th class="border-b p-2">{$t('laporan.begin')}</th>
            {#each EV as k}<th class="border-b p-2">{$t(`event.${k}` as never)}</th>{/each}
            <th class="border-b p-2">{$t('laporan.end')}</th>
          </tr>
        </thead>
        <tbody>
          {#each data.bulan as b (b.bulan)}
            <tr class="hover:bg-gray-50 {b.bulan > sampaiBulan ? 'text-gray-400' : ''}">
              <td class="border-b p-2 text-left">{mname(b.bulan)}</td>
              <td class="border-b p-2 text-right tabular-nums" title="{$t('sex.L')} {b.awal.L} · {$t('sex.P')} {b.awal.P}">{fmt(total(b.awal))}</td>
              {#each EV as k}
                {@const c = b.kejadian[String(k)]}
                <td class="border-b p-2 text-right tabular-nums" title={c ? `${$t('sex.L')} ${c.L} · ${$t('sex.P')} ${c.P}` : ''}>{c ? fmt(total(c)) : '·'}</td>
              {/each}
              <td class="border-b p-2 text-right font-medium tabular-nums" title="{$t('sex.L')} {b.akhir.L} · {$t('sex.P')} {b.akhir.P}">{fmt(total(b.akhir))}</td>
            </tr>
          {/each}
        </tbody>
        <tfoot class="bg-gray-50 font-semibold">
          <tr>
            <td class="p-2">{$t('laporan.total')}</td>
            <td class="p-2 text-right tabular-nums">{fmt(total(data.bulan[0].awal))}</td>
            {#each EV as k}<td class="p-2 text-right tabular-nums">{fmt(sum(k))}</td>{/each}
            <td class="p-2 text-right tabular-nums">{fmt(total(data.bulan[11].akhir))}</td>
          </tr>
        </tfoot>
      </table>
      <p class="mt-2 text-xs text-gray-500">
        {$t('laporan.note_reconstruct')}
        {$t('laporan.sum_add_reduce', { add: fmt(data.bulan.reduce((a, b) => a + total(pertambahan(b)), 0)), reduce: fmt(data.bulan.reduce((a, b) => a + total(pengurangan(b)), 0)) })}
      </p>
    </div>
  </div>
{/if}
