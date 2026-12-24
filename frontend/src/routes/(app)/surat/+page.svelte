<script lang="ts">
  import { onMount } from 'svelte';
  import { listSurat } from '$features/surat/api';
  import SuratTabs from '$features/surat/components/SuratTabs.svelte';
  import type { ArsipRow, SuratStatus } from '$features/surat/types';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { level } from '$lib/stores/me';

  const STATUS_BADGE: Record<SuratStatus, string> = {
    konsep: 'bg-yellow-100 text-yellow-800',
    terbit: 'bg-green-100 text-green-800',
    batal: 'bg-gray-200 text-gray-700'
  };

  let rows = $state<ArsipRow[]>([]);
  let total = $state(0);
  let size = $state(20);
  let pageNo = $state(1);
  let cari = $state('');
  let status = $state<SuratStatus | ''>('');
  let tahun = $state<number | ''>('');
  let error = $state('');

  async function muat() {
    try {
      const r = await listSurat({ page: pageNo, cari, status, tahun });
      rows = r.data;
      total = r.total;
      size = r.size;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(muat);

  const statusOptions = $derived(['konsep', 'terbit', 'batal'].map((s) => ({ value: s, label: $t(`surat.status.${s}` as MessageKey) })));
</script>

<SuratTabs />
<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('surat.tab_archive')}</h3>
    {#if $level('surat') >= 2}<a class="btn-primary ml-auto" href="/surat/baru"><i class="fas fa-plus"></i> {$t('surat.new')}</a>{/if}
  </div>
  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}
    <form class="mb-4 flex flex-wrap gap-2" onsubmit={(e) => { e.preventDefault(); pageNo = 1; muat(); }}>
      <input class="input !w-64" placeholder={$t('surat.search_ph')} bind:value={cari} />
      <div class="w-40"><Select options={statusOptions} placeholder={$t('surat.status_all')} aria-label={$t('surat.col_status')} bind:value={status} /></div>
      <input class="input !w-28" type="number" min="2000" max="2100" placeholder={$t('surat.year')} bind:value={tahun} />
      <button class="btn-default">{$t('common.search')}</button>
    </form>

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('surat.col_number')}</th><th class="border-b p-2">{$t('surat.col_date')}</th><th class="border-b p-2">{$t('surat.col_template')}</th>
            <th class="border-b p-2">{$t('surat.col_applicant')}</th><th class="border-b p-2">{$t('surat.col_status')}</th><th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as r (r.id)}
            <tr class="hover:bg-gray-50">
              <td class="border-b p-2 whitespace-nowrap">{r.nomor_surat || '—'}</td>
              <td class="border-b p-2 whitespace-nowrap">{r.tanggal}</td>
              <td class="border-b p-2">{r.template}</td>
              <td class="border-b p-2">{r.pemohon_nama}<div class="text-xs text-gray-500">{r.pemohon_nik}</div></td>
              <td class="border-b p-2"><span class="rounded px-2 py-0.5 text-xs {STATUS_BADGE[r.status]}">{$t(`surat.status.${r.status}` as MessageKey)}</span></td>
              <td class="border-b p-2 text-right"><a class="btn-default !py-0.5" href="/surat/{r.id}"><i class="fas fa-eye"></i> {$t('common.detail')}</a></td>
            </tr>
          {:else}
            <tr><td colspan="6" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  <Pagination page={pageNo} {total} {size} onchange={(p) => { pageNo = p; muat(); }} />
</div>
