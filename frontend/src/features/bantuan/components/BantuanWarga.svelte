<script lang="ts">
  import { onMount } from 'svelte';
  import { bantuanWarga } from '../api';
  import type { Penerima } from '../types';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { fmtTanggal } from '$lib/utils/date';
  import { rupiah } from '$lib/utils/rupiah';

  // Bantuan yang diterima seorang penduduk (dan KK-nya), untuk halaman detail penduduk.
  let { pendudukId }: { pendudukId: number } = $props();
  let rows = $state<Penerima[]>([]);
  let loaded = $state(false);
  let error = $state('');
  const warna: Record<string, string> = { terdaftar: 'bg-yellow-100 text-yellow-800', diterima: 'bg-green-100 text-green-800', batal: 'bg-gray-200 text-gray-600' };

  onMount(async () => {
    try {
      rows = (await bantuanWarga({ penduduk_id: pendudukId })).data;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
    loaded = true;
  });
</script>

{#if error}<div class="alert-danger m-4">{error}</div>{/if}
{#if loaded && !rows.length && !error}<p class="p-4 text-sm text-gray-500">{$t('bantuan.none_for_resident')}</p>{/if}
{#if rows.length}
  <div class="overflow-x-auto">
    <table class="w-full text-sm">
      <thead class="bg-gray-50 text-left">
        <tr>
          <th class="border-b p-2">{$t('bantuan.program')}</th><th class="border-b p-2">{$t('bantuan.recipient_kind')}</th>
          <th class="border-b p-2">{$t('kas.status')}</th><th class="border-b p-2">{$t('bantuan.date_received')}</th><th class="border-b p-2 text-right">{$t('bantuan.amount')}</th>
        </tr>
      </thead>
      <tbody>
        {#each rows as r (r.id)}
          <tr>
            <td class="border-b p-2"><a class="text-primary hover:underline" href="/bantuan/{r.program_id}">{r.program}</a></td>
            <td class="border-b p-2">{r.penduduk_id ? $t('bantuan.target.penduduk') : $t('bantuan.target.keluarga')}</td>
            <td class="border-b p-2"><span class="rounded px-2 py-0.5 text-xs {warna[r.status]}">{$t(`bantuan.pstatus.${r.status}` as MessageKey)}</span></td>
            <td class="whitespace-nowrap border-b p-2">{r.tanggal_terima ? fmtTanggal(r.tanggal_terima) : '–'}</td>
            <td class="border-b p-2 text-right">{r.jumlah === null ? '–' : rupiah(r.jumlah)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}
