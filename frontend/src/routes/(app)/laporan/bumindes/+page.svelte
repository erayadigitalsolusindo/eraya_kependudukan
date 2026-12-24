<script lang="ts">
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { BUKU, type BukuKey } from '$features/laporan/bumindes';
  import BukuInduk from '$features/laporan/components/bumindes/BukuInduk.svelte';
  import BukuKtpKk from '$features/laporan/components/bumindes/BukuKtpKk.svelte';
  import BukuMutasi from '$features/laporan/components/bumindes/BukuMutasi.svelte';
  import BukuSementara from '$features/laporan/components/bumindes/BukuSementara.svelte';
  import BukuRekap from '$features/laporan/components/bumindes/BukuRekap.svelte';
  import LaporanTabs from '$features/laporan/components/LaporanTabs.svelte';
  import { t, type MessageKey } from '$lib/i18n';

  const ICON: Record<BukuKey, string> = { induk: 'fa-book', mutasi: 'fa-exchange-alt', rekap: 'fa-calculator', sementara: 'fa-suitcase', ktp: 'fa-id-card' };
  const buku = $derived<BukuKey>(BUKU.find((b) => b === page.url.searchParams.get('buku')) ?? 'induk');
  const pilih = (b: BukuKey) => goto(`?buku=${b}`, { replaceState: true, keepFocus: true });
</script>

<div class="no-print">
  <LaporanTabs />
  <h1 class="mb-1 text-xl font-semibold">{$t('bumindes.title')}</h1>
  <p class="mb-3 text-sm text-gray-500">{$t('bumindes.subtitle')}</p>
  <nav class="mb-4 flex flex-wrap gap-2">
    {#each BUKU as b}
      <button class="btn {buku === b ? 'bg-primary border-primary text-white' : 'bg-white text-gray-700 border-gray-300 hover:bg-gray-100'}" onclick={() => pilih(b)}>
        <i class="fas {ICON[b]}"></i> {$t(`bumindes.tab.${b}` as MessageKey)}
      </button>
    {/each}
  </nav>
</div>

{#key buku}
  {#if buku === 'induk'}<BukuInduk />
  {:else if buku === 'mutasi'}<BukuMutasi />
  {:else if buku === 'rekap'}<BukuRekap />
  {:else if buku === 'sementara'}<BukuSementara />
  {:else}<BukuKtpKk />{/if}
{/key}
