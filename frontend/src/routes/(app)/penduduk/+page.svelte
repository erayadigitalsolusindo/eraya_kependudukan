<script lang="ts">
  import { onMount } from 'svelte';
  import { listPenduduk } from '$features/penduduk/api';
  import type { Penduduk, StatusDasar } from '$features/penduduk/types';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { fmtTanggal, umur } from '$lib/utils/date';
  import { t, tr, type MessageKey } from '$lib/i18n';

  const STATUSES: (StatusDasar | 'semua')[] = ['hidup', 'mati', 'pindah', 'hilang', 'pergi', 'semua'];
  const BADGE: Record<string, string> = {
    hidup: 'bg-green-100 text-green-800',
    mati: 'bg-gray-200 text-gray-800',
    pindah: 'bg-orange-100 text-orange-800',
    hilang: 'bg-red-100 text-red-800',
    pergi: 'bg-yellow-100 text-yellow-800',
    tidak_valid: 'bg-gray-100 text-gray-500'
  };

  let rows = $state<Penduduk[]>([]);
  let total = $state(0);
  let size = $state(20);
  let pageNo = $state(1);
  let cari = $state('');
  let status = $state<StatusDasar | 'semua'>('hidup');
  let jk = $state<'L' | 'P' | ''>('');
  let error = $state('');

  const statusOptions = $derived(STATUSES.map((s) => ({ value: s, label: s === 'semua' ? $t('penduduk.status_all') : $t(`status.${s}` as MessageKey) })));
  const jkOptions = $derived([{ value: 'L', label: $t('sex.L') }, { value: 'P', label: $t('sex.P') }]);
  function usia(tgl: string): string {
    const u = umur(tgl);
    if (!u) return '—';
    return u.y > 0 ? $t('age.y', { n: u.y }) : u.m > 0 ? $t('age.m', { n: u.m }) : $t('age.d', { n: u.d });
  }

  async function muat() {
    try {
      const r = await listPenduduk({ page: pageNo, cari, status, jk });
      rows = r.data;
      total = r.total;
      size = r.size;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(muat);

  function cariData(e: SubmitEvent) {
    e.preventDefault();
    pageNo = 1;
    muat();
  }
</script>

<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('penduduk.title')}</h3>
    <a class="btn-default ml-auto" href="/penduduk/impor"><i class="fas fa-file-import"></i> {$t('impor.open')}</a>
    <a class="btn-primary ml-2" href="/penduduk/baru"><i class="fas fa-plus"></i> {$t('common.add')}</a>
  </div>
  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}
    <form class="mb-4 flex flex-wrap items-end gap-2" onsubmit={cariData}>
      <input class="input !w-64" placeholder={$t('penduduk.search_ph')} bind:value={cari} />
      <div class="w-44"><Select options={statusOptions} required bind:value={status} aria-label={$t('penduduk.f.status_tinggal')} /></div>
      <div class="w-40"><Select options={jkOptions} placeholder={$t('common.all')} bind:value={jk} aria-label={$t('penduduk.sex')} /></div>
      <button class="btn-default">{$t('common.search')}</button>
    </form>

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2 w-12">{$t('penduduk.no')}</th><th class="border-b p-2">{$t('penduduk.nik')}</th><th class="border-b p-2">{$t('penduduk.name')}</th><th class="border-b p-2">{$t('sex.short')}</th>
            <th class="border-b p-2">{$t('penduduk.dob')}</th><th class="border-b p-2">{$t('penduduk.age')}</th><th class="border-b p-2">{$t('penduduk.col_family')}</th><th class="border-b p-2">{$t('penduduk.address')}</th>
            <th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as p, i (p.id)}
            <tr class="hover:bg-gray-50">
              <td class="border-b p-2 text-gray-500">{(pageNo - 1) * size + i + 1}</td>
              <td class="border-b p-2"><a class="text-primary hover:underline" href="/penduduk/{p.id}">{p.nik}</a></td>
              <td class="border-b p-2">{p.nama} {#if p.status_dasar !== 'hidup'}<span class="ml-1 rounded px-1.5 text-xs {BADGE[p.status_dasar]}">{$t(`status.${p.status_dasar}` as MessageKey)}</span>{/if}</td>
              <td class="border-b p-2">{p.jenis_kelamin}</td><td class="border-b p-2">{fmtTanggal(p.tanggal_lahir)}</td><td class="border-b p-2">{usia(p.tanggal_lahir)}</td>
              <td class="border-b p-2">{p.no_kk || '—'}</td><td class="border-b p-2">{p.alamat}</td>
              <td class="border-b p-2 text-right"><a class="btn-default !py-0.5" href="/penduduk/{p.id}/ubah"><i class="fas fa-pen"></i> {$t('common.edit')}</a></td>
            </tr>
          {:else}
            <tr><td colspan="9" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  <Pagination page={pageNo} {total} {size} onchange={(p) => { pageNo = p; muat(); }} />
</div>
