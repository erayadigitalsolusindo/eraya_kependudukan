<script lang="ts">
  import { page } from '$app/state';
  import { t, type MessageKey } from '$lib/i18n';

  const TABS: { href: string; key: MessageKey; match: (p: string) => boolean }[] = [
    { href: '/surat', key: 'surat.tab_archive', match: (p) => p === '/surat' || /^\/surat\/(\d+|baru)/.test(p) },
    { href: '/surat/template', key: 'surat.tab_templates', match: (p) => p.startsWith('/surat/template') },
    { href: '/surat/pamong', key: 'surat.tab_officials', match: (p) => p.startsWith('/surat/pamong') },
    { href: '/surat/profil', key: 'surat.tab_profile', match: (p) => p.startsWith('/surat/profil') }
  ];
</script>

<nav class="mb-4 flex flex-wrap gap-1 border-b border-gray-200">
  {#each TABS as tab (tab.href)}
    <a
      href={tab.href}
      class="-mb-px border-b-2 px-4 py-2 text-sm {tab.match(page.url.pathname) ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-600 hover:text-gray-900'}"
    >{$t(tab.key)}</a>
  {/each}
</nav>
