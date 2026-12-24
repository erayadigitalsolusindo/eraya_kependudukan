<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { createRumah, listRumah } from '$features/rumahtangga/api';
  import type { RumahRingkasan, RumahRow } from '$features/rumahtangga/types';
  import { loadRtOptions, type RtOption } from '$features/wilayah/rt';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr } from '$lib/i18n';

  interface FormState {
    no_rumah: string;
    nama: string;
    wilayah_id: number | '';
    alamat: string;
    patokan: string;
  }
  const kosong = (): FormState => ({ no_rumah: '', nama: '', wilayah_id: '', alamat: '', patokan: '' });

  let rows = $state<RumahRow[]>([]);
  let ringkasan = $state<RumahRingkasan>({ jumlah_rumah: 0, jumlah_penghuni: 0, penduduk_tanpa_rumah: 0 });
  let total = $state(0);
  let size = $state(20);
  let pageNo = $state(1);
  let cari = $state('');
  let error = $state('');
  let showForm = $state(false);
  let rts = $state<RtOption[]>([]);
  let form = $state<FormState>(kosong());

  async function muat() {
    try {
      const r = await listRumah({ page: pageNo, cari });
      rows = r.data;
      total = r.total;
      size = r.size;
      ringkasan = r.ringkasan;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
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
    if (form.wilayah_id === '') {
      error = tr('rumah.pick_area');
      return;
    }
    try {
      const r = await createRumah({ ...form, wilayah_id: Number(form.wilayah_id), latitude: null, longitude: null });
      goto(`/rumah-tangga/${r.id}`); // lanjut ke detail: tambah penghuni, foto, titik peta
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }

  const rtOptions = $derived(rts.map((r) => ({ value: r.id, label: r.label })));
</script>

<div class="mb-4 grid gap-3 md:grid-cols-3">
  <div class="card flex items-center gap-4 p-4">
    <i class="fas fa-house-user text-3xl text-primary"></i>
    <div><div class="text-2xl font-semibold">{ringkasan.jumlah_rumah}</div><div class="text-sm text-gray-500">{$t('rumah.count')}</div></div>
  </div>
  <div class="card flex items-center gap-4 p-4">
    <i class="fas fa-users text-3xl text-green-600"></i>
    <div><div class="text-2xl font-semibold">{ringkasan.jumlah_penghuni}</div><div class="text-sm text-gray-500">{$t('rumah.residents_count')}</div></div>
  </div>
  <div class="card flex items-center gap-4 p-4">
    <i class="fas fa-person-circle-question text-3xl text-orange-500"></i>
    <div><div class="text-2xl font-semibold">{ringkasan.penduduk_tanpa_rumah}</div><div class="text-sm text-gray-500">{$t('rumah.no_house')}</div></div>
  </div>
</div>

<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('rumah.title')}</h3>
    <button class="btn-primary ml-auto" onclick={() => (showForm = !showForm)}><i class="fas fa-plus"></i> {$t('rumah.add')}</button>
  </div>
  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if showForm}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpan}>
        <div class="grid gap-3 md:grid-cols-2">
          <div><label class="label" for="no">{$t('rumah.number')}</label><input id="no" class="input" bind:value={form.no_rumah} /></div>
          <div><label class="label" for="nm">{$t('rumah.name')}</label><input id="nm" class="input" placeholder={$t('rumah.name_ph')} bind:value={form.nama} /></div>
          <div>
            <label class="label" for="wil">{$t('rumah.area')}</label>
            <Select id="wil" required options={rtOptions} placeholder={$t('rumah.pick_area')} bind:value={form.wilayah_id} />
          </div>
          <div><label class="label" for="al">{$t('rumah.address')}</label><input id="al" class="input" bind:value={form.alamat} /></div>
          <div class="md:col-span-2"><label class="label" for="pt">{$t('rumah.landmark')}</label><input id="pt" class="input" placeholder={$t('rumah.landmark_ph')} bind:value={form.patokan} /></div>
        </div>
        <button class="btn-success mt-4">{$t('common.save')}</button>
      </form>
    {/if}

    <form class="mb-4 flex gap-2" onsubmit={cariData}>
      <input class="input max-w-sm" placeholder={$t('rumah.search_ph')} bind:value={cari} />
      <button class="btn-default">{$t('common.search')}</button>
    </form>

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="w-12 border-b p-2">{$t('penduduk.no')}</th><th class="border-b p-2">{$t('rumah.number')}</th><th class="border-b p-2">{$t('rumah.residents')}</th>
            <th class="border-b p-2">{$t('rumah.address')}</th><th class="border-b p-2">{$t('keluarga.area')}</th>
            <th class="border-b p-2 text-right">{$t('rumah.residents_count')}</th><th class="border-b p-2 text-center"><i class="fas fa-image"></i></th><th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as r, i (r.id)}
            <tr class="hover:bg-gray-50">
              <td class="border-b p-2 text-gray-500">{(pageNo - 1) * size + i + 1}</td>
              <td class="border-b p-2">{r.no_rumah || '-'}{#if r.nama}<div class="text-xs text-gray-500">{r.nama}</div>{/if}</td>
              <td class="border-b p-2">{r.penghuni || '-'}</td>
              <td class="border-b p-2">{r.alamat || '-'}</td>
              <td class="border-b p-2">{r.wilayah}</td>
              <td class="border-b p-2 text-right">{r.jumlah_penghuni}</td>
              <td class="border-b p-2 text-center text-gray-500">{r.jumlah_foto}</td>
              <td class="border-b p-2 text-right"><a class="btn-default !py-0.5" href="/rumah-tangga/{r.id}"><i class="fas fa-eye"></i> {$t('common.detail')}</a></td>
            </tr>
          {:else}
            <tr><td colspan="8" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  <Pagination page={pageNo} {total} {size} onchange={(p) => { pageNo = p; muat(); }} />
</div>
