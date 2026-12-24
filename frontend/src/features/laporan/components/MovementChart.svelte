<script lang="ts">
  import { locale, t } from '$lib/i18n';
  import { COLOR } from '../colors';
  import { pengurangan, pertambahan, total, type BulanRow } from '../types';

  // Pertambahan (lahir + pindah masuk) vs pengurangan (mati + pindah keluar + hilang + pergi) per bulan.
  let { bulan, sampaiBulan = 12 }: { bulan: BulanRow[]; sampaiBulan?: number } = $props();

  const W = 640;
  const H = 220;
  const L = 36;
  const B = 24;
  const T = 12;
  const data = $derived(bulan.map((b) => ({ m: b.bulan, add: total(pertambahan(b)), red: total(pengurangan(b)) })));
  const max = $derived(Math.max(1, ...data.flatMap((d) => [d.add, d.red])));
  const slot = (W - L) / 12;
  const barW = slot * 0.32;
  const y = (n: number) => T + (H - T - B) * (1 - n / max);
  const ticks = $derived([0, 0.5, 1].map((f) => Math.round(max * f)));
  const mname = (m: number) => new Date(2000, m - 1, 1).toLocaleDateString($locale, { month: 'short' });
</script>

<figure class="w-full">
  <svg viewBox="0 0 {W} {H}" class="h-auto w-full" role="img" aria-label={$t('laporan.movement_aria')}>
    {#each ticks as tk}
      <line x1={L} x2={W} y1={y(tk)} y2={y(tk)} stroke={COLOR.axis} stroke-width="0.4" stroke-dasharray="3 3" />
      <text x={L - 4} y={y(tk) + 3} text-anchor="end" font-size="10" fill={COLOR.text}>{tk}</text>
    {/each}
    {#each data as d, i (d.m)}
      {@const x0 = L + slot * i + slot / 2}
      <g opacity={d.m > sampaiBulan ? 0.3 : 1}>
        <title>{mname(d.m)}: {$t('laporan.add')} {d.add}, {$t('laporan.reduce')} {d.red}</title>
        <rect x={x0 - barW - 1} y={y(d.add)} width={barW} height={H - B - y(d.add)} fill={COLOR.add} rx="2" />
        <rect x={x0 + 1} y={y(d.red)} width={barW} height={H - B - y(d.red)} fill={COLOR.reduce} rx="2" />
        {#if d.add > 0}<text x={x0 - barW / 2 - 1} y={y(d.add) - 2} text-anchor="middle" font-size="9" fill={COLOR.text}>{d.add}</text>{/if}
        {#if d.red > 0}<text x={x0 + barW / 2 + 1} y={y(d.red) - 2} text-anchor="middle" font-size="9" fill={COLOR.text}>{d.red}</text>{/if}
        <text x={x0} y={H - 8} text-anchor="middle" font-size="10" fill={COLOR.text}>{mname(d.m)}</text>
      </g>
    {/each}
    <line x1={L} x2={W} y1={H - B} y2={H - B} stroke={COLOR.axis} stroke-width="0.8" />
  </svg>
  <figcaption class="mt-1 flex justify-center gap-4 text-xs text-gray-600">
    <span><span class="mr-1 inline-block h-2.5 w-2.5 rounded-sm align-middle" style="background:{COLOR.add}"></span>{$t('laporan.add')}</span>
    <span><span class="mr-1 inline-block h-2.5 w-2.5 rounded-sm align-middle" style="background:{COLOR.reduce}"></span>{$t('laporan.reduce')}</span>
  </figcaption>
</figure>
