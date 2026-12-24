<script lang="ts">
  import { onMount } from 'svelte';
  import { getLaporanBantuan } from '$features/laporan/api';
  import LaporanTabs from '$features/laporan/components/LaporanTabs.svelte';
  import type { BantuanWilayahStat, LaporanBantuan } from '$features/laporan/types';
  import Select from '$lib/components/Select.svelte';
  import { locale, t, tr, type MessageKey } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';
  import { rupiah } from '$lib/utils/rupiah';

  interface Node extends BantuanWilayahStat {
    anak: Node[];
  }

  let tahun = $state(new Date().getFullYear());
  let programId = $state<number | ''>('');
  let data = $state<LaporanBantuan | null>(null);
  let error = $state('');
  let tutup = $state<Set<number>>(new Set());
  const fmt = (n: number) => new Intl.NumberFormat().format(n);
  const mname = (m: number) => new Date(2000, m - 1, 1).toLocaleDateString($locale, { month: 'long' });
  const ICON: Record<number, string> = { 1: 'fa-map-marked-alt', 2: 'fa-layer-group', 3: 'fa-home' };

  const programOptions = $derived([
    { value: '', label: $t('laporan.aid.all_programs') },
    ...(data?.program ?? []).map((p) => ({ value: p.id, label: p.nama }))
  ]);
  const pohon = $derived.by(() => {
    const kids = new Map<number, BantuanWilayahStat[]>();
    for (const w of data?.wilayah ?? []) kids.set(w.parent_id ?? 0, [...(kids.get(w.parent_id ?? 0) ?? []), w]);
    const build = (pid: number): Node[] => (kids.get(pid) ?? []).map((w) => ({ ...w, anak: build(w.id) }));
    return build(0);
  });
  const sebaranMax = $derived(Math.max(1, ...(data?.sebaran ?? [0])));
  const sebaranTotal = $derived((data?.sebaran ?? []).reduce((a, n) => a + n, 0));
  const bulanMax = $derived(Math.max(1, ...(data?.bulan ?? []).map((b) => b.diterima)));
  const pct = (n: number, of: number) => (of > 0 ? ((n / of) * 100).toFixed(1) + '%' : '–');
  const cards = $derived(
    data
      ? [
          { icon: 'fa-hand-holding-heart', color: 'bg-cyan-500', label: $t('laporan.aid.programs_active', { aktif: data.ringkasan.program_aktif, total: data.ringkasan.program }), value: fmt(data.ringkasan.program) },
          { icon: 'fa-users', color: 'bg-blue-600', label: $t('laporan.aid.col_registered'), value: fmt(data.ringkasan.penerima) },
          { icon: 'fa-check-circle', color: 'bg-emerald-600', label: $t('laporan.aid.col_received'), value: fmt(data.ringkasan.diterima) },
          { icon: 'fa-coins', color: 'bg-orange-500', label: $t('bantuan.total_delivered'), value: rupiah(data.ringkasan.tersalur) }
        ]
      : []
  );

  async function muat(fresh = false) {
    error = '';
    try {
      data = await getLaporanBantuan(tahun, programId, fresh);
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(() => muat());

  function ganti(v: string | number) {
    programId = v === '' ? '' : Number(v);
    muat();
  }
  function toggle(id: number) {
    const s = new Set(tutup);
    if (s.has(id)) s.delete(id);
    else s.add(id);
    tutup = s;
  }

  function csv() {
    if (!data) return;
    downloadCsv(`bantuan-program`, [
      [tr('laporan.aid.col_program'), tr('bantuan.source'), tr('bantuan.kind'), tr('bantuan.target'), tr('laporan.aid.col_quota'), tr('laporan.aid.col_registered'), tr('laporan.aid.col_received'), tr('bantuan.cancelled'), tr('laporan.aid.col_amount')],
      ...data.program.map((p) => [
        p.nama,
        tr(`bantuan.src.${p.sumber}` as MessageKey),
        tr(`bantuan.kind.${p.jenis}` as MessageKey),
        tr(`bantuan.target.${p.sasaran}` as MessageKey),
        p.kuota || tr('laporan.aid.unlimited'),
        p.penerima,
        p.diterima,
        p.batal,
        p.tersalur
      ])
    ]);
  }
  function csvWilayah() {
    if (!data) return;
    const rows: (string | number)[][] = [[tr('laporan.area.name'), tr('wilayah.area'), tr('laporan.aid.col_registered'), tr('laporan.aid.col_received'), tr('laporan.aid.col_amount')]];
    const walk = (ns: Node[], path: string[]) =>
      ns.forEach((n) => {
        rows.push([[...path, n.nama].join(' / '), tr(`wilayah.level.${n.level}` as MessageKey), n.penerima, n.diterima, n.tersalur]);
        walk(n.anak, [...path, n.nama]);
      });
    walk(pohon, []);
    rows.push([tr('laporan.area.none'), '', data.tanpa_wilayah.penerima, data.tanpa_wilayah.diterima, data.tanpa_wilayah.tersalur]);
    downloadCsv('bantuan-wilayah', rows);
  }
  function csvBulan() {
    if (!data) return;
    downloadCsv(`bantuan-bulanan-${data.tahun}`, [
      [tr('laporan.month'), tr('laporan.aid.col_received'), tr('laporan.aid.col_amount')],
      ...data.bulan.map((b) => [mname(b.bulan), b.diterima, b.tersalur])
    ]);
  }
</script>

{#snippet node(n: Node, depth: number)}
  <tr class="hover:bg-gray-50 {n.penerima === 0 ? 'text-gray-400' : ''}">
    <td class="border-b p-2" style="padding-left: {0.5 + depth * 1.5}rem">
      {#if n.anak.length}
        <button class="mr-1 w-4 text-gray-500" onclick={() => toggle(n.id)} aria-label={tutup.has(n.id) ? $t('laporan.expand') : $t('laporan.collapse')}>
          <i class="fas {tutup.has(n.id) ? 'fa-chevron-right' : 'fa-chevron-down'} text-[10px]"></i>
        </button>
      {:else}<span class="mr-1 inline-block w-4"></span>{/if}
      <i class="fas {ICON[n.level]} mr-2 text-gray-400"></i>{n.nama}
    </td>
    <td class="border-b p-2 text-right tabular-nums">{fmt(n.penerima)}</td>
    <td class="border-b p-2 text-right tabular-nums">{fmt(n.diterima)}</td>
    <td class="border-b p-2 text-right tabular-nums">{rupiah(n.tersalur)}</td>
  </tr>
  {#if !tutup.has(n.id)}{#each n.anak as a (a.id)}{@render node(a, depth + 1)}{/each}{/if}
{/snippet}

<LaporanTabs />
<div class="mb-3 flex flex-wrap items-center gap-2">
  <h1 class="text-xl font-semibold">{$t('laporan.aid.title')}</h1>
  <label class="ml-4 flex items-center gap-2 text-sm">
    {$t('laporan.year')}
    <input type="number" class="input !w-24" min="2000" max="2100" bind:value={tahun} onchange={() => muat()} />
  </label>
  <div class="w-64"><Select options={programOptions} required value={programId} onchange={ganti} aria-label={$t('laporan.aid.filter')} /></div>
  <button class="btn-default ml-auto" onclick={() => muat(true)}><i class="fas fa-sync-alt"></i> {$t('laporan.refresh')}</button>
</div>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if data}
  <div class="mb-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
    {#each cards as c (c.icon)}
      <div class="card flex items-center overflow-hidden">
        <span class="flex h-16 w-16 shrink-0 items-center justify-center text-2xl text-white {c.color}"><i class="fas {c.icon}"></i></span>
        <div class="min-w-0 px-3">
          <div class="truncate text-xs text-gray-500">{c.label}</div>
          <div class="truncate text-xl font-bold tabular-nums">{c.value}</div>
        </div>
      </div>
    {/each}
  </div>

  <div class="card mb-4">
    <div class="card-header gap-3">
      <h3 class="text-lg font-medium">{$t('laporan.aid.by_program')}</h3>
      <button class="btn-default ml-auto" onclick={csv}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
    </div>
    <div class="card-body overflow-x-auto">
      {#if data.program.length === 0}
        <p class="text-sm text-gray-500">{$t('laporan.aid.empty')}</p>
      {:else}
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr>
              <th class="border-b p-2">{$t('laporan.aid.col_program')}</th>
              <th class="border-b p-2">{$t('bantuan.source')}</th>
              <th class="border-b p-2 text-right">{$t('laporan.aid.col_quota')}</th>
              <th class="border-b p-2 text-right">{$t('laporan.aid.col_registered')}</th>
              <th class="border-b p-2 text-right">{$t('laporan.aid.col_received')}</th>
              <th class="border-b p-2 text-right">{$t('laporan.aid.col_realization')}</th>
              <th class="border-b p-2 text-right">{$t('bantuan.cancelled')}</th>
              <th class="border-b p-2 text-right">{$t('laporan.aid.col_amount')}</th>
            </tr>
          </thead>
          <tbody>
            {#each data.program as p (p.id)}
              <tr class="hover:bg-gray-50 {p.aktif ? '' : 'text-gray-400'}">
                <td class="border-b p-2">
                  {p.nama}
                  <span class="block text-xs text-gray-500">{$t(`bantuan.kind.${p.jenis}` as MessageKey)} · {$t(`bantuan.target.${p.sasaran}` as MessageKey)}{p.aktif ? '' : ' · ' + $t('laporan.aid.inactive')}</span>
                </td>
                <td class="border-b p-2">{$t(`bantuan.src.${p.sumber}` as MessageKey)}</td>
                <td class="border-b p-2 text-right tabular-nums">{p.kuota ? fmt(p.kuota) : $t('laporan.aid.unlimited')}</td>
                <td class="border-b p-2 text-right tabular-nums">{fmt(p.penerima)}</td>
                <td class="border-b p-2 text-right tabular-nums">{fmt(p.diterima)}</td>
                <td class="border-b p-2 text-right tabular-nums">{p.kuota ? pct(p.diterima, p.kuota) : pct(p.diterima, p.penerima)}</td>
                <td class="border-b p-2 text-right tabular-nums">{fmt(p.batal)}</td>
                <td class="border-b p-2 text-right font-medium tabular-nums">{rupiah(p.tersalur)}</td>
              </tr>
            {/each}
          </tbody>
          <tfoot class="bg-gray-50 font-semibold">
            <tr>
              <td class="p-2" colspan="3">{$t('laporan.total')}</td>
              <td class="p-2 text-right tabular-nums">{fmt(data.ringkasan.penerima)}</td>
              <td class="p-2 text-right tabular-nums">{fmt(data.ringkasan.diterima)}</td>
              <td class="p-2"></td>
              <td class="p-2 text-right tabular-nums">{fmt(data.ringkasan.batal)}</td>
              <td class="p-2 text-right tabular-nums">{rupiah(data.ringkasan.tersalur)}</td>
            </tr>
          </tfoot>
        </table>
      {/if}
    </div>
  </div>

  <div class="card mb-4">
    <div class="card-header gap-3">
      <h3 class="text-lg font-medium">{$t('laporan.aid.monthly')} {data.tahun}</h3>
      <button class="btn-default ml-auto" onclick={csvBulan}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
    </div>
    <div class="card-body">
      <ul class="space-y-1.5">
        {#each data.bulan as b (b.bulan)}
          <li class="grid grid-cols-[minmax(6rem,9rem)_1fr_auto] items-center gap-3 text-sm {b.diterima === 0 ? 'text-gray-400' : ''}">
            <span>{mname(b.bulan)}</span>
            <div class="h-4 overflow-hidden rounded bg-gray-100" role="img" aria-label="{mname(b.bulan)}: {fmt(b.diterima)}">
              <div class="h-full bg-primary" style="width:{(b.diterima / bulanMax) * 100}%"></div>
            </div>
            <span class="w-44 text-right tabular-nums">{fmt(b.diterima)} <span class="text-xs text-gray-500">· {rupiah(b.tersalur)}</span></span>
          </li>
        {/each}
      </ul>
    </div>
  </div>

  <div class="card mb-4">
    <div class="card-header gap-3">
      <h3 class="text-lg font-medium">{$t('laporan.aid.by_area')}</h3>
      <button class="btn-default ml-auto" onclick={csvWilayah}><i class="fas fa-file-csv"></i> {$t('laporan.csv')}</button>
    </div>
    <div class="card-body overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('laporan.area.name')}</th>
            <th class="border-b p-2 text-right">{$t('laporan.aid.col_registered')}</th>
            <th class="border-b p-2 text-right">{$t('laporan.aid.col_received')}</th>
            <th class="border-b p-2 text-right">{$t('laporan.aid.col_amount')}</th>
          </tr>
        </thead>
        <tbody>
          {#each pohon as d (d.id)}{@render node(d, 0)}{/each}
          {#if data.tanpa_wilayah.penerima > 0}
            <tr class="text-gray-500">
              <td class="border-b p-2 italic">{$t('laporan.area.none')}</td>
              <td class="border-b p-2 text-right tabular-nums">{fmt(data.tanpa_wilayah.penerima)}</td>
              <td class="border-b p-2 text-right tabular-nums">{fmt(data.tanpa_wilayah.diterima)}</td>
              <td class="border-b p-2 text-right tabular-nums">{rupiah(data.tanpa_wilayah.tersalur)}</td>
            </tr>
          {/if}
        </tbody>
      </table>
    </div>
  </div>

  <div class="card">
    <div class="card-header"><h3 class="text-lg font-medium">{$t('laporan.aid.equity')}</h3></div>
    <div class="card-body">
      <ul class="space-y-1.5">
        {#each data.sebaran as n, i (i)}
          <li class="grid grid-cols-[minmax(8rem,14rem)_1fr_auto] items-center gap-3 text-sm">
            <span>{$t(`laporan.aid.eq_${i}` as MessageKey)}</span>
            <div class="h-4 overflow-hidden rounded bg-gray-100" role="img" aria-label="{$t(`laporan.aid.eq_${i}` as MessageKey)}: {fmt(n)}">
              <div class="h-full {i === 0 ? 'bg-gray-400' : 'bg-primary'}" style="width:{(n / sebaranMax) * 100}%"></div>
            </div>
            <span class="w-28 text-right tabular-nums">{fmt(n)} <span class="text-xs text-gray-400">{pct(n, sebaranTotal)}</span></span>
          </li>
        {/each}
      </ul>
      <p class="mt-3 text-xs text-gray-500">{$t('laporan.aid.note')}</p>
    </div>
  </div>
{/if}
