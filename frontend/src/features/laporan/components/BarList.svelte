<script lang="ts">
  import { COLOR } from '../colors';

  // Daftar batang horizontal bertumpuk (L + P) dengan label, jumlah, dan persentase.
  interface Row {
    label: string;
    L: number;
    P: number;
  }
  let { rows, hideEmpty = false }: { rows: Row[]; hideEmpty?: boolean } = $props();

  const sum = $derived(rows.reduce((a, r) => a + r.L + r.P, 0));
  const max = $derived(Math.max(1, ...rows.map((r) => r.L + r.P)));
  const shown = $derived(hideEmpty ? rows.filter((r) => r.L + r.P > 0) : rows);
  const fmt = (n: number) => new Intl.NumberFormat().format(n);
  const pct = (n: number) => (sum ? ((n / sum) * 100).toFixed(1) + '%' : '0%');
</script>

<ul class="space-y-1.5">
  {#each shown as r (r.label)}
    {@const n = r.L + r.P}
    <li class="grid grid-cols-[minmax(8rem,14rem)_1fr_auto] items-center gap-3 text-sm">
      <span class="truncate" title={r.label}>{r.label}</span>
      <div class="flex h-4 overflow-hidden rounded bg-gray-100" role="img" aria-label="{r.label}: {fmt(n)}">
        <div style="width:{(r.L / max) * 100}%; background:{COLOR.male}"></div>
        <div style="width:{(r.P / max) * 100}%; background:{COLOR.female}"></div>
      </div>
      <span class="w-28 text-right tabular-nums text-gray-700">{fmt(n)} <span class="text-xs text-gray-400">{pct(n)}</span></span>
    </li>
  {/each}
</ul>
