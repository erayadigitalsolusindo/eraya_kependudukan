<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { page } from '$app/state';
  import { getFoto, getPenduduk } from '$features/penduduk/api';
  import { getKtp, unduhKtp, type SisiKtp } from '$features/penduduk/ktp';
  import { getRiwayatPenduduk } from '$features/audit/api';
  import Riwayat from '$features/audit/components/Riwayat.svelte';
  import BantuanWarga from '$features/bantuan/components/BantuanWarga.svelte';
  import Lightbox from '$lib/components/Lightbox.svelte';
  import { SECTIONS, type FieldDef } from '$features/penduduk/fields';
  import { fieldErrorMessage } from '$features/penduduk/errors';
  import type { PendudukDetail } from '$features/penduduk/types';
  import MapPicker from '$lib/components/MapPicker.svelte';
  import { muatRef, refText } from '$lib/pekerjaan';
  import { level } from '$lib/stores/me';
  import { renderMarkdown } from '$lib/utils/markdown';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { fmtTanggal, umur } from '$lib/utils/date';

  const id = page.params.id ?? '';
  const BADGE: Record<string, string> = {
    hidup: 'bg-green-100 text-green-800',
    mati: 'bg-gray-200 text-gray-800',
    pindah: 'bg-orange-100 text-orange-800',
    hilang: 'bg-red-100 text-red-800',
    pergi: 'bg-yellow-100 text-yellow-800',
    tidak_valid: 'bg-gray-100 text-gray-500'
  };

  let detail = $state<PendudukDetail | null>(null);
  let foto = $state('');
  let ktpDepan = $state('');
  let ktpBelakang = $state('');
  let zoom = $state<number | null>(null);
  let error = $state('');
  let unduhGagal = $state('');
  let tab = $state<string>(SECTIONS[0].id);

  onMount(async () => {
    muatRef();
    try {
      detail = await getPenduduk(id);
      if (detail.ada_foto) foto = await getFoto(id).catch(() => '');
      if (detail.ada_ktp_depan) ktpDepan = await getKtp(id, 'depan').catch(() => '');
      if (detail.ada_ktp_belakang) ktpBelakang = await getKtp(id, 'belakang').catch(() => '');
    } catch (e) {
      error = fieldErrorMessage(e);
    }
  });
  onDestroy(() => [foto, ktpDepan, ktpBelakang].forEach((u) => u && URL.revokeObjectURL(u)));

  // Galeri lightbox: pas foto + KTP (urutan tetap; indeks dicari dari daftar yang ada).
  const galeri = $derived(
    [
      { key: 'foto', src: foto, alt: tr('penduduk.photo') },
      { key: 'depan', src: ktpDepan, alt: tr('ktp.front') },
      { key: 'belakang', src: ktpBelakang, alt: tr('ktp.back') }
    ].filter((g) => g.src)
  );
  const buka = (key: string) => (zoom = galeri.findIndex((g) => g.key === key));

  const bolehUnduh = $derived($level('penduduk') >= 3);
  async function unduh(sisi: SisiKtp) {
    unduhGagal = '';
    try {
      await unduhKtp(id, sisi);
    } catch (e) {
      unduhGagal = fieldErrorMessage(e);
    }
  }

  const usia = $derived(umur(detail?.tanggal_lahir as string | undefined));
  const current = $derived(SECTIONS.find((s) => s.id === tab) ?? SECTIONS[0]);

  /** Nilai isian sebagai teks tampil (kosong -> '—'). */
  function tampil(f: FieldDef, d: PendudukDetail): string {
    const v = d[f.name as string];
    if (f.type === 'rt') return d.wilayah ?? '—';
    if (f.type === 'parent' && f.parent) {
      const nama = d[f.parent.nama as string];
      return v || nama ? `${nama || ''}${v ? ` (${v})` : ''}`.trim() : '—';
    }
    if (f.type === 'bool') return v ? tr('common.yes') : tr('common.no');
    if (v === null || v === undefined || v === '') return '—';
    if (f.type === 'datetime') return fmtTanggal(String(v), d.waktu_lahir as string | null);
    if (f.type === 'date') return fmtTanggal(String(v));
    if (f.type === 'ref' && f.ref) return get(refText)(f.ref, Number(v));
    if (f.type === 'enum') return tr((f.options?.find((o) => o.value === v)?.label ?? '') as MessageKey) || String(v);
    if (f.type === 'currency') return 'Rp ' + new Intl.NumberFormat('id-ID').format(Number(v));
    return String(v);
  }
</script>

<a href="/penduduk" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>

{#if detail}
  <div class="card mb-4">
    <div class="card-body flex flex-wrap items-center gap-4">
      <div class="flex h-32 w-24 shrink-0 items-center justify-center overflow-hidden rounded border border-gray-200 bg-gray-50 text-gray-300">
        {#if foto}<button type="button" class="h-full w-full cursor-zoom-in" onclick={() => buka('foto')}><img src={foto} alt={$t('penduduk.photo')} class="h-full w-full object-cover" /></button>{:else}<i class="fas fa-user text-3xl"></i>{/if}
      </div>
      <div class="min-w-0 flex-1 space-y-1">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="text-xl font-semibold">{detail.nama}</h1>
          <span class="rounded px-2 py-0.5 text-xs {BADGE[detail.status_dasar]}">{$t(`status.${detail.status_dasar}` as MessageKey)}</span>
        </div>
        <div class="text-sm text-gray-600">NIK {detail.nik}{#if usia} · {$t('penduduk.age')} {$t('age.ymd', { y: usia.y, m: usia.m, d: usia.d })}{/if}</div>
        <div class="text-sm">
          {#if detail.keluarga_id}
            <a class="text-primary hover:underline" href="/keluarga/{detail.keluarga_id}"><i class="fas fa-users"></i> {$t('penduduk.view_family')} ({detail.no_kk})</a>
          {:else}
            <span class="text-gray-500">{$t('penduduk.no_family')}</span>
          {/if}
        </div>
        <div class="text-sm">
          <a class="text-primary hover:underline" href="/penduduk/{id}/silsilah"><i class="fas fa-sitemap"></i> {$t('silsilah.view')}</a>
        </div>
      </div>
      <a class="btn-primary" href="/penduduk/{id}/ubah"><i class="fas fa-pen"></i> {$t('common.edit')}</a>
    </div>
  </div>

  {#if ktpDepan || ktpBelakang}
    <div class="card mb-4">
      <div class="card-header"><h3 class="font-medium">{$t('ktp.title')}</h3><span class="ml-2 text-xs text-gray-500"><i class="fas fa-lock"></i> {$t('ktp.encrypted')}</span></div>
      <div class="card-body flex flex-wrap gap-4">
        {#each [['depan', ktpDepan, 'ktp.front'], ['belakang', ktpBelakang, 'ktp.back']] as [key, src, lbl] (key)}
          {#if src}
            <figure>
              <button type="button" class="block cursor-zoom-in overflow-hidden rounded border border-gray-200" onclick={() => buka(key)}>
                <img {src} alt={$t(lbl as MessageKey)} class="h-36 w-56 object-cover" />
              </button>
              <figcaption class="mt-1 flex items-center justify-between text-xs text-gray-500">
                {$t(lbl as MessageKey)}
                {#if bolehUnduh}<button type="button" class="text-primary hover:underline" onclick={() => unduh(key as SisiKtp)}><i class="fas fa-download"></i> {$t('ktp.download')}</button>{/if}
              </figcaption>
            </figure>
          {/if}
        {/each}
      </div>
      {#if unduhGagal}<div class="alert-danger mx-4 mb-4">{unduhGagal}</div>{/if}
    </div>
  {/if}
  <Lightbox images={galeri} bind:index={zoom} />

  <div class="card">
    <div class="flex gap-1 overflow-x-auto border-b border-gray-200 px-2 pt-2" role="tablist">
      {#each SECTIONS as s (s.id)}
        <button
          type="button"
          role="tab"
          aria-selected={tab === s.id}
          class="whitespace-nowrap rounded-t border-b-2 px-3 py-2 text-sm {tab === s.id ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-600 hover:text-gray-900'}"
          onclick={() => (tab = s.id)}
        >
          {$t(`penduduk.sec.${s.id}` as MessageKey)}
        </button>
      {/each}
    </div>
    <div role="tabpanel"><dl class="card-body grid gap-x-6 gap-y-3 md:grid-cols-3">
      {#each current.fields.filter((f) => !f.when || Number(detail?.[f.when.name as string]) === f.when.equals) as f (f.name)}
        {#if f.type === 'map'}
          <div class="md:col-span-3">
            <dt class="mb-1 text-xs font-medium uppercase tracking-wide text-gray-500">{$t(`penduduk.f.${f.name}` as MessageKey)}</dt>
            <dd><MapPicker readonly lat={(detail.latitude as number | null) ?? ''} lng={(detail.longitude as number | null) ?? ''} /></dd>
          </div>
        {:else}
        <div class={f.span === 3 ? 'md:col-span-3' : f.span === 2 ? 'md:col-span-2' : ''}>
          <dt class="text-xs font-medium uppercase tracking-wide text-gray-500">{$t(`penduduk.f.${f.name}` as MessageKey)}</dt>
          {#if f.name === 'keterangan' && detail.keterangan}
            <dd class="md-body mt-0.5">{@html renderMarkdown(String(detail.keterangan))}</dd>
          {:else}
            <dd class="mt-0.5 text-sm">{tampil(f, detail)}</dd>
          {/if}
        </div>
        {/if}
      {/each}
    </dl></div>
  </div>

  {#if $level('bantuan') >= 1}
    <div class="card mt-4">
      <div class="card-header"><h3 class="font-medium">{$t('bantuan.resident_card')}</h3></div>
      {#key detail.id}<BantuanWarga pendudukId={detail.id} />{/key}
    </div>
  {/if}

  <div class="card mt-4">
    <div class="card-header"><h3 class="font-medium">{$t('riwayat.title')}</h3></div>
    {#key detail.id}<Riwayat muat={() => getRiwayatPenduduk(detail!.id)} />{/key}
  </div>
{:else if error}
  <div class="alert-danger">{error}</div>
{/if}
