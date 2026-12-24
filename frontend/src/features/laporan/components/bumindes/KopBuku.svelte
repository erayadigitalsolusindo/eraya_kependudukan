<script lang="ts">
  import { onMount } from 'svelte';
  import { getProfil } from '$features/surat/api';
  import type { Profil } from '$features/surat/types';
  import { t } from '$lib/i18n';
  import { fmtTanggal, today } from '$lib/utils/date';

  /** Kop buku: nama desa (dari identitas desa) + judul + keterangan periode/filter. Tampil juga saat dicetak. */
  let { judul, sub = '' }: { judul: string; sub?: string } = $props();
  let profil = $state<Profil | null>(null);
  onMount(async () => {
    try {
      profil = await getProfil();
    } catch {
      /* kop tetap tampil tanpa nama desa */
    }
  });
</script>

<header class="mb-3 text-center">
  {#if profil?.nama_desa}
    <div class="text-sm font-semibold uppercase">{$t('bumindes.kop_desa', { desa: profil.nama_desa })}</div>
    <div class="text-xs text-gray-600">{[profil.kecamatan, profil.kabupaten, profil.provinsi].filter(Boolean).join(' · ')}</div>
  {/if}
  <h2 class="mt-1 text-lg font-bold uppercase">{judul}</h2>
  {#if sub}<div class="text-sm text-gray-600">{sub}</div>{/if}
  <div class="hidden text-xs text-gray-500 print:block">{$t('bumindes.printed', { date: fmtTanggal(today()) })}</div>
</header>
