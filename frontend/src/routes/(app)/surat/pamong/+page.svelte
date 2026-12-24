<script lang="ts">
  import { onMount } from 'svelte';
  import { createPamong, deletePamong, listPamong, updatePamong } from '$features/surat/api';
  import SuratTabs from '$features/surat/components/SuratTabs.svelte';
  import type { Pamong, PamongInput } from '$features/surat/types';
  import { t, tr } from '$lib/i18n';
  import { level } from '$lib/stores/me';

  interface Form extends PamongInput {
    id?: number;
  }
  const kosong = (): Form => ({ nama: '', jabatan: '', nip: '', urut: 0, aktif: true });

  let rows = $state<Pamong[]>([]);
  let form = $state<Form | null>(null);
  let error = $state('');
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  const muat = async () => (rows = await listPamong());
  onMount(() => muat().catch((e) => (error = msg(e))));

  async function run(fn: () => Promise<unknown>, done?: () => void) {
    error = '';
    try {
      await fn();
      done?.();
    } catch (e) {
      error = msg(e);
    }
  }

  const simpan = (e: SubmitEvent) => {
    e.preventDefault();
    if (!form) return;
    const { id, ...input } = form;
    run(async () => {
      if (id) await updatePamong(id, input);
      else await createPamong(input);
      await muat();
    }, () => (form = null));
  };

  const hapus = (p: Pamong) =>
    confirm(tr('surat.off.confirm_delete', { name: p.nama })) &&
    run(async () => {
      await deletePamong(p.id);
      await muat();
    });
</script>

<SuratTabs />
<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('surat.off.title')}</h3>
    {#if $level('surat') >= 2}<button class="btn-primary ml-auto" onclick={() => (form = kosong())}><i class="fas fa-plus"></i> {$t('common.add')}</button>{/if}
  </div>
  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if form}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpan}>
        <div class="grid gap-3 md:grid-cols-4">
          <div><label class="label" for="p-nama">{$t('pengguna.name')}</label><input id="p-nama" class="input" maxlength="100" bind:value={form.nama} required /></div>
          <div><label class="label" for="p-jab">{$t('surat.off.position')}</label><input id="p-jab" class="input" maxlength="100" bind:value={form.jabatan} required /></div>
          <div><label class="label" for="p-nip">{$t('surat.off.nip')}</label><input id="p-nip" class="input" maxlength="30" bind:value={form.nip} /></div>
          <div><label class="label" for="p-urut">{$t('surat.off.order')}</label><input id="p-urut" type="number" min="0" max="999" class="input" bind:value={form.urut} /></div>
        </div>
        {#if form.id}<label class="mt-3 flex items-center gap-2 text-sm"><input type="checkbox" bind:checked={form.aktif} /> {$t('pengguna.active')}</label>{/if}
        <div class="mt-4 flex gap-2">
          <button class="btn-success">{$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => (form = null)}>{$t('common.cancel')}</button>
        </div>
      </form>
    {/if}
    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr><th class="border-b p-2">{$t('pengguna.name')}</th><th class="border-b p-2">{$t('surat.off.position')}</th><th class="border-b p-2">{$t('surat.off.nip')}</th><th class="border-b p-2">{$t('pengguna.status')}</th><th class="border-b p-2"></th></tr>
        </thead>
        <tbody>
          {#each rows as p (p.id)}
            <tr class="hover:bg-gray-50">
              <td class="border-b p-2">{p.nama}</td><td class="border-b p-2">{p.jabatan}</td><td class="border-b p-2">{p.nip || '—'}</td>
              <td class="border-b p-2"><span class="rounded px-2 py-0.5 text-xs {p.aktif ? 'bg-green-100 text-green-800' : 'bg-gray-200 text-gray-700'}">{p.aktif ? $t('pengguna.active') : $t('pengguna.inactive')}</span></td>
              <td class="whitespace-nowrap border-b p-2 text-right">
                {#if $level('surat') >= 2}<button class="btn-default !py-0.5" onclick={() => (form = { ...p })} aria-label={$t('common.edit')}><i class="fas fa-pen"></i></button>{/if}
                {#if $level('surat') >= 3}<button class="btn-default !py-0.5 text-red-600" onclick={() => hapus(p)} aria-label={$t('common.delete')}><i class="fas fa-trash"></i></button>{/if}
              </td>
            </tr>
          {:else}
            <tr><td colspan="5" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
</div>
