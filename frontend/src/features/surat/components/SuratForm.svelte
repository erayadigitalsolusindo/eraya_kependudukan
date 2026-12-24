<script lang="ts">
  import { onMount } from 'svelte';
  import { createSurat, listPamong, listTemplate, previewSurat, terbitkanSurat, updateSurat } from '../api';
  import type { ArsipDetail, Pamong, SuratInput, TemplateRow } from '../types';
  import DocumentFrame from './DocumentFrame.svelte';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import { goto } from '$app/navigation';
  import Select from '$lib/components/Select.svelte';
  import { t, tr } from '$lib/i18n';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import { today } from '$lib/utils/date';

  let { edit = null }: { edit?: ArsipDetail | null } = $props();

  let templates = $state<TemplateRow[]>([]);
  let pamongs = $state<Pamong[]>([]);
  // Nilai awal berasal dari `edit` (komponen dibuat ulang per rute), sengaja tidak reaktif terhadap perubahan prop.
  // svelte-ignore state_referenced_locally
  let templateId = $state<number | ''>(edit?.template_id ?? '');
  // svelte-ignore state_referenced_locally
  let pendudukId = $state(edit?.penduduk_id ?? 0);
  // svelte-ignore state_referenced_locally
  let pamongId = $state<number | ''>(edit?.pamong_id ?? '');
  // svelte-ignore state_referenced_locally
  let tanggal = $state(edit?.tanggal ?? today());
  // svelte-ignore state_referenced_locally
  let isian = $state<Record<string, string>>({ ...(edit?.isian ?? {}) });
  let dokumen = $state('');
  let error = $state('');
  let busy = $state(false);

  const tpl = $derived(templates.find((x) => x.id === templateId));
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  onMount(async () => {
    try {
      [templates, pamongs] = await Promise.all([listTemplate(true), listPamong()]);
      pamongs = pamongs.filter((p) => p.aktif || p.id === pamongId);
    } catch (e) {
      error = msg(e);
    }
  });

  function payload(): SuratInput | null {
    if (templateId === '' || !pendudukId) {
      error = tr(templateId === '' ? 'surat.form.pick_template_first' : 'mutasi.pick_resident');
      return null;
    }
    return { template_id: templateId, penduduk_id: pendudukId, pamong_id: pamongId === '' ? 0 : pamongId, tanggal, isian };
  }

  async function pratinjau() {
    error = '';
    const p = payload();
    if (!p) return;
    try {
      dokumen = (await previewSurat(p)).dokumen;
    } catch (e) {
      error = msg(e);
    }
  }

  async function simpan(terbit: boolean) {
    error = '';
    const p = payload();
    if (!p) return;
    busy = true;
    try {
      let id: number | string;
      if (edit) {
        await updateSurat(edit.id, p);
        id = edit.id;
      } else {
        id = (await createSurat(p)).id;
      }
      if (terbit) {
        if (!confirm(tr('surat.detail.issue_confirm'))) {
          goto(`/surat/${id}`);
          return;
        }
        await terbitkanSurat(id);
      }
      goto(`/surat/${id}`);
    } catch (e) {
      error = msg(e);
    } finally {
      busy = false;
    }
  }

  const templateOptions = $derived(templates.map((x) => ({ value: x.id, label: `${x.nama} (${x.kode})` })));
  const pamongOptions = $derived(pamongs.map((p) => ({ value: p.id, label: `${p.nama} — ${p.jabatan}` })));
</script>

{#if error}<div class="alert-danger">{error}</div>{/if}

<div class="grid gap-4 lg:grid-cols-2">
  <div class="card">
    <div class="card-body space-y-3">
      <div>
        <label class="label" for="f-tpl">{$t('surat.form.template')}</label>
        <Select id="f-tpl" required options={templateOptions} placeholder={$t('surat.form.pick_template')} bind:value={templateId} />
      </div>
      <div>
        <span class="label">{$t('surat.form.applicant')}</span>
        <PendudukPicker lepas={false} initial={edit ? `${edit.pemohon_nama} (${edit.pemohon_nik})` : ''} onpilih={(p) => (pendudukId = p.id)} />
      </div>
      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label class="label" for="f-ttd">{$t('surat.form.signer')}</label>
          <Select id="f-ttd" options={pamongOptions} placeholder={$t('surat.form.pick_signer')} bind:value={pamongId} />
        </div>
        <div><label class="label" for="f-tgl">{$t('surat.form.date')}</label><DatePicker id="f-tgl" bind:value={tanggal} max={today()} required /></div>
      </div>

      {#if tpl?.isian?.length}
        <div class="rounded border border-gray-200 bg-gray-50 p-3">
          <h4 class="mb-2 text-sm font-medium">{$t('surat.form.extra')}</h4>
          <div class="space-y-3">
            {#each tpl.isian as d (d.kode)}
              <div>
                <label class="label" for="i-{d.kode}">{d.label}{#if d.wajib} <span class="text-red-500">*</span>{/if}</label>
                {#if d.tipe === 'textarea'}
                  <textarea id="i-{d.kode}" class="input" rows="3" maxlength="1000" bind:value={isian[d.kode]}></textarea>
                {:else}
                  <input id="i-{d.kode}" class="input" type={d.tipe === 'date' ? 'date' : d.tipe === 'number' ? 'number' : 'text'} maxlength="1000" bind:value={isian[d.kode]} />
                {/if}
              </div>
            {/each}
          </div>
        </div>
      {/if}

      <div class="flex flex-wrap gap-2 pt-2">
        <button type="button" class="btn-default" onclick={pratinjau}><i class="fas fa-eye"></i> {$t('surat.form.preview')}</button>
        <button type="button" class="btn-primary" disabled={busy} onclick={() => simpan(false)}><i class="fas fa-save"></i> {$t('surat.form.save_draft')}</button>
        <button type="button" class="btn-success" disabled={busy} onclick={() => simpan(true)}><i class="fas fa-stamp"></i> {$t('surat.form.save_issue')}</button>
      </div>
    </div>
  </div>

  <div>
    <h4 class="mb-2 text-sm font-medium text-gray-600">{$t('surat.form.preview')}</h4>
    {#if dokumen}
      <DocumentFrame {dokumen} height="75vh" title={$t('surat.form.preview')} />
    {:else}
      <div class="flex h-64 items-center justify-center rounded border border-dashed border-gray-300 text-sm text-gray-500">{$t('surat.form.preview_hint')}</div>
    {/if}
  </div>
</div>
