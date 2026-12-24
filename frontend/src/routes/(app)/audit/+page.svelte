<script lang="ts">
  import { onMount } from 'svelte';
  import { listAudit } from '$features/audit/api';
  import PerubahanData from '$features/audit/components/PerubahanData.svelte';
  import { AUDIT_ACTIONS, AUDIT_ENTITIES, type AuditFilter, type AuditRow } from '$features/audit/types';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';

  let rows = $state<AuditRow[]>([]);
  let total = $state(0);
  let size = $state(25);
  let f = $state<AuditFilter>({ page: 1, entitas: '', aksi: '', dari: '', sampai: '' });
  let error = $state('');

  async function muat() {
    try {
      const r = await listAudit(f);
      rows = r.data;
      total = r.total;
      size = r.size;
      error = '';
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }
  onMount(muat);

  function cari(e: SubmitEvent) {
    e.preventDefault();
    f.page = 1;
    muat();
  }

  const waktu = (iso: string) => new Date(iso).toLocaleString();
  const aksiLabel = (a: string) => ((AUDIT_ACTIONS as readonly string[]).includes(a) ? tr(`audit.action.${a}` as MessageKey) : a);
  const entitasOptions = $derived([{ value: '', label: $t('audit.all') }, ...AUDIT_ENTITIES.map((e) => ({ value: e, label: $t(`audit.entity.${e}` as MessageKey) }))]);
  const aksiOptions = $derived([{ value: '', label: $t('audit.all') }, ...AUDIT_ACTIONS.map((a) => ({ value: a, label: $t(`audit.action.${a}` as MessageKey) }))]);

  /** Tautan ke objek yang diubah (bila halamannya ada). */
  const tautan = (r: AuditRow) => (r.entitas === 'penduduk' ? `/penduduk/${r.entitas_id}` : r.entitas === 'keluarga' ? `/keluarga/${r.entitas_id}` : r.entitas === 'surat' ? `/surat/${r.entitas_id}` : '');
</script>

<div class="card">
  <div class="card-header"><h3 class="text-lg font-medium">{$t('audit.title')}</h3></div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-500">{$t('audit.hint')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}
    <form class="mb-4 grid items-end gap-3 md:grid-cols-[10rem_12rem_10rem_10rem_auto]" onsubmit={cari}>
      <div><span class="label">{$t('audit.col_entity')}</span><Select options={entitasOptions} bind:value={f.entitas} /></div>
      <div><span class="label">{$t('audit.col_action')}</span><Select options={aksiOptions} bind:value={f.aksi} /></div>
      <div><span class="label">{$t('audit.from')}</span><DatePicker bind:value={f.dari} /></div>
      <div><span class="label">{$t('audit.to')}</span><DatePicker bind:value={f.sampai} /></div>
      <button class="btn-primary"><i class="fas fa-search"></i> {$t('common.search')}</button>
    </form>

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('audit.col_time')}</th><th class="border-b p-2">{$t('audit.col_user')}</th><th class="border-b p-2">{$t('audit.col_action')}</th>
            <th class="border-b p-2">{$t('audit.col_entity')}</th><th class="border-b p-2">{$t('audit.col_change')}</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as r (r.id)}
            <tr class="align-top hover:bg-gray-50">
              <td class="whitespace-nowrap border-b p-2">{waktu(r.waktu)}</td>
              <td class="border-b p-2">{r.user || '–'}</td>
              <td class="border-b p-2">{aksiLabel(r.aksi)}</td>
              <td class="border-b p-2">
                {$t(`audit.entity.${r.entitas}` as MessageKey)}
                {#if tautan(r) && r.label}<a class="text-primary hover:underline" href={tautan(r)}>{r.label}</a>{:else}<span class="text-gray-500">#{r.entitas_id}</span>{/if}
              </td>
              <td class="border-b p-2 text-xs"><PerubahanData data={r.data} /></td>
            </tr>
          {:else}
            <tr><td colspan="5" class="p-4 text-center text-gray-500">{$t('audit.empty')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  <Pagination page={f.page} {total} {size} onchange={(p) => { f.page = p; muat(); }} />
</div>
