<script lang="ts">
  import { onMount } from 'svelte';
  import { copyTemplate, createTemplate, deleteTemplate, getTemplate, listKode, listTemplate, previewSurat, resetTemplate, updateTemplate } from '$features/surat/api';
  import DocumentFrame from '$features/surat/components/DocumentFrame.svelte';
  import SuratTabs from '$features/surat/components/SuratTabs.svelte';
  import { EMPTY_TEMPLATE, ISIAN_TIPE, UKURAN, type KodeGroup, type TemplateInput, type TemplateRow } from '$features/surat/types';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { level } from '$lib/stores/me';
  import { today } from '$lib/utils/date';

  interface Editor extends TemplateInput {
    id?: number;
    bawaan: boolean;
    diubah: boolean;
  }

  let rows = $state<TemplateRow[]>([]);
  let kode = $state<KodeGroup[]>([]);
  let ed = $state<Editor | null>(null);
  let error = $state('');
  let info = $state('');
  let area = $state<HTMLTextAreaElement>();
  let previewPenduduk = $state(0);
  let previewDoc = $state('');
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const canEdit = $derived($level('surat') >= 2);

  async function muat() {
    rows = await listTemplate();
  }
  onMount(async () => {
    try {
      [kode] = await Promise.all([listKode(), muat()]);
    } catch (e) {
      error = msg(e);
    }
  });

  async function run(fn: () => Promise<unknown>) {
    error = '';
    info = '';
    try {
      await fn();
    } catch (e) {
      error = msg(e);
    }
  }

  function baru() {
    error = '';
    previewDoc = '';
    ed = { ...EMPTY_TEMPLATE, isian: [], bawaan: false, diubah: false };
  }

  const buka = (id: number) =>
    run(async () => {
      const x = await getTemplate(id);
      previewDoc = '';
      ed = { ...x, isian: x.isian.map((i) => ({ ...i })), id: x.id, bawaan: x.bawaan, diubah: x.diubah };
    });

  const simpan = (e: SubmitEvent) => {
    e.preventDefault();
    if (!ed) return;
    const { id, bawaan, diubah: _d, ...input } = ed;
    run(async () => {
      if (id) {
        const r = await updateTemplate(id, input);
        // mengubah bawaan membuat versi desa (id baru); editor lanjut memakai versi itu
        if (bawaan) ed = { ...ed!, id: r.id, bawaan: false, diubah: true };
        info = tr('pengguna.saved');
      } else {
        const r = await createTemplate(input);
        ed = { ...ed!, id: r.id };
        info = tr('pengguna.saved');
      }
      await muat();
    });
  };

  const salin = (id: number) =>
    run(async () => {
      const r = await copyTemplate(id);
      await muat();
      await buka(r.id);
    });

  const hapus = (x: TemplateRow) =>
    confirm(tr('surat.tpl.confirm_delete', { name: x.nama })) &&
    run(async () => {
      await deleteTemplate(x.id);
      if (ed?.id === x.id) ed = null;
      await muat();
    });

  const kembalikan = (x: { id?: number; nama: string }) =>
    !!x.id &&
    confirm(tr('surat.tpl.confirm_reset', { name: x.nama })) &&
    run(async () => {
      const r = await resetTemplate(x.id!);
      await muat();
      if (ed?.id === x.id) await buka(r.id);
      info = tr('surat.tpl.reset_done');
    });

  function sisipkan(k: string) {
    if (!ed || !area) return;
    const s = area.selectionStart ?? ed.html.length;
    const e = area.selectionEnd ?? s;
    const token = `{{${k}}}`;
    ed.html = ed.html.slice(0, s) + token + ed.html.slice(e);
    queueMicrotask(() => {
      area?.focus();
      area?.setSelectionRange(s + token.length, s + token.length);
    });
  }

  const tambahIsian = () => ed && (ed.isian = [...ed.isian, { kode: '', label: '', tipe: 'text', wajib: false }]);
  const hapusIsian = (i: number) => ed && (ed.isian = ed.isian.filter((_, j) => j !== i));

  const pratinjau = () =>
    run(async () => {
      if (!ed?.id || !previewPenduduk) {
        error = tr(ed?.id ? 'mutasi.pick_resident' : 'surat.tpl.save_first');
        return;
      }
      previewDoc = (await previewSurat({ template_id: ed.id, penduduk_id: previewPenduduk, pamong_id: 0, tanggal: today(), isian: {} })).dokumen;
    });

  const bahasaOptions = $derived([{ value: 'id', label: $t('surat.lang.id') }, { value: 'en', label: $t('surat.lang.en') }]);
  const orientasiOptions = $derived([{ value: 'portrait', label: $t('surat.orientation.portrait') }, { value: 'landscape', label: $t('surat.orientation.landscape') }]);
  const tipeOptions = $derived(ISIAN_TIPE.map((ty) => ({ value: ty, label: $t(`surat.field_type.${ty}` as MessageKey) })));
</script>

<SuratTabs />
<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('surat.tpl.title')}</h3>
    {#if canEdit}<button class="btn-primary ml-auto" onclick={baru}><i class="fas fa-plus"></i> {$t('surat.tpl.add')}</button>{/if}
  </div>
  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-700">{info}</div>{/if}

    <div class="mb-4 overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr><th class="border-b p-2">{$t('surat.tpl.code')}</th><th class="border-b p-2">{$t('surat.tpl.name')}</th><th class="border-b p-2">{$t('surat.tpl.lang')}</th><th class="border-b p-2">{$t('surat.tpl.size')}</th><th class="border-b p-2"></th></tr>
        </thead>
        <tbody>
          {#each rows as x (x.id)}
            <tr class="hover:bg-gray-50">
              <td class="border-b p-2">{x.kode}</td>
              <td class="border-b p-2">
                {x.nama}
                {#if x.bawaan}<span class="ml-1 rounded bg-gray-200 px-1.5 text-xs text-gray-700">{$t('surat.tpl.builtin')}</span>{/if}
                {#if x.diubah}<span class="ml-1 rounded bg-blue-100 px-1.5 text-xs text-blue-800">{$t('surat.tpl.builtin_modified')}</span>{/if}
                {#if !x.aktif}<span class="ml-1 rounded bg-yellow-100 px-1.5 text-xs text-yellow-800">{$t('pengguna.inactive')}</span>{/if}
              </td>
              <td class="border-b p-2">{x.bahasa === 'id' ? $t('surat.lang.id') : $t('surat.lang.en')}</td>
              <td class="border-b p-2">{x.ukuran} · {$t(`surat.orientation.${x.orientasi}` as MessageKey)}</td>
              <td class="whitespace-nowrap border-b p-2 text-right">
                <button class="btn-default !py-0.5" onclick={() => buka(x.id)} aria-label={canEdit ? $t('common.edit') : $t('common.detail')}><i class="fas {canEdit ? 'fa-pen' : 'fa-eye'}"></i></button>
                {#if canEdit}<button class="btn-default !py-0.5" onclick={() => salin(x.id)} title={$t('surat.tpl.copy')}><i class="fas fa-copy"></i> {$t('surat.tpl.copy')}</button>{/if}
                {#if x.diubah && canEdit}<button class="btn-default !py-0.5" onclick={() => kembalikan(x)} title={$t('surat.tpl.reset')}><i class="fas fa-undo"></i> {$t('surat.tpl.reset')}</button>{/if}
                {#if !x.bawaan && !x.diubah && $level('surat') >= 3}<button class="btn-default !py-0.5 text-red-600" onclick={() => hapus(x)} aria-label={$t('common.delete')}><i class="fas fa-trash"></i></button>{/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>

    {#if ed}
      <form class="rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpan}>
        {#if ed.bawaan || ed.diubah}<p class="mb-3 rounded bg-yellow-50 px-3 py-2 text-sm text-yellow-800">{$t(ed.diubah ? 'surat.tpl.modified_note' : 'surat.tpl.builtin_note')}</p>{/if}
        <fieldset disabled={!canEdit} class="space-y-4">
          <div class="grid gap-3 md:grid-cols-4">
            <div><label class="label" for="t-kode">{$t('surat.tpl.code')}</label><input id="t-kode" class="input" maxlength="20" pattern={'[A-Za-z0-9._-]{1,20}'} bind:value={ed.kode} readonly={ed.bawaan || ed.diubah} required /></div>
            <div class="md:col-span-2"><label class="label" for="t-nama">{$t('surat.tpl.name')}</label><input id="t-nama" class="input" maxlength="100" bind:value={ed.nama} required /></div>
            <div>
              <label class="label" for="t-bhs">{$t('surat.tpl.lang')}</label>
              <Select id="t-bhs" required options={bahasaOptions} bind:value={ed.bahasa} />
            </div>
            <div>
              <label class="label" for="t-uk">{$t('surat.tpl.size')}</label>
              <Select id="t-uk" required options={UKURAN.map((u) => ({ value: u, label: u }))} bind:value={ed.ukuran} />
            </div>
            <div>
              <label class="label" for="t-or">{$t('surat.tpl.orientation')}</label>
              <Select id="t-or" required options={orientasiOptions} bind:value={ed.orientasi} />
            </div>
            <div class="md:col-span-2">
              <span class="label">{$t('surat.tpl.margins')}</span>
              <div class="grid grid-cols-4 gap-2">
                <input class="input" type="number" min="0" max="60" aria-label={$t('surat.tpl.margin_top')} placeholder={$t('surat.tpl.margin_top')} bind:value={ed.margin_atas} />
                <input class="input" type="number" min="0" max="60" aria-label={$t('surat.tpl.margin_right')} placeholder={$t('surat.tpl.margin_right')} bind:value={ed.margin_kanan} />
                <input class="input" type="number" min="0" max="60" aria-label={$t('surat.tpl.margin_bottom')} placeholder={$t('surat.tpl.margin_bottom')} bind:value={ed.margin_bawah} />
                <input class="input" type="number" min="0" max="60" aria-label={$t('surat.tpl.margin_left')} placeholder={$t('surat.tpl.margin_left')} bind:value={ed.margin_kiri} />
              </div>
            </div>
            <div class="md:col-span-3">
              <label class="label" for="t-fn">{$t('surat.tpl.number_format')}</label>
              <input id="t-fn" class="input font-mono" maxlength="100" bind:value={ed.format_nomor} required />
              <p class="mt-1 text-xs text-gray-500">{$t('surat.tpl.number_help')}</p>
            </div>
            <div class="flex flex-col justify-end gap-2 text-sm">
              <label class="flex items-center gap-2"><input type="checkbox" bind:checked={ed.nomor_per_jenis} /> {$t('surat.tpl.per_type')}</label>
              <label class="flex items-center gap-2"><input type="checkbox" bind:checked={ed.aktif} /> {$t('pengguna.active')}</label>
            </div>
          </div>

          <div>
            <div class="mb-2 flex items-center">
              <h4 class="font-medium">{$t('surat.tpl.fields')}</h4>
              <button type="button" class="btn-default ml-auto !py-0.5" onclick={tambahIsian}><i class="fas fa-plus"></i> {$t('surat.tpl.add_field')}</button>
            </div>
            {#each ed.isian as f, i}
              <div class="mb-2 grid items-center gap-2 md:grid-cols-[1fr_1.5fr_8rem_auto_auto]">
                <input class="input font-mono" placeholder={$t('surat.tpl.field_code')} pattern={'[a-z][a-z0-9_]{1,30}'} bind:value={f.kode} required />
                <input class="input" placeholder={$t('surat.tpl.field_label')} maxlength="60" bind:value={f.label} required />
                <Select required options={tipeOptions} aria-label={$t('surat.tpl.field_type')} bind:value={f.tipe} />
                <label class="flex items-center gap-1 text-sm"><input type="checkbox" bind:checked={f.wajib} /> {$t('surat.tpl.required')}</label>
                <button type="button" class="btn-default !py-0.5 text-red-600" onclick={() => hapusIsian(i)} aria-label={$t('common.delete')}><i class="fas fa-times"></i></button>
              </div>
            {/each}
          </div>

          <div>
            <label class="label" for="t-html">{$t('surat.tpl.html')}</label>
            <div class="mb-2 space-y-1 rounded border border-gray-200 bg-white p-2">
              {#each kode as g (g.group)}
                <div class="flex flex-wrap items-center gap-1 text-xs">
                  <span class="w-28 font-medium text-gray-600">{$t(`surat.code_group.${g.group}` as MessageKey)}</span>
                  {#each g.kode as k}
                    <button type="button" class="rounded border border-gray-300 bg-gray-50 px-1.5 py-0.5 font-mono hover:bg-primary hover:text-white" title={$t(`surat.kode.${k}` as MessageKey)} onclick={() => sisipkan(k)}>{k}</button>
                  {/each}
                </div>
              {/each}
              {#if ed.isian.some((f) => f.kode)}
                <div class="flex flex-wrap items-center gap-1 text-xs">
                  <span class="w-28 font-medium text-gray-600">{$t('surat.code_group.custom')}</span>
                  {#each ed.isian.filter((f) => f.kode) as f}
                    <button type="button" class="rounded border border-blue-300 bg-blue-50 px-1.5 py-0.5 font-mono hover:bg-primary hover:text-white" onclick={() => sisipkan(f.kode)}>{f.kode}</button>
                  {/each}
                </div>
              {/if}
            </div>
            <textarea id="t-html" bind:this={area} class="input font-mono text-xs" rows="18" spellcheck="false" bind:value={ed.html} required></textarea>
            <p class="mt-1 text-xs text-gray-500">{$t('surat.tpl.html_help')}</p>
          </div>
        </fieldset>

        <div class="mt-4 flex flex-wrap gap-2">
          {#if canEdit}<button class="btn-success">{$t('common.save')}</button>{/if}
          {#if ed.diubah && canEdit}<button type="button" class="btn-default" onclick={() => kembalikan(ed!)}><i class="fas fa-undo"></i> {$t('surat.tpl.reset')}</button>{/if}
          {#if (ed.bawaan || ed.diubah) && canEdit && ed.id}<button type="button" class="btn-default" onclick={() => ed?.id && salin(ed.id)}><i class="fas fa-copy"></i> {$t('surat.tpl.copy')}</button>{/if}
          <button type="button" class="btn-default" onclick={() => (ed = null)}>{$t('common.cancel')}</button>
        </div>

        {#if ed.id}
          <div class="mt-5 border-t border-gray-200 pt-4">
            <h4 class="mb-2 font-medium">{$t('surat.tpl.preview_with')}</h4>
            <div class="flex flex-wrap items-start gap-2">
              <div class="w-80"><PendudukPicker lepas={false} onpilih={(p) => (previewPenduduk = p.id)} /></div>
              <button type="button" class="btn-default" onclick={pratinjau}><i class="fas fa-eye"></i> {$t('surat.form.preview')}</button>
            </div>
            {#if previewDoc}<div class="mt-3"><DocumentFrame dokumen={previewDoc} height="70vh" title={$t('surat.form.preview')} /></div>{/if}
          </div>
        {/if}
      </form>
    {/if}
  </div>
</div>
