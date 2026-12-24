<script lang="ts">
  import type { KeluargaDetail } from '../types';
  import { onMount } from 'svelte';
  import { t, type MessageKey } from '$lib/i18n';
  import { muatRef, refText } from '$lib/pekerjaan';
  import { fmtTanggal } from '$lib/utils/date';

  let { kk }: { kk: KeluargaDetail } = $props();

  type Ref = 'agama' | 'pendidikan' | 'pekerjaan' | 'status_kawin' | 'golongan_darah' | 'warga_negara';
  onMount(muatRef);
  const ref = (g: Ref, c: number) => (c ? $refText(g, c) : '-');
  const shdk = (c: number) => (c ? $t(`shdk.${c}` as MessageKey) : '-');
  const kepala = $derived(kk.anggota.find((a) => a.id === kk.kepala_penduduk_id));
  const tglKawinCerai = (a: KeluargaDetail['anggota'][number]) =>
    [a.tanggal_perkawinan, a.tanggal_perceraian].filter(Boolean).map((d) => fmtTanggal(d)).join(' / ') || '-';
</script>

<div class="kk-print rounded border border-gray-300 bg-white p-4 text-[13px]">
  <div class="mb-3 text-center">
    <div class="text-lg font-bold tracking-wide">{$t('kk.title')}</div>
    <div class="font-semibold">{$t('kk.no')} {kk.no_kk}</div>
  </div>

  <div class="mb-4 grid gap-x-8 gap-y-0.5 md:grid-cols-2">
    <table class="kk-meta">
      <tbody>
        <tr><td>{$t('kk.head_name')}</td><td>: {kepala?.nama ?? '-'}</td></tr>
        <tr><td>{$t('kk.address')}</td><td>: {kk.alamat || '-'}</td></tr>
        <tr><td>{$t('kk.rt_rw')}</td><td>: {kk.kop.rt || '-'} / {kk.kop.rw || '-'}</td></tr>
        <tr><td>{$t('kk.dusun')}</td><td>: {kk.kop.dusun || '-'}</td></tr>
      </tbody>
    </table>
    <table class="kk-meta">
      <tbody>
        <tr><td>{$t('kk.village')}</td><td>: {kk.kop.desa || '-'}</td></tr>
        <tr><td>{$t('kk.district')}</td><td>: {kk.kop.kecamatan || '-'}</td></tr>
        <tr><td>{$t('kk.regency')}</td><td>: {kk.kop.kabupaten || '-'}</td></tr>
        <tr><td>{$t('kk.province')}</td><td>: {kk.kop.provinsi || '-'}</td></tr>
      </tbody>
    </table>
  </div>

  <div class="overflow-x-auto">
    <table class="kk-table mb-4 w-full">
      <thead>
        <tr>
          <th>{$t('kk.col_no')}</th><th>{$t('kk.col_name')}</th><th>{$t('kk.col_nik')}</th><th>{$t('kk.col_sex')}</th><th>{$t('kk.col_pob')}</th>
          <th>{$t('kk.col_dob')}</th><th>{$t('kk.col_religion')}</th><th>{$t('kk.col_education')}</th><th>{$t('kk.col_job')}</th><th>{$t('kk.col_blood')}</th>
        </tr>
        <tr class="kk-idx">{#each Array(10) as _, i (i)}<th>{i + 1}</th>{/each}</tr>
      </thead>
      <tbody>
        {#each kk.anggota as a, i (a.id)}
          <tr>
            <td class="text-center">{i + 1}</td><td>{a.nama}</td><td>{a.nik}</td>
            <td>{a.jenis_kelamin === 'L' ? $t('kk.male') : $t('kk.female')}</td><td>{a.tempat_lahir || '-'}</td><td>{fmtTanggal(a.tanggal_lahir)}</td>
            <td>{ref('agama', a.agama)}</td><td>{ref('pendidikan', a.pendidikan)}</td><td>{ref('pekerjaan', a.pekerjaan)}</td><td class="text-center">{ref('golongan_darah', a.golongan_darah)}</td>
          </tr>
        {/each}
      </tbody>
    </table>

    <table class="kk-table w-full">
      <thead>
        <tr>
          <th>{$t('kk.col_no')}</th><th>{$t('kk.col_marital')}</th><th>{$t('kk.col_marriage_date')}</th><th>{$t('kk.col_relation')}</th><th>{$t('kk.col_citizen')}</th>
          <th>{$t('kk.col_passport')}</th><th>{$t('kk.col_kitas')}</th><th>{$t('kk.col_father')}</th><th>{$t('kk.col_mother')}</th>
        </tr>
        <tr class="kk-idx">{#each Array(9) as _, i (i)}<th>{i + 1}</th>{/each}</tr>
      </thead>
      <tbody>
        {#each kk.anggota as a, i (a.id)}
          <tr>
            <td class="text-center">{i + 1}</td><td>{ref('status_kawin', a.status_kawin)}</td><td>{tglKawinCerai(a)}</td><td>{shdk(a.hubungan_keluarga)}</td>
            <td>{ref('warga_negara', a.warga_negara)}</td><td>{a.no_paspor || '-'}</td><td>{a.no_kitas || '-'}</td><td>{a.nama_ayah || '-'}</td><td>{a.nama_ibu || '-'}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>

  <div class="mt-6 grid grid-cols-2 gap-8 text-center">
    <div>
      <div>{$t('kk.head_sign')}</div>
      <div class="h-16"></div>
      <div class="font-semibold underline">{kepala?.nama ?? ''}</div>
    </div>
    <div>
      <div>{kk.kop.desa}{#if kk.tgl_cetak_kk}, {$t('kk.issued')} {fmtTanggal(kk.tgl_cetak_kk)}{/if}</div>
      <div>{$t('kk.officer_sign')}</div>
      <div class="h-12"></div>
      <div>(...........................)</div>
    </div>
  </div>
</div>

<style>
  .kk-meta td { padding: 1px 6px 1px 0; vertical-align: top; }
  .kk-meta td:first-child { white-space: nowrap; width: 9.5rem; }
  .kk-table { border-collapse: collapse; }
  .kk-table th, .kk-table td { border: 1px solid #6b7280; padding: 3px 6px; }
  .kk-table thead th { background: #f3f4f6; text-align: center; font-weight: 600; }
  .kk-idx th { font-size: 11px; font-weight: 400; }
  @media print {
    :global(body *) { visibility: hidden; }
    .kk-print, .kk-print :global(*) { visibility: visible; }
    .kk-print { position: absolute; left: 0; top: 0; width: 100%; border: 0; }
  }
  @page { size: A4 landscape; margin: 10mm; }
</style>
