<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { batalkanSurat, deleteSurat, downloadPdf, getSurat, terbitkanSurat } from '$features/surat/api';
  import DocumentFrame from '$features/surat/components/DocumentFrame.svelte';
  import SuratTabs from '$features/surat/components/SuratTabs.svelte';
  import type { ArsipDetail, SuratStatus } from '$features/surat/types';
  import { ApiError } from '$lib/api/client';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { level } from '$lib/stores/me';

  const id = page.params.id ?? '';
  const BADGE: Record<SuratStatus, string> = { konsep: 'bg-yellow-100 text-yellow-800', terbit: 'bg-green-100 text-green-800', batal: 'bg-gray-200 text-gray-700' };

  let d = $state<ArsipDetail | null>(null);
  let error = $state('');
  let info = $state('');
  let frame = $state<DocumentFrame>();
  let cancelling = $state(false);
  let alasan = $state('');
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  async function muat() {
    d = await getSurat(id);
  }
  onMount(() => muat().catch((e) => (error = msg(e))));

  async function run(fn: () => Promise<unknown>) {
    error = '';
    info = '';
    try {
      await fn();
    } catch (e) {
      error = msg(e);
    }
  }

  const terbit = () =>
    confirm(tr('surat.detail.issue_confirm')) &&
    run(async () => {
      await terbitkanSurat(id);
      await muat();
    });

  const hapus = () =>
    confirm(tr('surat.detail.delete_confirm')) &&
    run(async () => {
      await deleteSurat(id);
      goto('/surat');
    });

  const batal = (e: SubmitEvent) => {
    e.preventDefault();
    run(async () => {
      await batalkanSurat(id, alasan);
      cancelling = false;
      alasan = '';
      await muat();
    });
  };

  async function pdf() {
    error = '';
    info = '';
    try {
      const blob = await downloadPdf(id);
      window.open(URL.createObjectURL(blob), '_blank');
    } catch (e) {
      if (e instanceof ApiError && e.code === 'pdf_unavailable') info = tr('surat.detail.pdf_hint');
      else error = msg(e);
    }
  }
</script>

<SuratTabs />
<a href="/surat" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>
{#if error}<div class="alert-danger">{error}</div>{/if}
{#if info}<div class="mb-3 rounded border border-blue-200 bg-blue-50 px-3 py-2 text-sm text-blue-800">{info}</div>{/if}

{#if d}
  <div class="mb-4 flex flex-wrap items-center gap-3">
    <h1 class="text-xl font-semibold">{d.nomor_surat || d.template_nama}</h1>
    <span class="rounded px-2 py-0.5 text-xs {BADGE[d.status]}">{$t(`surat.status.${d.status}` as MessageKey)}</span>
    <span class="text-sm text-gray-600">{d.pemohon_nama} · {d.pemohon_nik}</span>
    <div class="ml-auto flex flex-wrap gap-2">
      {#if d.status === 'konsep' && $level('surat') >= 2}
        <a class="btn-default" href="/surat/{id}/ubah"><i class="fas fa-pen"></i> {$t('common.edit')}</a>
        <button class="btn-success" onclick={terbit}><i class="fas fa-stamp"></i> {$t('surat.detail.issue')}</button>
        <button class="btn-default text-red-600" onclick={hapus}><i class="fas fa-trash"></i> {$t('surat.detail.delete_draft')}</button>
      {/if}
      {#if d.status === 'terbit'}
        <button class="btn-primary" onclick={() => frame?.print()}><i class="fas fa-print"></i> {$t('surat.detail.print')}</button>
        <button class="btn-default" onclick={pdf}><i class="fas fa-file-pdf"></i> {$t('surat.detail.pdf')}</button>
        {#if $level('surat') >= 3}<button class="btn-default text-red-600" onclick={() => (cancelling = !cancelling)}><i class="fas fa-ban"></i> {$t('surat.detail.cancel')}</button>{/if}
      {/if}
    </div>
  </div>

  {#if d.status === 'konsep'}<p class="mb-3 text-sm text-gray-600">{$t('surat.detail.draft_note')}</p>{/if}
  {#if d.status === 'batal'}
    <div class="mb-3 rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">{$t('surat.detail.cancelled_note', { reason: d.alasan_batal })}</div>
  {/if}
  {#if cancelling}
    <form class="mb-4 flex flex-wrap items-end gap-3 rounded border border-red-200 bg-red-50 p-4" onsubmit={batal}>
      <div class="w-full max-w-md">
        <label class="label" for="alasan">{$t('surat.detail.cancel_reason')}</label>
        <input id="alasan" class="input" maxlength="300" bind:value={alasan} required />
      </div>
      <button class="btn-primary">{$t('surat.detail.cancel_confirm')}</button>
      <button type="button" class="btn-default" onclick={() => (cancelling = false)}>{$t('common.cancel')}</button>
    </form>
  {/if}

  <DocumentFrame bind:this={frame} dokumen={d.dokumen} height="80vh" title={d.template_nama} />
{/if}
