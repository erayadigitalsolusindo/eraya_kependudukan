<script lang="ts">
  import { onMount } from 'svelte';
  import { getProfil, listPamong } from '$features/surat/api';
  import type { Pamong } from '$features/surat/types';
  import { t } from '$lib/i18n';
  import { fmtTanggal, today } from '$lib/utils/date';

  /** Blok pengesahan (hanya tampil saat dicetak): kepala desa & sekretaris dari menu Perangkat Desa. */
  let desa = $state('');
  let pejabat = $state<Pamong[]>([]);
  onMount(async () => {
    try {
      desa = (await getProfil()).nama_desa;
    } catch {
      /* tanpa nama desa */
    }
    try {
      const aktif = (await listPamong()).filter((p) => p.aktif).sort((a, b) => a.urut - b.urut);
      const kades = aktif.find((p) => /kepala desa|kades|lurah/i.test(p.jabatan));
      const sekdes = aktif.find((p) => /sekretaris|sekdes/i.test(p.jabatan));
      pejabat = [sekdes, kades].filter((p): p is Pamong => !!p);
      if (!pejabat.length) pejabat = aktif.slice(0, 2).reverse();
    } catch {
      /* hak surat tidak ada: cetak tanpa nama */
    }
  });
</script>

<div class="mt-8 hidden justify-between gap-8 break-inside-avoid text-sm print:flex">
  {#each pejabat as p, i (p.id)}
    <div class="min-w-48 text-center">
      <div>{i === pejabat.length - 1 ? [desa, fmtTanggal(today())].filter(Boolean).join(', ') : ' '}</div>
      <div>{p.jabatan}</div>
      <div class="h-20"></div>
      <div class="font-semibold underline">{p.nama}</div>
      {#if p.nip}<div class="text-xs">{$t('bumindes.nip')} {p.nip}</div>{/if}
    </div>
  {/each}
</div>
