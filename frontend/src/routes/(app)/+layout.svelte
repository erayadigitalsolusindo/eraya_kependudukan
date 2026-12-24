<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { api, logout } from '$lib/api/client';
  import { activeDesa } from '$lib/stores/desa';
  import { me as meStore } from '$lib/stores/me';
  import type { MessageKey } from '$lib/i18n';
  import { t } from '$lib/i18n';
  import type { Me } from '$lib/api/types';
  import LangSwitch from '$lib/components/LangSwitch.svelte';

  let { children }: { children: Snippet } = $props();
  let me = $state<Me | null>(null);
  // Desktop: sidebar terbuka; mobile (<768px): tertutup dan tampil sebagai laci di atas konten.
  let open = $state(false);
  const isMobile = () => typeof window !== 'undefined' && window.innerWidth < 768;

  // Tutup laci otomatis setelah berpindah halaman di mobile.
  $effect(() => {
    page.url.pathname;
    if (isMobile()) open = false;
  });

  onMount(async () => {
    open = !isMobile();
    try {
      me = await api<Me>('/me');
      meStore.set(me);
      // Admin platform: pastikan ada desa terpilih yang valid, lalu muat ulang profil agar konteks desa terisi.
      if (me.is_super && me.desas?.length && !me.desas.some((d) => d.id === $activeDesa)) {
        activeDesa.set(me.desas[0].id);
        me = await api<Me>('/me');
        meStore.set(me);
      }
    } catch {
      goto('/login');
    }
  });

  function gantiDesa(id: number) {
    activeDesa.set(id);
    window.location.reload(); // reset seluruh state halaman agar data desa lama tidak tersisa
  }

  async function keluar() {
    await logout();
    goto('/login');
  }

  // Label menu dari kamus berdasarkan slug modul; jatuh ke nama dari server bila belum ada terjemahannya.
  type Translate = (key: MessageKey) => string;
  // Pengelompokan menu; slug yang tak terdaftar masuk grup "Lainnya".
  const groups: { key: MessageKey; slugs: string[] }[] = [
    { key: 'nav.group.utama', slugs: ['beranda'] },
    { key: 'nav.group.kependudukan', slugs: ['penduduk', 'keluarga', 'rumah_tangga', 'mutasi', 'wilayah'] },
    { key: 'nav.group.layanan', slugs: ['surat', 'kas', 'bantuan', 'aduan', 'pekerjaan'] },
    { key: 'nav.group.data', slugs: ['laporan', 'kualitas', 'master', 'struktur'] },
    { key: 'nav.group.admin', slugs: ['desa', 'pengguna', 'audit'] }
  ];
  const grouped = $derived.by(() => {
    const menu = me?.menu ?? [];
    const known = new Set(groups.flatMap((g) => g.slugs));
    const out = groups
      .map((g) => ({ key: g.key, items: g.slugs.map((sl) => menu.find((m) => m.slug === sl)).filter((m) => !!m) }))
      .filter((g) => g.items.length);
    const rest = menu.filter((m) => !known.has(m.slug));
    if (rest.length) out.push({ key: 'nav.group.lainnya', items: rest });
    return out;
  });
  const aktif = (url: string) => (url === '/' ? page.url.pathname === '/' : page.url.pathname === url || page.url.pathname.startsWith(url + '/'));

  const label = (tt: Translate, slug: string, fallback: string): string => {
    const key = `menu.${slug}` as MessageKey;
    const s = tt(key);
    return s === key ? fallback : s;
  };
</script>

{#if me}
  <div class="min-h-screen">
    {#if open}
      <button class="print:hidden fixed inset-0 z-30 bg-black/50 md:hidden" onclick={() => (open = false)} aria-label={$t('nav.close')}></button>
    {/if}
    <aside class="print:hidden fixed inset-y-0 left-0 z-40 flex w-64 flex-col bg-sidebar text-gray-300 shadow-lg transition-transform {open ? '' : '-translate-x-full'}">
      <div class="flex items-center justify-between border-b border-gray-600 px-5 py-3.5">
        <a href="/" class="text-lg font-light text-white">{$t('app.name')}</a>
        <button class="px-1 text-gray-400 hover:text-white md:hidden" onclick={() => (open = false)} aria-label={$t('nav.close')}><i class="fas fa-times"></i></button>
      </div>
      <nav class="flex-1 overflow-y-auto p-2">
        {#each grouped as g (g.key)}
          <div class="mb-3">
            <div class="px-3 pb-1 pt-2 text-[11px] font-semibold uppercase tracking-wider text-gray-500">{$t(g.key)}</div>
            <ul class="space-y-0.5">
              {#each g.items as m (m.slug)}
                <li>
                  <a
                    href={m.url}
                    class="flex items-center gap-3 rounded px-3 py-2.5 text-sm hover:bg-sidebar-hover hover:text-white md:py-2
                      {aktif(m.url) ? 'bg-sidebar-active text-white' : ''}"
                  >
                    <i class="fas {m.ikon} w-5 text-center"></i>
                    <span>{label($t, m.slug, m.nama)}</span>
                  </a>
                </li>
              {/each}
            </ul>
          </div>
        {/each}
      </nav>
    </aside>

    <div class="flex min-h-screen flex-col transition-[margin] {open ? 'md:ml-64' : 'ml-0'} print:ml-0">
      <header class="print:hidden flex h-14 items-center border-b border-gray-200 bg-white px-4">
        <button class="px-2 text-gray-600" onclick={() => (open = !open)} aria-label={$t('common.menu')}><i class="fas fa-bars"></i></button>
        <div class="ml-auto flex min-w-0 items-center gap-2 text-sm sm:gap-4">
          {#if me.is_super && me.desas?.length}
            <label class="flex items-center gap-1 text-gray-600">
              <i class="fas fa-city"></i>
              <span class="sr-only">{$t('desa.selector')}</span>
              <select class="max-w-[8rem] rounded border border-gray-300 bg-white px-1 py-0.5 text-sm sm:max-w-none" value={$activeDesa} onchange={(e) => gantiDesa(Number(e.currentTarget.value))}>
                {#each me.desas as d (d.id)}<option value={d.id}>{d.nama}</option>{/each}
              </select>
            </label>
          {:else if me.desa}
            <span class="text-gray-600"><i class="fas fa-city"></i> {me.desa.nama}</span>
          {/if}
          <LangSwitch />
          <a href="/akun" class="text-gray-600 hover:text-primary" title={$t('akun.title')}><i class="fas fa-user-circle"></i><span class="hidden sm:inline"> {me.nama}</span></a>
          <button class="text-gray-600 hover:text-primary" onclick={keluar}><i class="fas fa-sign-out-alt"></i><span class="hidden sm:inline"> {$t('common.logout')}</span></button>
        </div>
      </header>
      <main class="flex-1 p-4 print:p-0">{@render children()}</main>
      <footer class="print:hidden mt-auto border-t border-gray-200 bg-white px-4 py-3 text-sm text-gray-500"><b>{$t('app.name')}</b> &middot; v0.1</footer>
    </div>
  </div>
{/if}
