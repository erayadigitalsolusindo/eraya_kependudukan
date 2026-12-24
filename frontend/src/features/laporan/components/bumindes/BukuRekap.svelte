<script lang="ts">
  import { onMount } from 'svelte';
  import { getBukuRekap, type Rekap, type Warga } from '$features/laporan/bumindes';
  import { locale, t, tr, type MessageKey } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';
  import KopBuku from './KopBuku.svelte';
  import TandaTangan from './TandaTangan.svelte';

  const now = new Date();
  let tahun = $state(now.getFullYear());
  let data = $state<Rekap | null>(null);
  let error = $state('');
  const mname = (m: number) => new Date(2000, m - 1, 1).toLocaleDateString($locale, { month: 'long' });
  const zero: Warga = { wni: { L: 0, P: 0 }, wna: { L: 0, P: 0 } };
  const plus = (...ws: (Warga | undefined)[]): Warga =>
    ws.reduce<Warga>(
      (a, w) => ({ wni: { L: a.wni.L + (w?.wni.L ?? 0), P: a.wni.P + (w?.wni.P ?? 0) }, wna: { L: a.wna.L + (w?.wna.L ?? 0), P: a.wna.P + (w?.wna.P ?? 0) } }),
      zero
    );
  const cells = (w: Warga) => [w.wni.L, w.wni.P, w.wna.L, w.wna.P];

  /** Kelompok kolom: awal, penambahan (lahir, datang), pengurangan (mati, pindah/hilang/pergi), akhir. */
  const GROUPS: { key: string; label: MessageKey; pick: (b: Rekap['bulan'][number]) => Warga }[] = [
    { key: 'awal', label: 'laporan.begin', pick: (b) => b.awal },
    { key: 'lahir', label: 'event.1', pick: (b) => plus(b.kejadian['1']) },
    { key: 'datang', label: 'event.5', pick: (b) => plus(b.kejadian['5']) },
    { key: 'mati', label: 'event.2', pick: (b) => plus(b.kejadian['2']) },
    { key: 'pindah', label: 'bumindes.rekap.moved', pick: (b) => plus(b.kejadian['3'], b.kejadian['4'], b.kejadian['6']) },
    { key: 'akhir', label: 'laporan.end', pick: (b) => b.akhir }
  ];
  const sampaiBulan = $derived(tahun < now.getFullYear() ? 12 : tahun > now.getFullYear() ? 0 : now.getMonth() + 1);

  async function muat() {
    error = '';
    try {
      data = await getBukuRekap(tahun);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(muat);

  function csv() {
    if (!data) return;
    const sub = ['WNI-L', 'WNI-P', 'WNA-L', 'WNA-P'];
    downloadCsv(`rekap-penduduk-${data.tahun}`, [
      [tr('laporan.month'), ...GROUPS.flatMap((g) => sub.map((s) => `${tr(g.label)} ${s}`)), tr('bumindes.rekap.total_end')],
      ...data.bulan.map((b) => [mname(b.bulan), ...GROUPS.flatMap((g) => cells(g.pick(b))), cells(b.akhir).reduce((a, n) => a + n, 0)])
    ]);
  }
</script>

<div class="no-print mb-3 flex flex-wrap items-end gap-2">
  <label class="text-sm">{$t('laporan.year')}
    <input type="number" class="input !w-24" min="2000" max="2100" bind:value={tahun} onchange={muat} />
  </label>
  <button class="btn-default ml-auto" onclick={() => window.print()}><i class="fas fa-print"></i> {$t('bumindes.print')}</button>
  <button class="btn-default" onclick={csv} disabled={!data}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
</div>
{#if error}<div class="alert-danger no-print">{error}</div>{/if}

{#if data}
  <div class="card">
    <div class="card-body overflow-x-auto">
      <KopBuku judul={$t('bumindes.rekap.title')} sub={$t('laporan.year') + ' ' + data.tahun} />
      <table class="bumindes w-full border border-gray-300 text-xs">
        <thead class="bg-gray-50">
          <tr>
            <th class="border p-1.5 text-left" rowspan="3">{$t('laporan.month')}</th>
            {#each GROUPS as g}<th class="border p-1.5 text-center" colspan="4">{$t(g.label)}</th>{/each}
            <th class="border p-1.5 text-center" rowspan="3">{$t('bumindes.rekap.total_end')}</th>
          </tr>
          <tr>{#each GROUPS as g}<th class="border p-1 text-center" colspan="2">WNI</th><th class="border p-1 text-center" colspan="2">WNA</th>{/each}</tr>
          <tr>{#each GROUPS as g}{#each ['L', 'P', 'L', 'P'] as s}<th class="border p-1 text-center">{s}</th>{/each}{/each}</tr>
        </thead>
        <tbody>
          {#each data.bulan as b (b.bulan)}
            <tr class="text-right tabular-nums {b.bulan > sampaiBulan ? 'text-gray-400' : ''}">
              <td class="border p-1.5 text-left">{mname(b.bulan)}</td>
              {#each GROUPS as g}{#each cells(g.pick(b)) as n}<td class="border p-1">{n || '·'}</td>{/each}{/each}
              <td class="border p-1.5 font-semibold">{cells(b.akhir).reduce((a, n) => a + n, 0)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
      <p class="mt-2 text-xs text-gray-500">
        {$t('bumindes.rekap.note')} {$t('bumindes.rekap.kk_now', { n: data.keluarga_sekarang })}
      </p>
      <TandaTangan />
    </div>
  </div>
{/if}
