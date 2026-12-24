<script lang="ts">
  import { t } from '$lib/i18n';
  import { COLOR } from '../colors';
  import { ageLabel, type SexCount } from '../types';

  // Piramida penduduk: laki-laki di kiri, perempuan di kanan; baris terbawah = termuda.
  let { groups }: { groups: SexCount[] } = $props();

  const W = 640;
  const ROW = 24;
  const MID = 44; // lebar kolom label tengah
  const PAD = 56; // ruang angka di ujung batang
  const H = $derived(groups.length * ROW + 28);
  const half = (W - MID) / 2;
  const max = $derived(Math.max(1, ...groups.flatMap((g) => [g.L, g.P])));
  const scale = (n: number) => (n / max) * (half - PAD);
  const fmt = (n: number) => new Intl.NumberFormat().format(n);
  const rows = $derived(groups.map((g, i) => ({ g, i, y: (groups.length - 1 - i) * ROW + 6 })));
  const totalL = $derived(groups.reduce((a, g) => a + g.L, 0));
  const totalP = $derived(groups.reduce((a, g) => a + g.P, 0));
</script>

<figure class="w-full">
  <svg viewBox="0 0 {W} {H}" class="h-auto w-full" role="img" aria-label={$t('laporan.pyramid_aria', { l: totalL, p: totalP })}>
    {#each rows as { g, i, y } (i)}
      <g>
        <title>{ageLabel(i, groups.length - 1)}: {$t('sex.L')} {fmt(g.L)}, {$t('sex.P')} {fmt(g.P)}</title>
        <!-- laki-laki -->
        <rect x={half - scale(g.L)} {y} width={scale(g.L)} height={ROW - 6} fill={COLOR.male} rx="2" />
        <text x={half - scale(g.L) - 4} y={y + 12} text-anchor="end" font-size="11" fill={COLOR.text}>{fmt(g.L)}</text>
        <!-- label umur -->
        <text x={half + MID / 2} y={y + 12} text-anchor="middle" font-size="11" fill={COLOR.text} font-weight="600">{ageLabel(i, groups.length - 1)}</text>
        <!-- perempuan -->
        <rect x={half + MID} {y} width={scale(g.P)} height={ROW - 6} fill={COLOR.female} rx="2" />
        <text x={half + MID + scale(g.P) + 4} y={y + 12} text-anchor="start" font-size="11" fill={COLOR.text}>{fmt(g.P)}</text>
      </g>
    {/each}
    <line x1={half} x2={half} y1="0" y2={H - 22} stroke={COLOR.axis} stroke-width="0.5" />
    <line x1={half + MID} x2={half + MID} y1="0" y2={H - 22} stroke={COLOR.axis} stroke-width="0.5" />
    <g font-size="12" fill={COLOR.text}>
      <rect x={half - 150} y={H - 16} width="10" height="10" fill={COLOR.male} rx="2" /><text x={half - 136} y={H - 7}>{$t('sex.L')} ({fmt(totalL)})</text>
      <rect x={half + MID + 40} y={H - 16} width="10" height="10" fill={COLOR.female} rx="2" /><text x={half + MID + 54} y={H - 7}>{$t('sex.P')} ({fmt(totalP)})</text>
    </g>
  </svg>
</figure>
