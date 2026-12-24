<script lang="ts">
  import { page } from '$app/state';
  import { t, type MessageKey } from '$lib/i18n';

  const TABS: { href: string; key: MessageKey }[] = [
    { href: '/laporan', key: 'laporan.tab_stats' },
    { href: '/laporan/mutasi', key: 'laporan.tab_movement' },
    { href: '/laporan/piramida', key: 'laporan.tab_pyramid' },
    { href: '/laporan/wilayah', key: 'laporan.tab_area' },
    { href: '/laporan/bantuan', key: 'laporan.tab_aid' },
    { href: '/laporan/bumindes', key: 'laporan.tab_bumindes' }
  ];
</script>

<nav class="mb-4 flex flex-wrap gap-1 border-b border-gray-200">
  {#each TABS as tab (tab.href)}
    <a
      href={tab.href}
      class="-mb-px border-b-2 px-4 py-2 text-sm {page.url.pathname === tab.href ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-600 hover:text-gray-900'}"
    >{$t(tab.key)}</a>
  {/each}
</nav>
