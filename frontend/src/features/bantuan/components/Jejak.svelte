<script lang="ts">
  import { onMount } from 'svelte';
  import { getJejak } from '../api';
  import type { JejakItem } from '../types';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { fmtTanggal } from '$lib/utils/date';
  import { rupiah } from '$lib/utils/rupiah';

  // Jejak transparansi satu penerima: siapa mencatat/menyalurkan/membatalkan, kapan, dan isinya.
  let { pid }: { pid: number } = $props();
  let items = $state<JejakItem[]>([]);
  let loaded = $state(false);
  let error = $state('');

  onMount(async () => {
    try {
      items = (await getJejak(pid)).data;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
    loaded = true;
  });

  const waktu = (iso: string) => {
    const d = new Date(iso.replace(' ', 'T'));
    if (isNaN(d.getTime())) return iso;
    const p = (n: number) => String(n).padStart(2, '0');
    return `${fmtTanggal(`${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`)} ${p(d.getHours())}:${p(d.getMinutes())}`;
  };

  function ringkas(it: JejakItem): string {
    const d = it.data ?? {};
    const out: string[] = [];
    if (it.aksi === 'salurkan') {
      if (d.tanggal) out.push(`${tr('bantuan.date_received')}: ${fmtTanggal(String(d.tanggal))}`);
      if (typeof d.jumlah === 'number') out.push(`${tr('bantuan.amount')}: ${rupiah(d.jumlah)}`);
    }
    if (it.aksi === 'batal_bantuan' && d.alasan) out.push(`${tr('bantuan.reason')}: ${d.alasan}`);
    if (d.catatan) out.push(`${tr('bantuan.note')}: ${d.catatan}`);
    return out.join(' · ');
  }
</script>

{#if error}<div class="alert-danger">{error}</div>{/if}
{#if loaded && !items.length && !error}<p class="text-sm text-gray-500">{$t('riwayat.empty')}</p>{/if}
<ol class="space-y-2 text-sm">
  {#each items as it, i (i)}
    <li class="flex gap-3">
      <span class="mt-1.5 h-2 w-2 shrink-0 rounded-full {it.aksi === 'batal_bantuan' ? 'bg-red-500' : it.aksi === 'salurkan' ? 'bg-green-600' : 'bg-blue-500'}"></span>
      <div>
        <div class="font-medium">{$t(`bantuan.trail.${it.aksi}` as MessageKey)}</div>
        <div class="text-xs text-gray-500">{waktu(it.waktu)} · {it.oleh || '–'}</div>
        {#if ringkas(it)}<div class="text-xs">{ringkas(it)}</div>{/if}
      </div>
    </li>
  {/each}
</ol>
