<script lang="ts">
  import { onMount } from 'svelte';
  import { createKeluarga, listKeluarga } from '$features/keluarga/api';
  import type { KeluargaRow } from '$features/keluarga/types';
  import { loadRtOptions, type RtOption } from '$features/wilayah/rt';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr } from '$lib/i18n';

  interface FormState {
    no_kk: string;
    wilayah_id: number | '';
    alamat: string;
    kepala_penduduk_id: number;
  }
  const kosong = (): FormState => ({ no_kk: '', wilayah_id: '', alamat: '', kepala_penduduk_id: 0 });

  let rows = $state<KeluargaRow[]>([]);
  let total = $state(0);
  let size = $state(20);
  let pageNo = $state(1);
  let cari = $state('');
  let error = $state('');
  let showForm = $state(false);
  let rts = $state<RtOption[]>([]);
  let form = $state<FormState>(kosong());

  async function muat() {
    const r = await listKeluarga({ page: pageNo, cari });
    rows = r.data;
    total = r.total;
    size = r.size;
  }

  onMount(() => {
    muat();
    loadRtOptions().then((r) => (rts = r));
  });

  function cariData(e: SubmitEvent) {
    e.preventDefault();
    pageNo = 1;
    muat();
  }

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    if (!form.kepala_penduduk_id || form.wilayah_id === '') {
      error = tr('keluarga.pick_head');
      return;
    }
    try {
      await createKeluarga({ ...form, wilayah_id: Number(form.wilayah_id) });
      showForm = false;
      form = kosong();
      await muat();
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }

  const rtOptions = $derived(rts.map((r) => ({ value: r.id, label: r.label })));
</script>

<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('keluarga.title')}</h3>
    <button class="btn-primary ml-auto" onclick={() => (showForm = !showForm)}><i class="fas fa-plus"></i> {$t('keluarga.add')}</button>
  </div>
  <div class="card-body">
    {#if showForm}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpan}>
        {#if error}<div class="alert-danger">{error}</div>{/if}
        <div class="grid gap-3 md:grid-cols-2">
          <div><label class="label" for="nokk">{$t('keluarga.no_kk')}</label><input id="nokk" class="input" maxlength="16" bind:value={form.no_kk} required /></div>
          <div>
            <label class="label" for="wil">{$t('keluarga.area_rt')}</label>
            <Select id="wil" required options={rtOptions} placeholder={$t('keluarga.pick_rt')} bind:value={form.wilayah_id} />
          </div>
          <div><span class="label">{$t('keluarga.head')}</span><PendudukPicker onpilih={(p) => (form.kepala_penduduk_id = p.id)} /></div>
          <div><label class="label" for="almt">{$t('keluarga.address')}</label><input id="almt" class="input" bind:value={form.alamat} /></div>
        </div>
        <button class="btn-success mt-4">{$t('common.save')}</button>
      </form>
    {/if}

    <form class="mb-4 flex gap-2" onsubmit={cariData}>
      <input class="input max-w-xs" placeholder={$t('keluarga.search_ph')} bind:value={cari} />
      <button class="btn-default">{$t('common.search')}</button>
    </form>

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2 w-12">{$t('penduduk.no')}</th><th class="border-b p-2">{$t('keluarga.no_kk')}</th><th class="border-b p-2">{$t('keluarga.head')}</th><th class="border-b p-2">{$t('keluarga.area')}</th>
            <th class="border-b p-2 text-right">{$t('keluarga.members')}</th><th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as k, i (k.id)}
            <tr class="hover:bg-gray-50">
              <td class="border-b p-2 text-gray-500">{(pageNo - 1) * size + i + 1}</td><td class="border-b p-2">{k.no_kk}</td><td class="border-b p-2">{k.kepala}</td><td class="border-b p-2">{k.wilayah}</td>
              <td class="border-b p-2 text-right">{k.jumlah_anggota}</td>
              <td class="border-b p-2 text-right"><a class="btn-default !py-0.5" href="/keluarga/{k.id}"><i class="fas fa-eye"></i> {$t('common.detail')}</a></td>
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
