<script lang="ts">
  import { onMount } from 'svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { fmtTanggal } from '$lib/utils/date';
  import type { RiwayatItem } from '../types';
  import PerubahanData from './PerubahanData.svelte';

  let { muat }: { muat: () => Promise<{ data: RiwayatItem[] }> } = $props();

  let items = $state<RiwayatItem[]>([]);
  let loaded = $state(false);
  let error = $state('');

  onMount(async () => {
    try {
      items = (await muat()).data;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
    loaded = true;
  });

  const waktu = (iso: string) => {
    const d = new Date(iso);
    const p = (n: number) => String(n).padStart(2, '0');
    return `${fmtTanggal(`${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`)} ${p(d.getHours())}:${p(d.getMinutes())}`;
  };

  /** Teks peristiwa keluarga; detail menjelaskan nilai lama → baru. */
  function teksKeluarga(it: RiwayatItem): string {
    const d = it.detail ?? {};
    const k = it.kode ?? 0;
    const nama = d.nama ? ` (${d.nama})` : '';
    if (k === 9) return `${tr('kevent.9')}${nama}: ${tr(`shdk.${d.dari}` as MessageKey)} → ${tr(`shdk.${d.ke}` as MessageKey)}`;
    if (k === 10) return `${tr('kevent.10')}: ${d.dari} → ${d.ke}`;
    if ((k === 11 || k === 12) && d.no_kk) return `${tr(`kevent.${k}` as MessageKey)}: ${d.no_kk}${d.jumlah ? ` (${tr('riwayat.members', { n: Number(d.jumlah) })})` : ''}`;
    if (k === 2 && d.hubungan) return `${tr('kevent.2')}${nama}: ${tr(`shdk.${d.hubungan}` as MessageKey)}`;
    return `${tr(`kevent.${k}` as MessageKey)}${nama}`;
  }
</script>

{#if error}<div class="alert-danger m-4">{error}</div>{/if}
{#if loaded && !items.length && !error}<p class="p-4 text-sm text-gray-500">{$t('riwayat.empty')}</p>{/if}
<ol class="space-y-3 p-4 text-sm">
  {#each items as it, i (i)}
    <li class="flex gap-3">
      <span class="mt-1 h-2.5 w-2.5 shrink-0 rounded-full {it.sumber === 'audit' ? 'bg-blue-500' : it.sumber === 'peristiwa' ? 'bg-green-600' : 'bg-orange-500'}"></span>
      <div class="min-w-0 flex-1">
        <div class="font-medium">
          {#if it.sumber === 'peristiwa'}
            {$t(`event.${it.kode}` as MessageKey)}
          {:else if it.sumber === 'keluarga'}
            {teksKeluarga(it)}
          {:else}
            {$t(`audit.action.${it.aksi}` as MessageKey)}
          {/if}
        </div>
        <div class="text-xs text-gray-500">
          {waktu(it.waktu)} · {it.user || '–'}{#if it.tgl_peristiwa} · {$t('riwayat.event_date')} {fmtTanggal(it.tgl_peristiwa)}{/if}
        </div>
        {#if it.sumber === 'audit'}<div class="mt-1 text-xs"><PerubahanData data={it.detail} /></div>{/if}
      </div>
    </li>
  {/each}
</ol>
