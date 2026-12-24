<script lang="ts">
  import { onMount } from 'svelte';
  import { Tween } from 'svelte/motion';
  import { cubicOut } from 'svelte/easing';
  import { fade, fly, slide } from 'svelte/transition';
  import { createWilayah, deleteWilayah, listWilayah, updateWilayah } from '$features/wilayah/api';
  import { buildTree, type Wilayah, type WilayahLevel, type WilayahNode } from '$features/wilayah/types';
  import { t, tr, type MessageKey } from '$lib/i18n';

  interface FormState {
    id?: number;
    parent_id: number | null;
    level: WilayahLevel;
    nama: string;
    label: string;
  }
  /** Simpul dengan jumlah keluarga/penduduk yang sudah digulung dari seluruh turunannya. */
  interface Rolled extends Omit<WilayahNode, 'anak'> {
    anak: Rolled[];
    kel: number;
    pend: number;
  }

  const lvl = (l: number): MessageKey => `wilayah.level.${l}` as MessageKey;
  const ICON: Record<number, string> = { 1: 'fa-map-marked-alt', 2: 'fa-layer-group', 3: 'fa-home' };
  const TONE: Record<number, { badge: string; icon: string; bar: string }> = {
    1: { badge: 'bg-indigo-50 text-indigo-700 ring-indigo-200', icon: 'bg-indigo-100 text-indigo-600', bar: 'bg-indigo-500' },
    2: { badge: 'bg-sky-50 text-sky-700 ring-sky-200', icon: 'bg-sky-100 text-sky-600', bar: 'bg-sky-500' },
    3: { badge: 'bg-emerald-50 text-emerald-700 ring-emerald-200', icon: 'bg-emerald-100 text-emerald-600', bar: 'bg-emerald-500' }
  };

  let semua = $state<Wilayah[]>([]);
  let loaded = $state(false);
  let error = $state('');
  let form = $state<FormState | null>(null);
  let cari = $state('');
  let tutup = $state(new Set<number>()); // id yang dilipat; default semua terbuka

  const roll = (n: WilayahNode): Rolled => {
    const anak = n.anak.map(roll);
    return {
      ...n,
      anak,
      kel: n.jumlah_keluarga + anak.reduce((s, a) => s + a.kel, 0),
      pend: n.jumlah_penduduk + anak.reduce((s, a) => s + a.pend, 0)
    };
  };
  const pohon = $derived(buildTree(semua).map(roll));
  const totalPend = $derived(pohon.reduce((s, d) => s + d.pend, 0));
  const totalKel = $derived(pohon.reduce((s, d) => s + d.kel, 0));
  const hitung = $derived([1, 2, 3].map((l) => semua.filter((w) => w.level === l).length));

  // Saat mencari, tampilkan simpul yang cocok beserta leluhurnya.
  const q = $derived(cari.trim().toLowerCase());
  const cocok = (n: Rolled): boolean => n.nama.toLowerCase().includes(q) || n.anak.some(cocok);

  async function muat() {
    try {
      semua = await listWilayah();
    } finally {
      loaded = true;
    }
  }
  onMount(muat);

  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  function lipat(id: number) {
    const s = new Set(tutup);
    if (!s.delete(id)) s.add(id);
    tutup = s;
  }
  const bukaSemua = () => (tutup = new Set());
  const tutupSemua = () => (tutup = new Set(semua.filter((w) => w.jumlah_anak > 0).map((w) => w.id)));

  function tambah(parent: Wilayah | null, level: WilayahLevel) {
    error = '';
    if (parent) {
      const s = new Set(tutup);
      s.delete(parent.id);
      tutup = s;
    }
    form = {
      parent_id: parent?.id ?? null,
      level,
      nama: '',
      label: parent ? tr('wilayah.new_child', { level: tr(lvl(level)), parent: parent.nama }) : tr('wilayah.new_root')
    };
  }
  function ubah(w: Wilayah) {
    error = '';
    form = { id: w.id, parent_id: w.parent_id, level: w.level, nama: w.nama, label: tr('wilayah.edit', { level: tr(lvl(w.level)) }) };
  }

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    if (!form) return;
    error = '';
    try {
      if (form.id) await updateWilayah(form.id, form.nama);
      else await createWilayah({ parent_id: form.parent_id, level: form.level, nama: form.nama });
      form = null;
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  async function hapus(w: Rolled) {
    if (!confirm(tr('wilayah.confirm_delete', { level: tr(lvl(w.level)), name: w.nama, kel: fmt(w.kel), pend: fmt(w.pend) }))) return;
    error = '';
    try {
      await deleteWilayah(w.id);
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  // Animasi hitung naik untuk kartu ringkasan.
  const tw = () => new Tween(0, { duration: 900, easing: cubicOut });
  const cDusun = tw(), cRw = tw(), cRt = tw(), cKel = tw(), cPend = tw();
  $effect(() => {
    cDusun.target = hitung[0];
    cRw.target = hitung[1];
    cRt.target = hitung[2];
    cKel.target = totalKel;
    cPend.target = totalPend;
  });
  const fmt = (n: number) => Math.round(n).toLocaleString('id-ID');

  const stats = $derived([
    { label: $t(lvl(1)), value: cDusun.current, icon: ICON[1], grad: 'from-indigo-500 to-indigo-700' },
    { label: $t(lvl(2)), value: cRw.current, icon: ICON[2], grad: 'from-sky-500 to-sky-700' },
    { label: $t(lvl(3)), value: cRt.current, icon: ICON[3], grad: 'from-emerald-500 to-emerald-700' },
    { label: $t('wilayah.families'), value: cKel.current, icon: 'fa-users', grad: 'from-amber-500 to-orange-600' },
    { label: $t('wilayah.residents'), value: cPend.current, icon: 'fa-user-friends', grad: 'from-rose-500 to-pink-600' }
  ]);
</script>

{#snippet node(w: Rolled, depth: number)}
  {#if !q || cocok(w)}
    {@const buka = !!q || !tutup.has(w.id)}
    {@const pct = totalPend ? (w.pend / totalPend) * 100 : 0}
    <li transition:slide={{ duration: 220 }}>
      <div
        class="group flex items-center gap-2 rounded-md border border-transparent px-1.5 py-1 transition hover:border-gray-200 hover:bg-gray-50 hover:shadow-sm"
        style="margin-left: {depth * 1.1}rem"
      >
        {#if w.anak.length}
          <button
            class="flex h-5 w-5 shrink-0 items-center justify-center rounded text-gray-400 transition hover:bg-gray-200 hover:text-gray-700"
            onclick={() => lipat(w.id)}
            aria-expanded={buka}
            aria-label={w.nama}
          >
            <i class="fas fa-chevron-right text-xs transition-transform duration-200 {buka ? 'rotate-90' : ''}"></i>
          </button>
        {:else}
          <span class="h-5 w-5 shrink-0"></span>
        {/if}

        <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded text-xs {TONE[w.level].icon}">
          <i class="fas {ICON[w.level]}"></i>
        </span>

        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="truncate font-medium text-gray-800">{w.nama}</span>
            <span class="rounded-full px-1.5 text-[11px] font-medium ring-1 ring-inset {TONE[w.level].badge}">{$t(lvl(w.level))}</span>
          </div>
          <div class="mt-0.5 flex items-center gap-2" title="{$t('wilayah.share')}: {pct.toFixed(1)}%">
            <div class="h-1 w-full max-w-[160px] overflow-hidden rounded-full bg-gray-100">
              <div class="h-full rounded-full transition-[width] duration-700 ease-out {TONE[w.level].bar}" style="width: {loaded ? pct : 0}%"></div>
            </div>
            <span class="text-xs tabular-nums text-gray-400">{pct.toFixed(0)}%</span>
          </div>
        </div>

        <div class="hidden w-16 text-right text-sm font-semibold tabular-nums text-gray-800 sm:block" title="{$t('wilayah.families')}">
          {fmt(w.kel)}
        </div>
        <div class="hidden w-16 text-right text-sm font-semibold tabular-nums text-gray-800 sm:block" title="{$t('wilayah.residents')}">
          {fmt(w.pend)}
        </div>

        <div class="flex shrink-0 items-center gap-1 opacity-60 transition group-hover:opacity-100">
          {#if w.level < 3}
            <button class="btn-default !px-1.5 !py-0.5 !text-xs" onclick={() => tambah(w, (w.level + 1) as WilayahLevel)} title={tr('wilayah.add_child', { level: tr(lvl(w.level + 1)) })}>
              <i class="fas fa-plus"></i> {$t(lvl(w.level + 1))}
            </button>
          {/if}
          <button class="btn-default !px-1.5 !py-0.5 !text-xs" onclick={() => ubah(w)} aria-label={$t('common.edit')}><i class="fas fa-pen"></i></button>
          <button class="btn-default !px-1.5 !py-0.5 !text-xs text-red-600 hover:!bg-red-50" onclick={() => hapus(w)} aria-label={$t('common.delete')}><i class="fas fa-trash"></i></button>
        </div>
      </div>

      {#if buka && w.anak.length}
        <ul class="relative space-y-0" transition:slide={{ duration: 220 }}>
          {#each w.anak as a (a.id)}{@render node(a, depth + 1)}{/each}
        </ul>
      {/if}
    </li>
  {/if}
{/snippet}

<div class="space-y-4">
  <div class="flex flex-wrap items-center gap-3" in:fade={{ duration: 300 }}>
    <div>
      <h3 class="text-xl font-semibold text-gray-800">{$t('wilayah.title')}</h3>
      <p class="text-sm text-gray-500">{$t('wilayah.subtitle')}</p>
    </div>
    <button class="btn-primary ml-auto" onclick={() => tambah(null, 1)}><i class="fas fa-plus"></i> {$t('wilayah.level.1')}</button>
  </div>

  <div class="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-5">
    {#each stats as s, i (s.icon + i)}
      <div
        class="relative overflow-hidden rounded-xl bg-gradient-to-br {s.grad} p-4 text-white shadow-md transition hover:-translate-y-0.5 hover:shadow-lg"
        in:fly={{ y: 16, duration: 450, delay: i * 80 }}
      >
        <i class="fas {s.icon} absolute -bottom-2 -right-2 text-6xl opacity-20"></i>
        <div class="text-2xl font-bold tabular-nums">{fmt(s.value)}</div>
        <div class="text-sm text-white/80">{s.label}</div>
      </div>
    {/each}
  </div>

  <div class="card overflow-hidden" in:fly={{ y: 20, duration: 500, delay: 300 }}>
    <div class="flex flex-wrap items-center gap-2 border-b border-gray-200 px-4 py-3">
      <div class="relative w-full max-w-xs">
        <i class="fas fa-search pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs text-gray-400"></i>
        <input class="input !pl-8" placeholder={$t('wilayah.search')} bind:value={cari} />
      </div>
      <div class="ml-auto flex gap-2">
        <button class="btn-default" onclick={bukaSemua}><i class="fas fa-expand-alt"></i> {$t('wilayah.expand_all')}</button>
        <button class="btn-default" onclick={tutupSemua}><i class="fas fa-compress-alt"></i> {$t('wilayah.collapse_all')}</button>
      </div>
    </div>

    <div class="card-body">
      {#if error}<div class="alert-danger">{error}</div>{/if}
      {#if form}
        <form
          class="mb-4 flex flex-wrap items-end gap-3 rounded-lg border border-indigo-200 bg-indigo-50/60 p-4"
          onsubmit={simpan}
          transition:slide={{ duration: 200 }}
        >
          <div class="w-full max-w-xs">
            <label class="label" for="wnama">{form.label}</label>
            <input id="wnama" class="input" bind:value={form.nama} required />
          </div>
          <button class="btn-success">{$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => (form = null)}>{$t('common.cancel')}</button>
        </form>
      {/if}

      {#if !loaded}
        <div class="space-y-2" aria-hidden="true">
          {#each [0, 1, 2, 3] as i (i)}<div class="h-14 animate-pulse rounded-lg bg-gray-100"></div>{/each}
        </div>
      {:else if pohon.length}
        <div class="hidden items-center gap-2 border-b border-gray-100 px-1.5 pb-1 text-[11px] font-medium uppercase tracking-wide text-gray-400 sm:flex">
          <span class="flex-1">{$t('wilayah.area')}</span>
          <span class="w-16 text-right">{$t('wilayah.families')}</span>
          <span class="w-16 text-right">{$t('wilayah.residents')}</span>
          <span class="w-[9.5rem]"></span>
        </div>
        <ul class="space-y-0">
          {#each pohon as d (d.id)}{@render node(d, 0)}{/each}
        </ul>
      {:else}
        <div class="flex flex-col items-center gap-2 py-10 text-gray-400" in:fade>
          <i class="fas fa-map-marked-alt text-4xl"></i>
          <p class="text-sm">{$t('wilayah.empty')}</p>
        </div>
      {/if}
    </div>
  </div>
</div>
