<script lang="ts">
  import { onMount } from 'svelte';
  import {
    berhentiAnggota,
    getStruktur,
    hapusAnggota,
    hapusUnit,
    tambahAnggota,
    tambahUnit,
    ubahAnggota,
    ubahUnit,
    type Anggota,
    type Struktur,
    type Unit
  } from '$features/struktur/api';
  import BaganStruktur from '$features/struktur/components/BaganStruktur.svelte';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import { t, tr } from '$lib/i18n';
  import { level } from '$lib/stores/me';

  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const bisaUbah = $derived($level('struktur') >= 2);
  const bisaHapus = $derived($level('struktur') >= 3);

  let data = $state<Struktur>({ unit: [], anggota: [] });
  let riwayat = $state(false);
  let error = $state('');
  let info = $state('');
  let busy = $state(false);

  // Form aktif: unit (tambah/ubah) atau anggota (tambah/ubah). Hanya satu dibuka sekaligus.
  type FormUnit = { kind: 'unit'; id: number; parent_id: number; nama: string; jenis: string; keterangan: string; urut: number; aktif: boolean };
  type FormAnggota = { kind: 'anggota'; id: number; unit_id: number; penduduk_id: number; nama: string; jabatan: string; urut: number; initial: string };
  let form = $state<FormUnit | FormAnggota | null>(null);

  const anak = $derived.by(() => {
    const m = new Map<number, Unit[]>();
    for (const u of data.unit) m.set(u.parent_id, [...(m.get(u.parent_id) ?? []), u]);
    return m;
  });
  const anggotaDi = $derived.by(() => {
    const m = new Map<number, Anggota[]>();
    for (const a of data.anggota) m.set(a.unit_id, [...(m.get(a.unit_id) ?? []), a]);
    return m;
  });

  /** Daftar unit bertingkat untuk pilihan induk; unit yang sedang diubah beserta turunannya dikecualikan. */
  const pilihanInduk = $derived.by(() => {
    const out: { id: number; label: string }[] = [];
    const lewat = form?.kind === 'unit' ? form.id : 0;
    const jalan = (parent: number, dalam: number) => {
      for (const u of anak.get(parent) ?? []) {
        if (u.id === lewat) continue;
        out.push({ id: u.id, label: '— '.repeat(dalam) + u.nama });
        jalan(u.id, dalam + 1);
      }
    };
    jalan(0, 0);
    return out;
  });

  async function muat() {
    try {
      data = await getStruktur(riwayat);
      error = '';
    } catch (e) {
      error = msg(e);
    }
  }
  async function jalankan(fn: () => Promise<unknown>, ok: string) {
    busy = true;
    error = info = '';
    try {
      await fn();
      info = ok;
      form = null;
      await muat();
    } catch (e) {
      error = msg(e);
    }
    busy = false;
  }

  // Tab ditentukan dari jenis unit tingkat atas: "RW" -> tab RW, "RT" -> tab RT, selain itu -> tab Desa.
  type Tab = 'desa' | 'rw' | 'rt';
  let tab = $state<Tab>('desa');
  let tampilan = $state<'bagan' | 'daftar'>('bagan');
  const tabDari = (u: Unit): Tab => (u.jenis.trim().toUpperCase() === 'RW' ? 'rw' : u.jenis.trim().toUpperCase() === 'RT' ? 'rt' : 'desa');
  const tabs: { id: Tab; label: 'struktur.tab_desa' | 'struktur.tab_rw' | 'struktur.tab_rt' }[] = [
    { id: 'desa', label: 'struktur.tab_desa' },
    { id: 'rw', label: 'struktur.tab_rw' },
    { id: 'rt', label: 'struktur.tab_rt' }
  ];
  const akar = $derived((anak.get(0) ?? []).filter((u) => tabDari(u) === tab));
  const jumlahTab = (k: Tab) => (anak.get(0) ?? []).filter((u) => tabDari(u) === k).length;
  const jenisAkar = () => (tab === 'rw' ? 'RW' : tab === 'rt' ? 'RT' : 'Pengurus');

  const unitBaru = (parent_id: number): FormUnit => ({ kind: 'unit', id: 0, parent_id, nama: '', jenis: parent_id ? 'Seksi' : jenisAkar(), keterangan: '', urut: 0, aktif: true });
  const ubahUnitForm = (u: Unit): FormUnit => ({ kind: 'unit', ...u });
  const anggotaBaru = (unit_id: number): FormAnggota => ({ kind: 'anggota', id: 0, unit_id, penduduk_id: 0, nama: '', jabatan: 'Anggota', urut: 0, initial: '' });
  const ubahAnggotaForm = (a: Anggota): FormAnggota => ({ kind: 'anggota', id: a.id, unit_id: a.unit_id, penduduk_id: a.penduduk_id, nama: a.nama, jabatan: a.jabatan, urut: a.urut, initial: a.nama });

  function simpan() {
    const f = form;
    if (!f) return;
    if (f.kind === 'unit') {
      const { kind: _k, id, ...b } = f;
      return jalankan(() => (id ? ubahUnit(id, b) : tambahUnit(b)), tr('struktur.saved'));
    }
    const { kind: _k, id, initial: _i, ...b } = f;
    return jalankan(() => (id ? ubahAnggota(id, b) : tambahAnggota(b)), tr('struktur.saved'));
  }
  const berhenti = (a: Anggota) => confirm(tr('struktur.confirm_end', { name: a.nama })) && jalankan(() => berhentiAnggota(a.id), tr('struktur.ended'));
  const hapusA = (a: Anggota) => confirm(tr('struktur.confirm_delete_member', { name: a.nama })) && jalankan(() => hapusAnggota(a.id), tr('struktur.deleted'));
  const hapusU = (u: Unit) => confirm(tr('struktur.confirm_delete_unit', { name: u.nama })) && jalankan(() => hapusUnit(u.id), tr('struktur.deleted'));

  onMount(muat);
</script>

{#snippet node(u: Unit, dalam: number)}
  <li class="mt-2">
    <div class="rounded border border-gray-200 {u.aktif ? 'bg-white' : 'bg-gray-50 text-gray-400'}">
      <div class="flex flex-wrap items-center gap-2 border-b border-gray-100 px-3 py-2">
        <span class="rounded bg-gray-100 px-1.5 py-0.5 text-xs text-gray-600">{u.jenis}</span>
        <span class="font-medium">{u.nama}</span>
        {#if !u.aktif}<span class="text-xs">({$t('struktur.inactive')})</span>{/if}
        {#if u.keterangan}<span class="text-xs text-gray-500">— {u.keterangan}</span>{/if}
        {#if bisaUbah}
          <span class="ml-auto flex flex-wrap gap-1">
            <button class="btn-default" onclick={() => (form = anggotaBaru(u.id))}><i class="fas fa-user-plus"></i> {$t('struktur.add_member')}</button>
            <button class="btn-default" onclick={() => (form = unitBaru(u.id))}><i class="fas fa-plus"></i> {$t('struktur.add_sub')}</button>
            <button class="btn-default" aria-label={$t('common.edit')} onclick={() => (form = ubahUnitForm(u))}><i class="fas fa-edit"></i></button>
            {#if bisaHapus}<button class="btn-default" aria-label={$t('common.delete')} onclick={() => hapusU(u)}><i class="fas fa-trash"></i></button>{/if}
          </span>
        {/if}
      </div>
      {#if anggotaDi.get(u.id)?.length}
        <ul class="divide-y divide-gray-100 text-sm">
          {#each anggotaDi.get(u.id) ?? [] as a (a.id)}
            <li class="flex flex-wrap items-center gap-2 px-3 py-1.5 {a.selesai ? 'text-gray-400' : ''}">
              <span class="w-40 shrink-0 text-gray-500">{a.jabatan}</span>
              <span class={a.selesai ? 'line-through' : ''}>{a.nama}</span>
              {#if a.penduduk_id}<a class="text-xs text-primary" href="/penduduk/{a.penduduk_id}" aria-label={$t('struktur.resident')}><i class="fas fa-id-card"></i></a>{/if}
              {#if a.selesai}<span class="text-xs">{$t('struktur.until', { date: a.selesai })}</span>{/if}
              {#if bisaUbah && !a.selesai}
                <span class="ml-auto flex gap-1">
                  <button class="btn-default" aria-label={$t('common.edit')} onclick={() => (form = ubahAnggotaForm(a))}><i class="fas fa-edit"></i></button>
                  <button class="btn-default" onclick={() => berhenti(a)}><i class="fas fa-user-minus"></i> {$t('struktur.end')}</button>
                </span>
              {:else if bisaHapus}
                <button class="btn-default ml-auto" aria-label={$t('common.delete')} onclick={() => hapusA(a)}><i class="fas fa-trash"></i></button>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </div>
    {#if anak.get(u.id)?.length}
      <ul class="ml-4 border-l border-gray-200 pl-3 md:ml-6">
        {#each anak.get(u.id) ?? [] as c (c.id)}{@render node(c, dalam + 1)}{/each}
      </ul>
    {/if}
  </li>
{/snippet}

<div class="card">
  <div class="card-header flex flex-wrap items-center gap-2">
    <h3 class="text-lg font-medium">{$t('struktur.title')}</h3>
    <label class="ml-auto flex items-center gap-1 text-sm text-gray-600">
      <input type="checkbox" bind:checked={riwayat} onchange={muat} /> {$t('struktur.show_history')}
    </label>
    {#if bisaUbah}<button class="btn-primary" onclick={() => (form = unitBaru(0))}><i class="fas fa-plus"></i> {$t('struktur.add_root')}</button>{/if}
  </div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-500">{$t('struktur.hint')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-800">{info}</div>{/if}

    {#if form}
      <form class="mb-5 grid gap-2 rounded border border-gray-200 bg-gray-50 p-3 md:grid-cols-2" onsubmit={(e) => (e.preventDefault(), simpan())}>
        {#if form.kind === 'unit'}
          <div class="md:col-span-2 font-medium">{form.id ? $t('struktur.edit_unit') : $t('struktur.new_unit')}</div>
          <div>
            <label class="label" for="su-nama">{$t('struktur.name')}</label>
            <input id="su-nama" class="input" required maxlength="100" bind:value={form.nama} />
          </div>
          <div>
            <label class="label" for="su-jenis">{$t('struktur.kind')}</label>
            <input id="su-jenis" class="input" list="su-jenis-list" required maxlength="40" bind:value={form.jenis} />
            <datalist id="su-jenis-list"><option value="Pengurus"></option><option value="Seksi"></option><option value="Bidang"></option><option value="Koordinator"></option></datalist>
          </div>
          <div>
            <label class="label" for="su-induk">{$t('struktur.parent')}</label>
            <select id="su-induk" class="input" bind:value={form.parent_id}>
              <option value={0}>{$t('struktur.top_level')}</option>
              {#each pilihanInduk as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
            </select>
          </div>
          <div>
            <label class="label" for="su-urut">{$t('struktur.order')}</label>
            <input id="su-urut" class="input" type="number" min="0" bind:value={form.urut} />
          </div>
          <div class="md:col-span-2">
            <label class="label" for="su-ket">{$t('struktur.note')}</label>
            <input id="su-ket" class="input" maxlength="500" bind:value={form.keterangan} />
          </div>
          {#if form.id}
            <label class="flex items-center gap-2 text-sm"><input type="checkbox" bind:checked={form.aktif} /> {$t('struktur.active')}</label>
          {/if}
        {:else}
          <div class="md:col-span-2 font-medium">{form.id ? $t('struktur.edit_member') : $t('struktur.new_member')}</div>
          <div class="md:col-span-2">
            <span class="label">{$t('struktur.resident')}</span>
            {#key form.id}
              <PendudukPicker
                lepas={false}
                status="hidup"
                initial={form.initial}
                placeholder={$t('struktur.resident_ph')}
                onpilih={(p) => form?.kind === 'anggota' && ((form.penduduk_id = p.id), (form.nama = p.nama))}
                onhapus={() => form?.kind === 'anggota' && (form.penduduk_id = 0)}
              />
            {/key}
          </div>
          <div>
            <label class="label" for="sa-nama">{$t('struktur.name')}</label>
            <input id="sa-nama" class="input" required maxlength="100" bind:value={form.nama} />
          </div>
          <div>
            <label class="label" for="sa-jabatan">{$t('struktur.position')}</label>
            <input id="sa-jabatan" class="input" list="sa-jabatan-list" required maxlength="60" bind:value={form.jabatan} />
            <datalist id="sa-jabatan-list"><option value="Ketua"></option><option value="Wakil Ketua"></option><option value="Sekretaris"></option><option value="Bendahara"></option><option value="Koordinator"></option><option value="Anggota"></option></datalist>
          </div>
          <div>
            <label class="label" for="sa-unit">{$t('struktur.unit')}</label>
            <select id="sa-unit" class="input" bind:value={form.unit_id}>
              {#each pilihanInduk as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
            </select>
          </div>
          <div>
            <label class="label" for="sa-urut">{$t('struktur.order')}</label>
            <input id="sa-urut" class="input" type="number" min="0" bind:value={form.urut} />
          </div>
        {/if}
        <div class="flex gap-2 md:col-span-2">
          <button class="btn-primary" disabled={busy}><i class="fas fa-save"></i> {$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => (form = null)}>{$t('common.cancel')}</button>
        </div>
      </form>
    {/if}

    <div class="mb-3 flex gap-1 border-b border-gray-200" role="tablist">
      {#each tabs as k (k.id)}
        <button
          type="button"
          role="tab"
          aria-selected={tab === k.id}
          class="-mb-px border-b-2 px-4 py-2 text-sm {tab === k.id ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-500 hover:text-gray-700'}"
          onclick={() => (tab = k.id)}
        >
          {$t(k.label)} <span class="ml-1 rounded-full bg-gray-100 px-1.5 text-xs text-gray-600">{jumlahTab(k.id)}</span>
        </button>
      {/each}
    </div>

    <div class="mb-3 flex gap-1">
      <button type="button" class={tampilan === 'bagan' ? 'btn-primary' : 'btn-default'} onclick={() => (tampilan = 'bagan')}><i class="fas fa-sitemap"></i> Bagan</button>
      <button type="button" class={tampilan === 'daftar' ? 'btn-primary' : 'btn-default'} onclick={() => (tampilan = 'daftar')}><i class="fas fa-list"></i> Daftar{bisaUbah ? ' / Ubah' : ''}</button>
    </div>

    {#if akar.length && tampilan === 'bagan'}
      <BaganStruktur {akar} {anak} {anggotaDi} />
    {:else if akar.length}
      <ul>{#each akar as u (u.id)}{@render node(u, 0)}{/each}</ul>
    {:else}
      <p class="py-6 text-center text-gray-500">{$t('struktur.empty')}</p>
    {/if}
  </div>
</div>
