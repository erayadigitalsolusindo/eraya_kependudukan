<script lang="ts">
  import { onMount } from 'svelte';
  import {
    ajukanPermohonan,
    KELOMPOK,
    listPermohonan,
    selesaikanPermohonan,
    tambahMaster,
    tolakPermohonan,
    ubahMaster,
    type Kelompok,
    type Permohonan,
    type PermohonanStatus
  } from '$features/master/api';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { masterData, muatRef, type MasterItem } from '$lib/pekerjaan';
  import { me } from '$lib/stores/me';

  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const kel = (k: string) => tr(`master.group.${k}` as MessageKey);
  const isSuper = $derived($me?.is_super ?? false);

  type Tab = Kelompok | 'permohonan';
  let tab = $state<Tab>('pendidikan');
  let error = $state('');
  let info = $state('');
  let busy = $state(false);

  // ---- pilihan master (Administrator platform)
  let baru = $state({ nama_id: '', nama_en: '' });
  let edit = $state<Record<number, { nama_id: string; nama_en: string; aktif: boolean; urut: number }>>({});
  const items = $derived<MasterItem[]>(tab === 'permohonan' ? [] : ($masterData[tab] ?? []));

  function mulaiEdit(it: MasterItem) {
    edit[it.kode] = { nama_id: it.nama_id, nama_en: it.nama_en, aktif: it.aktif, urut: it.urut };
  }
  async function jalankan(fn: () => Promise<unknown>, ok = '') {
    busy = true;
    error = '';
    info = '';
    try {
      await fn();
      info = ok;
    } catch (e) {
      error = msg(e);
    }
    busy = false;
  }
  const tambah = () =>
    jalankan(async () => {
      await tambahMaster(tab as Kelompok, baru);
      baru = { nama_id: '', nama_en: '' };
      await muatRef();
    }, tr('master.added'));
  const simpan = (it: MasterItem) =>
    jalankan(async () => {
      await ubahMaster(tab as Kelompok, it.kode, edit[it.kode]);
      delete edit[it.kode];
      await muatRef();
    }, tr('master.saved'));

  // ---- permohonan
  let status = $state<PermohonanStatus>('menunggu');
  let daftar = $state<Permohonan[]>([]);
  let form = $state<{ kelompok: Kelompok; nama: string; catatan: string }>({ kelompok: 'pendidikan', nama: '', catatan: '' });
  let namaId = $state<Record<number, string>>({});
  let namaEn = $state<Record<number, string>>({});
  const kelompokOptions = KELOMPOK.map((k) => ({ value: k, label: kel(k) }));

  async function muatPermohonan() {
    try {
      daftar = await listPermohonan(status);
      for (const p of daftar) {
        namaId[p.id] ??= p.nama;
        namaEn[p.id] ??= p.nama;
      }
    } catch (e) {
      error = msg(e);
    }
  }
  function pilihStatus(s: PermohonanStatus) {
    status = s;
    muatPermohonan();
  }
  const ajukan = () =>
    jalankan(async () => {
      await ajukanPermohonan(form);
      form = { ...form, nama: '', catatan: '' };
      await muatPermohonan();
    }, tr('master.requested'));
  const selesai = (p: Permohonan, tambahkan: boolean) =>
    jalankan(async () => {
      await selesaikanPermohonan(p.id, tambahkan ? { nama_id: namaId[p.id], nama_en: namaEn[p.id] } : {});
      await Promise.all([muatPermohonan(), muatRef()]);
    }, tr('master.done'));
  const tolak = (p: Permohonan) => {
    const alasan = prompt(tr('master.reject_reason'), '');
    if (alasan === null) return;
    return jalankan(async () => {
      await tolakPermohonan(p.id, alasan);
      await muatPermohonan();
    }, tr('master.rejected'));
  };

  function pilihTab(x: Tab) {
    tab = x;
    error = info = '';
    if (x === 'permohonan') muatPermohonan();
  }
  onMount(() => {
    muatRef();
    // Administrator desa hanya mengajukan permohonan; langsung ke tab itu.
    if (!isSuper) pilihTab('permohonan');
  });
</script>

<div class="card">
  <div class="card-header"><h3 class="text-lg font-medium">{$t('master.title')}</h3></div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-500">{isSuper ? $t('master.hint_super') : $t('master.hint_desa')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-800">{info}</div>{/if}

    <div class="mb-4 flex flex-wrap gap-1 border-b border-gray-200">
      {#if isSuper}
        {#each KELOMPOK as k (k)}
          <button class="-mb-px border-b-2 px-3 py-1.5 text-sm {tab === k ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-500 hover:text-gray-700'}" onclick={() => pilihTab(k)}>{kel(k)}</button>
        {/each}
      {/if}
      <button class="-mb-px border-b-2 px-3 py-1.5 text-sm {tab === 'permohonan' ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-500 hover:text-gray-700'}" onclick={() => pilihTab('permohonan')}>
        <i class="fas fa-inbox"></i> {$t('master.requests')}
      </button>
    </div>

    {#if tab !== 'permohonan'}
      <form class="mb-4 grid gap-2 md:grid-cols-[1fr_1fr_auto]" onsubmit={(e) => (e.preventDefault(), tambah())}>
        <input class="input" required maxlength="120" placeholder={$t('master.name_id')} aria-label={$t('master.name_id')} bind:value={baru.nama_id} />
        <input class="input" maxlength="120" placeholder={$t('master.name_en_ph')} aria-label={$t('master.name_en')} bind:value={baru.nama_en} />
        <button class="btn-primary" disabled={busy}><i class="fas fa-plus"></i> {$t('master.add')}</button>
      </form>
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-left text-xs uppercase text-gray-500">
            <tr><th class="py-2 pr-3">{$t('master.code')}</th><th class="py-2 pr-3">{$t('master.name_id')}</th><th class="py-2 pr-3">{$t('master.name_en')}</th><th class="py-2 pr-3">{$t('master.order')}</th><th class="py-2 pr-3">{$t('master.active')}</th><th></th></tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            {#each items as it (it.kode)}
              <tr class={it.aktif ? '' : 'text-gray-400'}>
                <td class="py-2 pr-3 font-mono">{it.kode}</td>
                {#if edit[it.kode]}
                  <td class="py-2 pr-3"><input class="input" maxlength="120" aria-label={$t('master.name_id')} bind:value={edit[it.kode].nama_id} /></td>
                  <td class="py-2 pr-3"><input class="input" maxlength="120" aria-label={$t('master.name_en')} bind:value={edit[it.kode].nama_en} /></td>
                  <td class="py-2 pr-3"><input class="input w-20" type="number" min="0" aria-label={$t('master.order')} bind:value={edit[it.kode].urut} /></td>
                  <td class="py-2 pr-3"><input type="checkbox" aria-label={$t('master.active')} bind:checked={edit[it.kode].aktif} /></td>
                  <td class="py-2 text-right whitespace-nowrap">
                    <button class="btn-primary" disabled={busy} onclick={() => simpan(it)}><i class="fas fa-save"></i> {$t('common.save')}</button>
                    <button class="btn-default" onclick={() => delete edit[it.kode]}>{$t('common.cancel')}</button>
                  </td>
                {:else}
                  <td class="py-2 pr-3">{it.nama_id}</td>
                  <td class="py-2 pr-3">{it.nama_en}</td>
                  <td class="py-2 pr-3">{it.urut}</td>
                  <td class="py-2 pr-3">{it.aktif ? $t('common.yes') : $t('common.no')}</td>
                  <td class="py-2 text-right"><button class="btn-default" onclick={() => mulaiEdit(it)}><i class="fas fa-edit"></i> {$t('common.edit')}</button></td>
                {/if}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else}
      {#if !isSuper}
        <form class="mb-5 grid gap-2 rounded border border-gray-200 p-3 md:grid-cols-2" onsubmit={(e) => (e.preventDefault(), ajukan())}>
          <div>
            <label class="label" for="mp-kel">{$t('master.group')}</label>
            <Select id="mp-kel" required options={kelompokOptions} bind:value={form.kelompok} />
          </div>
          <div>
            <label class="label" for="mp-nama">{$t('master.requested_name')}</label>
            <input id="mp-nama" class="input" required minlength="2" maxlength="120" bind:value={form.nama} />
          </div>
          <div class="md:col-span-2">
            <label class="label" for="mp-cat">{$t('master.note')}</label>
            <textarea id="mp-cat" class="input" rows="2" maxlength="500" bind:value={form.catatan}></textarea>
          </div>
          <div class="md:col-span-2"><button class="btn-primary" disabled={busy}><i class="fas fa-paper-plane"></i> {$t('master.send_request')}</button></div>
        </form>
      {/if}

      <div class="mb-3 flex gap-1 border-b border-gray-200">
        {#each ['menunggu', 'selesai', 'ditolak'] as const as s (s)}
          <button class="-mb-px border-b-2 px-3 py-1.5 text-sm {status === s ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-500 hover:text-gray-700'}" onclick={() => pilihStatus(s)}>{$t(`master.status.${s}` as MessageKey)}</button>
        {/each}
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-left text-xs uppercase text-gray-500">
            <tr>
              {#if isSuper}<th class="py-2 pr-3">{$t('master.village')}</th>{/if}
              <th class="py-2 pr-3">{$t('master.group')}</th><th class="py-2 pr-3">{$t('master.requested_name')}</th><th class="py-2 pr-3">{$t('master.date')}</th>
              <th class="py-2"></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            {#each daftar as p (p.id)}
              <tr class="align-top">
                {#if isSuper}<td class="py-2 pr-3">{p.desa}</td>{/if}
                <td class="py-2 pr-3">{kel(p.kelompok)}</td>
                <td class="py-2 pr-3">
                  {#if isSuper && p.status === 'menunggu'}
                    <input class="input mb-1" maxlength="120" placeholder={$t('master.name_id')} aria-label={$t('master.name_id')} bind:value={namaId[p.id]} />
                    <input class="input" maxlength="120" placeholder={$t('master.name_en')} aria-label={$t('master.name_en')} bind:value={namaEn[p.id]} />
                  {:else}
                    {p.nama}
                  {/if}
                  {#if p.catatan}<div class="text-xs text-gray-500">{p.catatan}</div>{/if}
                  {#if p.alasan}<div class="text-xs text-red-600">{p.alasan}</div>{/if}
                  {#if p.status === 'selesai' && p.kode}<div class="text-xs text-green-700">{$t('master.code')} {p.kode}</div>{/if}
                </td>
                <td class="py-2 pr-3 whitespace-nowrap">{p.tanggal}</td>
                <td class="py-2 text-right whitespace-nowrap">
                  {#if isSuper && p.status === 'menunggu'}
                    <button class="btn-success" disabled={busy || !(namaId[p.id] ?? '').trim()} onclick={() => selesai(p, true)}><i class="fas fa-plus"></i> {$t('master.add_and_done')}</button>
                    <button class="btn-default" disabled={busy} onclick={() => selesai(p, false)}>{$t('master.mark_done')}</button>
                    <button class="btn-default" disabled={busy} onclick={() => tolak(p)}><i class="fas fa-times"></i> {$t('pekerjaan.reject')}</button>
                  {/if}
                </td>
              </tr>
            {:else}
              <tr><td colspan="5" class="py-6 text-center text-gray-500">{$t('pekerjaan.empty')}</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
</div>
