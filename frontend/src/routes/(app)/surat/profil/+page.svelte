<script lang="ts">
  import { onMount } from 'svelte';
  import { getProfil, updateProfil } from '$features/surat/api';
  import SuratTabs from '$features/surat/components/SuratTabs.svelte';
  import type { Profil } from '$features/surat/types';
  import { t, tr } from '$lib/i18n';
  import { level } from '$lib/stores/me';

  let p = $state<Profil | null>(null);
  let error = $state('');
  let ok = $state(false);

  onMount(async () => {
    try {
      p = await getProfil();
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  });

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    if (!p) return;
    error = '';
    ok = false;
    try {
      await updateProfil(p);
      ok = true;
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }
</script>

<SuratTabs />
<div class="card max-w-3xl">
  <div class="card-header"><h3 class="text-lg font-medium">{$t('surat.profile.title')}</h3></div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-600">{$t('surat.profile.note')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if ok}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-700">{$t('pengguna.saved')}</div>{/if}
    {#if p}
      <form onsubmit={simpan}>
        <fieldset disabled={$level('surat') < 2} class="grid gap-3 md:grid-cols-2">
          <div><label class="label" for="pr-nama">{$t('desa.name')}</label><input id="pr-nama" class="input" maxlength="100" bind:value={p.nama_desa} required /></div>
          <div><label class="label" for="pr-kode">{$t('desa.code')}</label><input id="pr-kode" class="input" maxlength="100" bind:value={p.kode_desa} /></div>
          <div><label class="label" for="pr-kec">{$t('desa.district')}</label><input id="pr-kec" class="input" maxlength="100" bind:value={p.kecamatan} /></div>
          <div><label class="label" for="pr-kab">{$t('desa.regency')}</label><input id="pr-kab" class="input" maxlength="100" bind:value={p.kabupaten} /></div>
          <div><label class="label" for="pr-prov">{$t('desa.province')}</label><input id="pr-prov" class="input" maxlength="100" bind:value={p.provinsi} /></div>
          <div><label class="label" for="pr-tel">{$t('surat.profile.phone')}</label><input id="pr-tel" class="input" maxlength="100" bind:value={p.telepon} /></div>
          <div class="md:col-span-2"><label class="label" for="pr-almt">{$t('surat.profile.address')}</label><input id="pr-almt" class="input" maxlength="200" bind:value={p.alamat_kantor} /></div>
          <div class="md:col-span-2"><label class="label" for="pr-mail">{$t('pengguna.email')}</label><input id="pr-mail" class="input" maxlength="100" bind:value={p.email} /></div>
        </fieldset>
        {#if $level('surat') >= 2}<button class="btn-success mt-4">{$t('common.save')}</button>{/if}
      </form>
    {/if}
  </div>
</div>
