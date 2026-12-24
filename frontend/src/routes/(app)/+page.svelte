<script lang="ts">
  import { onMount } from 'svelte';
  import { listAduan } from '$features/aduan/api';
  import type { AduanList } from '$features/aduan/types';
  import { getRingkasan as getKas } from '$features/kas/api';
  import type { Ringkasan as KasRingkasan } from '$features/kas/types';
  import { getRingkasan as getKualitas } from '$features/kualitas/api';
  import type { Ringkasan as KualitasRingkasan } from '$features/kualitas/types';
  import { getMutasiTahunan, getPiramida, getRingkasan } from '$features/laporan/api';
  import MovementChart from '$features/laporan/components/MovementChart.svelte';
  import PopulationPyramid from '$features/laporan/components/PopulationPyramid.svelte';
  import { total, type MutasiTahunan, type Piramida, type Ringkasan } from '$features/laporan/types';
  import { locale, t, type MessageKey } from '$lib/i18n';
  import { level, me } from '$lib/stores/me';
  import { rupiah } from '$lib/utils/rupiah';

  let ring = $state<Ringkasan | null>(null);
  let piramida = $state<Piramida | null>(null);
  let mutasi = $state<MutasiTahunan | null>(null);
  let kas = $state<KasRingkasan | null>(null);
  let aduan = $state<AduanList | null>(null);
  let kualitas = $state<KualitasRingkasan | null>(null);
  let gagal = $state(false);

  // Tiap bagian dimuat sendiri: pengguna tanpa hak pada suatu modul cukup tidak melihat kartunya.
  async function muat<T>(slug: string, fn: () => Promise<T>, set: (v: T) => void) {
    if ($level(slug) < 1) return;
    try {
      set(await fn());
    } catch {
      gagal = true;
    }
  }

  onMount(() => {
    const tahun = new Date().getFullYear();
    muat('laporan', getRingkasan, (v) => (ring = v));
    muat('laporan', () => getPiramida(), (v) => (piramida = v));
    muat('laporan', () => getMutasiTahunan(tahun), (v) => (mutasi = v));
    muat('kas', () => getKas(), (v) => (kas = v));
    muat('aduan', () => listAduan({ page: 1 }), (v) => (aduan = v));
    muat('kualitas', () => getKualitas(), (v) => (kualitas = v));
  });

  const jam = new Date().getHours();
  const sapaan: MessageKey = jam < 11 ? 'dashboard.greet.pagi' : jam < 15 ? 'dashboard.greet.siang' : jam < 18 ? 'dashboard.greet.sore' : 'dashboard.greet.malam';
  const tanggal = $derived(new Date().toLocaleDateString($locale, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }));
  const fmt = (n: number) => new Intl.NumberFormat($locale).format(n);
  const namaDepan = $derived($me?.nama.split(' ')[0] ?? '');
  const namaDesa = $derived($me?.desa?.nama ?? '');

  const pend = $derived(ring ? total(ring.penduduk) : null);
  const persenL = $derived(ring && pend ? Math.round((ring.penduduk.L / pend) * 100) : 0);

  const tiles = $derived(
    ring
      ? [
          { label: $t('dashboard.families'), value: ring.keluarga, icon: 'fa-house-user', tone: 'from-emerald-500 to-teal-600' },
          { label: $t('dashboard.born', { tahun: ring.tahun }), value: total(ring.lahir), icon: 'fa-baby', tone: 'from-sky-500 to-blue-600' },
          { label: $t('dashboard.died', { tahun: ring.tahun }), value: total(ring.mati), icon: 'fa-dove', tone: 'from-slate-500 to-slate-700' },
          { label: $t('dashboard.moved_in', { tahun: ring.tahun }), value: total(ring.masuk), icon: 'fa-right-to-bracket', tone: 'from-amber-500 to-orange-600' },
          { label: $t('dashboard.moved_out', { tahun: ring.tahun }), value: total(ring.keluar), icon: 'fa-right-from-bracket', tone: 'from-rose-500 to-red-600' }
        ]
      : []
  );

  const pintasan = [
    { slug: 'penduduk', href: '/penduduk/baru', icon: 'fa-user-plus', label: 'dashboard.q.penduduk' },
    { slug: 'surat', href: '/surat/baru', icon: 'fa-file-signature', label: 'dashboard.q.surat' },
    { slug: 'mutasi', href: '/mutasi', icon: 'fa-right-left', label: 'dashboard.q.mutasi' },
    { slug: 'aduan', href: '/aduan', icon: 'fa-bullhorn', label: 'dashboard.q.aduan' },
    { slug: 'kas', href: '/kas', icon: 'fa-wallet', label: 'dashboard.q.kas' },
    { slug: 'laporan', href: '/laporan', icon: 'fa-chart-pie', label: 'dashboard.q.laporan' }
  ] as const satisfies readonly { slug: string; href: string; icon: string; label: MessageKey }[];
  const pintasanAktif = $derived(pintasan.filter((p) => $level(p.slug) >= 1));

  const aduanBuka = $derived(aduan ? Object.entries(aduan.per_status).reduce((a, [s, n]) => (s === 'selesai' || s === 'ditolak' ? a : a + (n ?? 0)), 0) : 0);
  const kualitasErr = $derived((kualitas?.data ?? []).filter((r) => r.tingkat === 'error').reduce((a, r) => a + r.jumlah, 0));
  const kualitasWarn = $derived((kualitas?.data ?? []).filter((r) => r.tingkat === 'warn').reduce((a, r) => a + r.jumlah, 0));
</script>

<!-- Hero -->
<section class="relative mb-5 overflow-hidden rounded-xl bg-gradient-to-br from-blue-700 via-blue-600 to-cyan-500 text-white shadow-md">
  <div class="pointer-events-none absolute -right-10 -top-16 h-56 w-56 rounded-full bg-white/10"></div>
  <div class="pointer-events-none absolute -bottom-20 right-24 h-48 w-48 rounded-full bg-white/10"></div>
  <div class="relative grid gap-6 p-6 md:grid-cols-[1fr_auto] md:items-center md:p-8">
    <div>
      <p class="text-sm text-blue-100"><i class="far fa-calendar mr-1"></i>{tanggal}</p>
      <h1 class="mt-1 text-2xl font-semibold md:text-3xl">{$t(sapaan)}{namaDepan ? `, ${namaDepan}` : ''}!</h1>
      {#if namaDesa}<p class="mt-1 text-blue-50">{$t('dashboard.subtitle', { desa: namaDesa })}</p>{/if}
      {#if ring && pend != null && ring.tanpa_keluarga > 0}
        <p class="mt-3 inline-flex items-center gap-2 rounded-full bg-white/15 px-3 py-1 text-xs">
          <i class="fas fa-circle-info"></i>{$t('dashboard.no_family', { n: fmt(ring.tanpa_keluarga) })}
        </p>
      {/if}
    </div>
    {#if ring && pend != null}
      <div class="rounded-lg bg-white/15 p-4 backdrop-blur md:min-w-[17rem]">
        <div class="flex items-end justify-between">
          <div>
            <div class="text-xs uppercase tracking-wide text-blue-100">{$t('dashboard.alive')}</div>
            <div class="text-4xl font-bold leading-tight">{fmt(pend)}</div>
          </div>
          <i class="fas fa-users text-4xl text-white/40"></i>
        </div>
        <div class="mt-3 flex h-2 overflow-hidden rounded-full bg-white/25" role="img" aria-label="{persenL}% / {100 - persenL}%">
          <div class="bg-white" style="width:{persenL}%"></div>
        </div>
        <div class="mt-1.5 flex justify-between text-xs text-blue-50">
          <span><i class="fas fa-mars mr-1"></i>{$t('dashboard.male')} {fmt(ring.penduduk.L)}</span>
          <span><i class="fas fa-venus mr-1"></i>{$t('dashboard.female')} {fmt(ring.penduduk.P)}</span>
        </div>
      </div>
    {:else if $level('laporan') >= 1}
      <div class="h-28 animate-pulse rounded-lg bg-white/15 md:w-[17rem]"></div>
    {/if}
  </div>
</section>

{#if gagal}<div class="alert-danger">{$t('dashboard.load_failed')}</div>{/if}

<!-- Pintasan -->
{#if pintasanAktif.length}
  <section class="mb-5" aria-label={$t('dashboard.quick')}>
    <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
      {#each pintasanAktif as p (p.href)}
        <a href={p.href} class="group card flex flex-col items-center gap-2 px-3 py-4 text-center text-sm font-medium text-gray-700 transition hover:-translate-y-0.5 hover:border-primary hover:shadow-md">
          <span class="flex h-11 w-11 items-center justify-center rounded-full bg-blue-50 text-lg text-primary transition group-hover:bg-primary group-hover:text-white"><i class="fas {p.icon}"></i></span>
          {$t(p.label)}
        </a>
      {/each}
    </div>
  </section>
{/if}

<!-- Angka utama -->
{#if tiles.length}
  <section class="mb-5 grid grid-cols-2 gap-3 lg:grid-cols-5">
    {#each tiles as k (k.label)}
      <div class="relative overflow-hidden rounded-lg bg-gradient-to-br {k.tone} p-4 text-white shadow-sm">
        <i class="fas {k.icon} absolute -bottom-2 right-2 text-5xl text-white/20"></i>
        <div class="text-2xl font-bold">{fmt(k.value)}</div>
        <div class="text-xs text-white/90">{k.label}</div>
      </div>
    {/each}
  </section>
{/if}

<!-- Grafik -->
{#if piramida || mutasi}
  <section class="mb-5 grid gap-4 lg:grid-cols-2">
    {#if piramida}
      <div class="card">
        <div class="card-header">
          <h2 class="font-semibold"><i class="fas fa-chart-bar mr-2 text-primary"></i>{$t('dashboard.pyramid')}</h2>
          <a href="/laporan/piramida" class="ml-auto text-xs text-primary hover:underline">{$t('dashboard.details')} →</a>
        </div>
        <div class="card-body"><PopulationPyramid groups={piramida.kelompok} /></div>
      </div>
    {/if}
    {#if mutasi}
      <div class="card">
        <div class="card-header">
          <h2 class="font-semibold"><i class="fas fa-chart-line mr-2 text-primary"></i>{$t('dashboard.movement', { tahun: mutasi.tahun })}</h2>
          <a href="/laporan/mutasi" class="ml-auto text-xs text-primary hover:underline">{$t('dashboard.details')} →</a>
        </div>
        <div class="card-body"><MovementChart bulan={mutasi.bulan} /></div>
      </div>
    {/if}
  </section>
{/if}

<!-- Layanan -->
{#if kas || aduan || kualitas}
  <section class="grid gap-4 lg:grid-cols-3">
    {#if kas}
      <a href="/kas" class="card block p-4 transition hover:shadow-md">
        <div class="flex items-center gap-2 font-semibold"><i class="fas fa-wallet text-emerald-600"></i>{$t('dashboard.kas')}</div>
        <div class="mt-3 text-xs text-gray-500">{$t('dashboard.kas_balance')}</div>
        <div class="text-2xl font-bold">{rupiah(kas.saldo)}</div>
        <div class="mt-3 grid grid-cols-2 gap-2 text-sm">
          <div class="rounded bg-green-50 px-2 py-1.5 text-green-800"><i class="fas fa-arrow-down mr-1"></i>{rupiah(kas.bulan_ini.masuk)}<div class="text-[11px] text-green-700/80">{$t('dashboard.kas_in')}</div></div>
          <div class="rounded bg-red-50 px-2 py-1.5 text-red-800"><i class="fas fa-arrow-up mr-1"></i>{rupiah(kas.bulan_ini.keluar)}<div class="text-[11px] text-red-700/80">{$t('dashboard.kas_out')}</div></div>
        </div>
        {#if kas.jumlah_tunggakan > 0}<p class="mt-3 text-xs text-amber-700"><i class="fas fa-triangle-exclamation mr-1"></i>{$t('dashboard.kas_arrears', { n: fmt(kas.jumlah_tunggakan) })}</p>{/if}
      </a>
    {/if}
    {#if aduan}
      <a href="/aduan" class="card block p-4 transition hover:shadow-md">
        <div class="flex items-center gap-2 font-semibold"><i class="fas fa-bullhorn text-orange-500"></i>{$t('dashboard.aduan')}</div>
        {#if aduanBuka > 0}
          <div class="mt-3 text-2xl font-bold">{$t('dashboard.aduan_open', { n: fmt(aduanBuka) })}</div>
          <div class="mt-3 flex flex-wrap gap-1.5">
            {#each Object.entries(aduan.per_status).filter(([s, n]) => n && s !== 'selesai' && s !== 'ditolak') as [s, n] (s)}
              <span class="rounded-full bg-orange-50 px-2.5 py-0.5 text-xs text-orange-800">{$t(`aduan.status.${s}` as MessageKey)} · {n}</span>
            {/each}
          </div>
        {:else}
          <p class="mt-3 text-sm text-gray-500"><i class="fas fa-circle-check mr-1 text-green-600"></i>{$t('dashboard.aduan_none')}</p>
        {/if}
      </a>
    {/if}
    {#if kualitas}
      <a href="/kualitas" class="card block p-4 transition hover:shadow-md">
        <div class="flex items-center gap-2 font-semibold"><i class="fas fa-clipboard-check text-violet-600"></i>{$t('dashboard.quality')}</div>
        {#if kualitasErr + kualitasWarn === 0}
          <p class="mt-3 text-sm text-gray-500"><i class="fas fa-circle-check mr-1 text-green-600"></i>{$t('dashboard.quality_ok')}</p>
        {:else}
          <ul class="mt-3 space-y-2 text-sm">
            {#if kualitasErr}<li class="rounded bg-red-50 px-2 py-1.5 text-red-800"><i class="fas fa-circle-xmark mr-1"></i>{$t('dashboard.quality_err', { n: fmt(kualitasErr) })}</li>{/if}
            {#if kualitasWarn}<li class="rounded bg-yellow-50 px-2 py-1.5 text-yellow-800"><i class="fas fa-triangle-exclamation mr-1"></i>{$t('dashboard.quality_warn', { n: fmt(kualitasWarn) })}</li>{/if}
          </ul>
        {/if}
      </a>
    {/if}
  </section>
{/if}
