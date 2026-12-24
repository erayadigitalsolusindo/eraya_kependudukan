<script lang="ts">
  import { onMount } from 'svelte';
  import { batalkanImpor, jalankanImpor, listImpor, pratinjauImpor, simpanBerkas, unduhEkspor, unduhTemplate } from '$features/impor/api';
  import { IMPOR_ERR_KODE, IMPOR_KOLOM, IMPOR_REF, type FormatBerkas, type HasilImpor, type ImporRow, type Pratinjau } from '$features/impor/types';
  import { getReferensi, type Referensi } from '$features/penduduk/api';
  import { SHDK_CODES } from '$features/keluarga/types';
  import Select from '$lib/components/Select.svelte';
  import { muatRef, refText } from '$lib/pekerjaan';
  import { level } from '$lib/stores/me';
  import { t, tr, type MessageKey } from '$lib/i18n';

  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const bolehUbah = $derived($level('penduduk') >= 2);
  const bolehBatal = $derived($level('penduduk') >= 3);

  let file = $state<File | null>(null);
  let lewati = $state(false);
  let buatWilayah = $state(true);
  let hasil = $state<Pratinjau | null>(null);
  let selesai = $state<HasilImpor | null>(null);
  let riwayat = $state<ImporRow[]>([]);
  let referensi = $state<Referensi>({});
  let error = $state('');
  let sibuk = $state(false);

  // ekspor
  let fmtEkspor = $state<FormatBerkas>('xlsx');
  let semuaStatus = $state(false);

  async function muatRiwayat() {
    try {
      riwayat = (await listImpor()).data;
    } catch (e) {
      error = msg(e);
    }
  }
  onMount(() => {
    muatRiwayat();
    muatRef();
    getReferensi().then((r) => (referensi = r)).catch(() => {});
  });

  function ubahBerkas(e: Event) {
    file = (e.currentTarget as HTMLInputElement).files?.[0] ?? null;
    hasil = null;
    selesai = null;
    error = '';
  }
  const resetHasil = () => {
    hasil = null;
    selesai = null;
  };

  async function periksa() {
    if (!file) return;
    sibuk = true;
    error = '';
    selesai = null;
    try {
      hasil = await pratinjauImpor(file, { lewati_error: lewati, buat_wilayah: buatWilayah });
    } catch (e) {
      hasil = null;
      error = msg(e);
    }
    sibuk = false;
  }

  const bisaImpor = $derived(!!hasil && hasil.akan_diimpor > 0 && (hasil.masalah_total === 0 || lewati));

  async function impor() {
    if (!file || !hasil) return;
    if (!confirm(tr('impor.confirm', { n: hasil.akan_diimpor }))) return;
    sibuk = true;
    error = '';
    try {
      selesai = await jalankanImpor(file, { lewati_error: lewati, buat_wilayah: buatWilayah });
      hasil = null;
      file = null;
      await muatRiwayat();
    } catch (e) {
      error = msg(e);
    }
    sibuk = false;
  }

  async function batal(r: ImporRow) {
    if (!confirm(tr('impor.cancel_confirm', { file: r.nama_file, n: r.penduduk }))) return;
    error = '';
    try {
      await batalkanImpor(r.id);
      await muatRiwayat();
    } catch (e) {
      error = msg(e);
    }
  }

  async function template(f: FormatBerkas) {
    try {
      simpanBerkas(await unduhTemplate(f), `template-impor-penduduk.${f}`);
    } catch (e) {
      error = msg(e);
    }
  }
  async function ekspor() {
    sibuk = true;
    try {
      simpanBerkas(await unduhEkspor(fmtEkspor, semuaStatus), `penduduk.${fmtEkspor}`);
    } catch (e) {
      error = msg(e);
    }
    sibuk = false;
  }

  const errLabel = (k: string) => ((IMPOR_ERR_KODE as readonly string[]).includes(k) ? $t(`impor.err.${k}` as MessageKey) : k);
  const waktu = (iso: string) => new Date(iso).toLocaleString();
  const formatOptions = $derived([
    { value: 'xlsx', label: 'Excel (.xlsx)' },
    { value: 'csv', label: 'CSV' }
  ]);
</script>

<a href="/penduduk" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if bolehUbah}
  <div class="card mb-4">
    <div class="card-header"><h3 class="text-lg font-medium">{$t('impor.title')}</h3></div>
    <div class="card-body space-y-4">
      <p class="text-sm text-gray-600">{$t('impor.hint')}</p>

      <div class="flex flex-wrap items-center gap-2">
        <span class="text-sm font-medium">{$t('impor.template')}:</span>
        <button class="btn-default" onclick={() => template('xlsx')}><i class="fas fa-file-excel"></i> Excel</button>
        <button class="btn-default" onclick={() => template('csv')}><i class="fas fa-file-csv"></i> CSV</button>
      </div>

      <details class="rounded border border-gray-200 p-3 text-sm">
        <summary class="cursor-pointer font-medium">{$t('impor.guide')}</summary>
        <div class="mt-3 overflow-x-auto">
          <table class="w-full border border-gray-200 text-sm">
            <thead class="bg-gray-50 text-left"><tr><th class="border-b p-2">{$t('impor.col')}</th><th class="border-b p-2">{$t('impor.required')}</th><th class="border-b p-2">{$t('impor.format')}</th></tr></thead>
            <tbody>
              {#each IMPOR_KOLOM as k (k.nama)}
                <tr>
                  <td class="border-b p-2 font-mono text-xs">{k.nama}</td>
                  <td class="border-b p-2">{k.wajib ? $t('impor.yes') : ''}</td>
                  <td class="border-b p-2 text-gray-600">{$t(`impor.col.${k.nama}` as MessageKey)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        <h4 class="mb-1 mt-4 font-medium">{$t('impor.codes')}</h4>
        <div class="grid gap-3 md:grid-cols-3">
          <div>
            <div class="text-xs font-semibold uppercase text-gray-500">hubungan_keluarga</div>
            <ul class="text-xs">{#each SHDK_CODES as c (c)}<li><span class="font-mono">{c}</span> = {$t(`shdk.${c}` as MessageKey)}</li>{/each}</ul>
          </div>
          {#each IMPOR_REF as g (g)}
            <div>
              <div class="text-xs font-semibold uppercase text-gray-500">{g}</div>
              <ul class="max-h-40 overflow-y-auto text-xs">{#each referensi[g] ?? [] as c (c)}<li><span class="font-mono">{c}</span> = {$refText(g, c)}</li>{/each}</ul>
            </div>
          {/each}
        </div>
      </details>

      <div class="grid items-end gap-3 md:grid-cols-[1fr_auto]">
        <div>
          <label class="label" for="berkas">{$t('impor.file')}</label>
          <input id="berkas" type="file" class="input" accept=".xlsx,.csv,.txt" onchange={ubahBerkas} />
        </div>
        <button class="btn-primary" disabled={!file || sibuk} onclick={periksa}><i class="fas fa-search"></i> {$t('impor.check')}</button>
      </div>
      <div class="space-y-1 text-sm">
        <label class="flex items-start gap-2"><input type="checkbox" class="mt-1" bind:checked={buatWilayah} onchange={resetHasil} /> <span>{$t('impor.opt_area')}</span></label>
        <label class="flex items-start gap-2"><input type="checkbox" class="mt-1" bind:checked={lewati} onchange={resetHasil} /> <span>{$t('impor.opt_skip')}</span></label>
      </div>

      {#if selesai}
        <div class="alert-success">
          <i class="fas fa-check-circle"></i>
          {$t('impor.done', { p: selesai.penduduk, k: selesai.keluarga, w: selesai.wilayah })}{#if selesai.dilewati} {$t('impor.done_skipped', { n: selesai.dilewati })}{/if}
        </div>
      {/if}

      {#if hasil}
        <div class="rounded border border-gray-200 bg-gray-50 p-3">
          <div class="grid gap-2 text-sm sm:grid-cols-5">
            <div><div class="text-xs text-gray-500">{$t('impor.sum_rows')}</div><div class="text-lg font-semibold">{hasil.total}</div></div>
            <div><div class="text-xs text-gray-500">{$t('impor.sum_ok')}</div><div class="text-lg font-semibold text-green-700">{hasil.akan_diimpor}</div></div>
            <div><div class="text-xs text-gray-500">{$t('impor.sum_skipped')}</div><div class="text-lg font-semibold {hasil.dilewati ? 'text-red-700' : ''}">{hasil.dilewati}</div></div>
            <div><div class="text-xs text-gray-500">{$t('impor.sum_families')}</div><div class="text-lg font-semibold">{hasil.keluarga}</div></div>
            <div><div class="text-xs text-gray-500">{$t('impor.sum_areas')}</div><div class="text-lg font-semibold">{hasil.wilayah_baru[0] + hasil.wilayah_baru[1] + hasil.wilayah_baru[2]}</div></div>
          </div>
          {#if hasil.ortu_luar_desa}
            <p class="mt-2 text-xs text-amber-700"><i class="fas fa-circle-info"></i> {$t('impor.parents_outside', { n: hasil.ortu_luar_desa })}</p>
          {/if}
          {#if hasil.kolom_diabaikan?.length}
            <p class="mt-2 text-xs text-gray-500">{$t('impor.ignored_cols', { cols: hasil.kolom_diabaikan.join(', ') })}</p>
          {/if}
        </div>

        {#if hasil.masalah_total > 0}
          <div>
            <h4 class="mb-1 font-medium text-red-700">{$t('impor.errors_title', { n: hasil.masalah_total })}</h4>
            <p class="mb-2 text-xs text-gray-500">{lewati ? $t('impor.errors_skip_note') : $t('impor.errors_strict_note')}</p>
            <div class="max-h-80 overflow-auto">
              <table class="w-full border border-gray-200 text-sm">
                <thead class="sticky top-0 bg-gray-50 text-left"><tr><th class="border-b p-2">{$t('impor.col_row')}</th><th class="border-b p-2">{$t('impor.col')}</th><th class="border-b p-2">{$t('impor.col_issue')}</th><th class="border-b p-2">{$t('impor.col_value')}</th></tr></thead>
                <tbody>
                  {#each hasil.masalah as m, i (i)}
                    <tr class="hover:bg-gray-50"><td class="border-b p-2">{m.baris}</td><td class="border-b p-2 font-mono text-xs">{m.kolom}</td><td class="border-b p-2">{errLabel(m.kode)}</td><td class="border-b p-2 text-gray-600">{m.nilai ?? ''}</td></tr>
                  {/each}
                </tbody>
              </table>
            </div>
            {#if hasil.masalah_total > hasil.masalah.length}
              <p class="mt-1 text-xs text-gray-500">{$t('impor.errors_shown', { shown: hasil.masalah.length, n: hasil.masalah_total })}</p>
            {/if}
          </div>
        {/if}

        <details class="text-sm">
          <summary class="cursor-pointer font-medium">{$t('impor.sample')}</summary>
          <div class="mt-2 overflow-x-auto">
            <table class="w-full border border-gray-200 text-xs">
              <thead class="bg-gray-50 text-left"><tr><th class="border-b p-1.5">{$t('impor.col_row')}</th><th class="border-b p-1.5">nik</th><th class="border-b p-1.5">nama</th><th class="border-b p-1.5">tanggal_lahir</th><th class="border-b p-1.5">no_kk</th><th class="border-b p-1.5"></th></tr></thead>
              <tbody>
                {#each hasil.contoh as c (c.baris)}
                  <tr><td class="border-b p-1.5">{c.baris}</td><td class="border-b p-1.5">{c.data.nik}</td><td class="border-b p-1.5">{c.data.nama}</td><td class="border-b p-1.5">{c.data.tanggal_lahir}</td><td class="border-b p-1.5">{c.data.no_kk ?? ''}</td><td class="border-b p-1.5">{c.ok ? '✔' : '✖'}</td></tr>
                {/each}
              </tbody>
            </table>
          </div>
        </details>

        <div class="flex items-center gap-3">
          <button class="btn-primary" disabled={!bisaImpor || sibuk} onclick={impor}><i class="fas fa-file-import"></i> {$t('impor.run', { n: hasil.akan_diimpor })}</button>
          {#if !bisaImpor && hasil.masalah_total > 0 && !lewati}<span class="text-xs text-gray-500">{$t('impor.fix_first')}</span>{/if}
        </div>
      {/if}
    </div>
  </div>

  <div class="card mb-4">
    <div class="card-header"><h3 class="text-lg font-medium">{$t('ekspor.title')}</h3></div>
    <div class="card-body">
      <div class="flex flex-wrap items-end gap-3">
        <div class="w-44"><span class="label">{$t('ekspor.format')}</span><Select options={formatOptions} required bind:value={fmtEkspor} /></div>
        <label class="flex items-center gap-2 pb-2 text-sm"><input type="checkbox" bind:checked={semuaStatus} /> {$t('ekspor.all_status')}</label>
        <button class="btn-default" disabled={sibuk} onclick={ekspor}><i class="fas fa-file-export"></i> {$t('ekspor.download')}</button>
      </div>
      <p class="mt-2 text-xs text-gray-500"><i class="fas fa-shield-alt"></i> {$t('ekspor.note')}</p>
    </div>
  </div>
{/if}

<div class="card">
  <div class="card-header"><h3 class="text-lg font-medium">{$t('impor.history')}</h3></div>
  <div class="card-body">
    <p class="mb-2 text-xs text-gray-500">{$t('impor.history_note')}</p>
    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr><th class="border-b p-2">{$t('impor.col_time')}</th><th class="border-b p-2">{$t('impor.col_file')}</th><th class="border-b p-2">{$t('impor.col_by')}</th><th class="border-b p-2">{$t('impor.col_counts')}</th><th class="border-b p-2">{$t('impor.col_status')}</th><th class="border-b p-2"></th></tr>
        </thead>
        <tbody>
          {#each riwayat as r (r.id)}
            <tr class="hover:bg-gray-50">
              <td class="whitespace-nowrap border-b p-2">{waktu(r.waktu)}</td>
              <td class="border-b p-2">{r.nama_file}</td>
              <td class="border-b p-2">{r.oleh || '–'}</td>
              <td class="border-b p-2">{$t('impor.counts', { p: r.penduduk, k: r.keluarga, w: r.wilayah })}{#if r.dilewati} · {$t('impor.done_skipped', { n: r.dilewati })}{/if}</td>
              <td class="border-b p-2">
                <span class="rounded px-2 py-0.5 text-xs {r.status === 'selesai' ? 'bg-green-100 text-green-800' : 'bg-gray-200 text-gray-700'}">{$t(`impor.status.${r.status}` as MessageKey)}</span>
                {#if r.status === 'dibatalkan' && r.dibatalkan_at}<div class="text-xs text-gray-500">{waktu(r.dibatalkan_at)} · {r.dibatalkan_oleh}</div>{/if}
              </td>
              <td class="border-b p-2 text-right">
                {#if r.status === 'selesai' && bolehBatal}<button class="btn-default !py-0.5 text-red-600" onclick={() => batal(r)}><i class="fas fa-undo"></i> {$t('impor.cancel')}</button>{/if}
              </td>
            </tr>
          {:else}
            <tr><td colspan="6" class="p-4 text-center text-gray-500">{$t('impor.empty')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
</div>
