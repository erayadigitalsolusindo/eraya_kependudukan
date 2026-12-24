<script lang="ts">
  import { onMount } from 'svelte';
  import { createDesa, deleteDesa, listDesa, updateDesa } from '$features/desa/api';
  import { ZONA_WAKTU, type Desa, type DesaCreateInput, type DesaInput, type ZonaWaktu } from '$features/desa/types';
  import { activeDesa } from '$lib/stores/desa';
  import { t, tr, type MessageKey } from '$lib/i18n';

  const kosong = (): DesaCreateInput => ({
    nama_desa: '', kode_desa: '', kecamatan: '', kabupaten: '', provinsi: '', zona_waktu: 'Asia/Jakarta', admin_username: '', admin_nama: '', admin_password: ''
  });

  let rows = $state<Desa[]>([]);
  let form = $state<DesaCreateInput>(kosong());
  let showForm = $state(false);
  let error = $state('');
  let ok = $state(false);
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  async function muat() {
    rows = await listDesa();
  }
  onMount(() => muat().catch((e) => (error = msg(e))));

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    ok = false;
    try {
      await createDesa(form);
      form = kosong();
      showForm = false;
      ok = true;
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  async function toggle(d: Desa) {
    error = '';
    try {
      await updateDesa(d.id, { ...d, aktif: !d.aktif });
      if (d.aktif && $activeDesa === d.id) activeDesa.set(null); // desa yang dinonaktifkan tidak lagi bisa dipilih
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  async function ubahZona(d: Desa, zona: ZonaWaktu) {
    error = '';
    try {
      await updateDesa(d.id, { ...d, zona_waktu: zona });
      await muat();
    } catch (err) {
      error = msg(err);
      await muat();
    }
  }

  let editId = $state<number | null>(null);
  let editForm = $state<DesaInput>({ nama_desa: '', kode_desa: '', kecamatan: '', kabupaten: '', provinsi: '', zona_waktu: 'Asia/Jakarta' });
  let updated = $state(false);

  function ubah(d: Desa) {
    editId = d.id;
    editForm = { nama_desa: d.nama_desa, kode_desa: d.kode_desa, kecamatan: d.kecamatan, kabupaten: d.kabupaten, provinsi: d.provinsi, aktif: d.aktif, zona_waktu: d.zona_waktu };
    showForm = false;
    error = '';
    updated = false;
  }

  async function simpanUbah(e: SubmitEvent) {
    e.preventDefault();
    if (editId === null) return;
    error = '';
    updated = false;
    try {
      await updateDesa(editId, editForm);
      editId = null;
      updated = true;
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  async function hapus(d: Desa) {
    const n = prompt(tr('desa.confirm_delete', { name: d.nama_desa }));
    if (n === null) return;
    error = '';
    try {
      await deleteDesa(d.id, n);
      if ($activeDesa === d.id) activeDesa.set(null);
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  const zonaLabel =(z: string) => $t(`desa.tz.${z}` as MessageKey);

  function pilih(d: Desa) {
    activeDesa.set(d.id);
    window.location.href = '/';
  }
</script>

<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('desa.title')}</h3>
    <button class="btn-primary ml-auto" onclick={() => (showForm = !showForm)}><i class="fas fa-plus"></i> {$t('desa.add')}</button>
  </div>
  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if ok}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-700">{$t('desa.created')}</div>{/if}
    {#if updated}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-700">{$t('desa.updated')}</div>{/if}

    {#if editId !== null}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpanUbah}>
        <h4 class="mb-2 font-medium">{$t('desa.edit_title')}</h4>
        <div class="grid gap-3 md:grid-cols-3">
          <div><label class="label" for="e-nama">{$t('desa.name')}</label><input id="e-nama" class="input" maxlength="100" bind:value={editForm.nama_desa} required /></div>
          <div><label class="label" for="e-kode">{$t('desa.code')}</label><input id="e-kode" class="input" maxlength="20" bind:value={editForm.kode_desa} /></div>
          <div><label class="label" for="e-kec">{$t('desa.district')}</label><input id="e-kec" class="input" bind:value={editForm.kecamatan} /></div>
          <div><label class="label" for="e-kab">{$t('desa.regency')}</label><input id="e-kab" class="input" bind:value={editForm.kabupaten} /></div>
          <div><label class="label" for="e-prov">{$t('desa.province')}</label><input id="e-prov" class="input" bind:value={editForm.provinsi} /></div>
          <div>
            <label class="label" for="e-tz">{$t('desa.timezone')}</label>
            <select id="e-tz" class="input" bind:value={editForm.zona_waktu}>{#each ZONA_WAKTU as z (z)}<option value={z}>{zonaLabel(z)}</option>{/each}</select>
          </div>
        </div>
        <div class="mt-4 flex gap-2">
          <button class="btn-success">{$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => (editId = null)}>{$t('common.cancel')}</button>
        </div>
      </form>
    {/if}

    {#if showForm}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpan}>
        <div class="grid gap-3 md:grid-cols-3">
          <div><label class="label" for="d-nama">{$t('desa.name')}</label><input id="d-nama" class="input" maxlength="100" bind:value={form.nama_desa} required /></div>
          <div><label class="label" for="d-kode">{$t('desa.code')}</label><input id="d-kode" class="input" maxlength="20" bind:value={form.kode_desa} /></div>
          <div><label class="label" for="d-kec">{$t('desa.district')}</label><input id="d-kec" class="input" bind:value={form.kecamatan} /></div>
          <div><label class="label" for="d-kab">{$t('desa.regency')}</label><input id="d-kab" class="input" bind:value={form.kabupaten} /></div>
          <div><label class="label" for="d-prov">{$t('desa.province')}</label><input id="d-prov" class="input" bind:value={form.provinsi} /></div>
          <div>
            <label class="label" for="d-tz">{$t('desa.timezone')}</label>
            <select id="d-tz" class="input" bind:value={form.zona_waktu}>{#each ZONA_WAKTU as z (z)}<option value={z}>{zonaLabel(z)}</option>{/each}</select>
            <p class="mt-1 text-xs text-gray-500">{$t('desa.timezone_hint')}</p>
          </div>
        </div>
        <h4 class="mb-2 mt-4 font-medium">{$t('desa.admin_section')}</h4>
        <div class="grid gap-3 md:grid-cols-3">
          <div><label class="label" for="a-user">{$t('desa.admin_username')}</label><input id="a-user" class="input" pattern={'[a-z0-9._\-]{3,50}'} bind:value={form.admin_username} required /></div>
          <div><label class="label" for="a-nama">{$t('desa.admin_name')}</label><input id="a-nama" class="input" bind:value={form.admin_nama} /></div>
          <div><label class="label" for="a-pass">{$t('desa.admin_password')}</label><input id="a-pass" type="password" class="input" minlength="8" autocomplete="new-password" bind:value={form.admin_password} required /></div>
        </div>
        <div class="mt-4 flex gap-2">
          <button class="btn-success">{$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => (showForm = false)}>{$t('common.cancel')}</button>
        </div>
      </form>
    {/if}

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('desa.name')}</th><th class="border-b p-2">{$t('desa.code')}</th><th class="border-b p-2">{$t('desa.district')}</th>
            <th class="border-b p-2">{$t('desa.regency')}</th><th class="border-b p-2">{$t('desa.timezone')}</th><th class="border-b p-2">{$t('desa.status')}</th><th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as d (d.id)}
            <tr class="hover:bg-gray-50">
              <td class="border-b p-2">{d.nama_desa} {#if $activeDesa === d.id}<span class="ml-1 rounded bg-blue-100 px-1.5 text-xs text-blue-800">{$t('desa.current')}</span>{/if}</td>
              <td class="border-b p-2">{d.kode_desa || '—'}</td><td class="border-b p-2">{d.kecamatan || '—'}</td><td class="border-b p-2">{d.kabupaten || '—'}</td>
              <td class="border-b p-2">
                <select class="input !w-auto !py-0.5" aria-label={$t('desa.timezone')} value={d.zona_waktu} onchange={(e) => ubahZona(d, e.currentTarget.value as ZonaWaktu)}>
                  {#each ZONA_WAKTU as z (z)}<option value={z}>{zonaLabel(z)}</option>{/each}
                </select>
              </td>
              <td class="border-b p-2"><span class="rounded px-2 py-0.5 text-xs {d.aktif ? 'bg-green-100 text-green-800' : 'bg-gray-200 text-gray-700'}">{d.aktif ? $t('desa.active') : $t('desa.inactive')}</span></td>
              <td class="whitespace-nowrap border-b p-2 text-right">
                {#if d.aktif}<button class="btn-default !py-0.5" onclick={() => pilih(d)}><i class="fas fa-sign-in-alt"></i> {$t('desa.open')}</button>{/if}
                <button class="btn-default !py-0.5" onclick={() => ubah(d)}><i class="fas fa-edit"></i> {$t('common.edit')}</button>
                <button class="btn-default !py-0.5" onclick={() => toggle(d)}>{d.aktif ? $t('desa.deactivate') : $t('desa.activate')}</button>
                <button class="btn-default !py-0.5 text-red-600 hover:!bg-red-50" onclick={() => hapus(d)}><i class="fas fa-trash"></i> {$t('common.delete')}</button>
              </td>
            </tr>
          {:else}
            <tr><td colspan="7" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
</div>
