<script lang="ts">
  import { onMount } from 'svelte';
  import { batalkanStatus, catatMasuk, catatStatus, listMutasi } from '$features/mutasi/api';
  import {
    EVENT,
    EVENT_CODES,
    EVENT_COLOR,
    STATUS_TO_EVENT,
    type EventCode,
    type MasukInput,
    type MutasiFilter,
    type MutasiRow,
    type StatusEventCode,
    type StatusInput
  } from '$features/mutasi/types';
  import { SHDK_CODES, SHDK_KEPALA } from '$features/keluarga/types';
  import KeluargaPicker from '$lib/components/KeluargaPicker.svelte';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import { today } from '$lib/utils/date';

  type Mode = 'lahir' | 'pindah_masuk' | 'status' | null;
  const ev = (c: number): MessageKey => `event.${c}` as MessageKey;
  const shdk = (c: number): MessageKey => `shdk.${c}` as MessageKey;
  const CAUSES = ['natural', 'epidemic', 'accident', 'crime', 'suicide', 'other'] as const;
  const STATUS_EVENTS: StatusEventCode[] = [EVENT.MATI, EVENT.PINDAH_KELUAR, EVENT.HILANG, EVENT.PERGI];
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  const newMasuk = (): MasukInput => ({
    jenis: 'lahir', nik: '', nama: '', jenis_kelamin: 'L', tempat_lahir: '', tanggal_lahir: '', nama_ayah: '', nama_ibu: '', alamat: '',
    tgl_peristiwa: today(), catatan: '', keluarga_id: 0, hubungan_keluarga: 4, detail: {}
  });
  const newStatus = (): StatusInput => ({
    penduduk_id: 0, kode_peristiwa: EVENT.MATI, tgl_peristiwa: today(), tgl_lapor: today(), catatan: '', detail: {}
  });

  let rows = $state<MutasiRow[]>([]);
  let total = $state(0);
  let size = $state(20);
  let f = $state<MutasiFilter>({ page: 1, kode: 0, dari: '', sampai: '', cari: '' });
  let error = $state('');
  let mode = $state<Mode>(null);
  let masuk = $state<MasukInput>(newMasuk());
  let st = $state<StatusInput>(newStatus());
  let pickerKey = $state(0);

  async function muat() {
    const r = await listMutasi(f);
    rows = r.data;
    total = r.total;
    size = r.size;
  }
  onMount(muat);

  function cariData(e: SubmitEvent) {
    e.preventDefault();
    f.page = 1;
    muat();
  }

  function buka(m: Exclude<Mode, null>) {
    error = '';
    mode = m;
    masuk = { ...newMasuk(), jenis: m === 'pindah_masuk' ? 'pindah_masuk' : 'lahir' };
    st = newStatus();
    pickerKey++;
  }

  async function simpanMasuk(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    if (masuk.jenis === 'lahir') masuk.tgl_peristiwa = masuk.tanggal_lahir;
    try {
      await catatMasuk(masuk);
      mode = null;
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  async function simpanStatus(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    if (!st.penduduk_id) {
      error = tr('mutasi.pick_resident');
      return;
    }
    try {
      await catatStatus(st);
      mode = null;
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  async function batal(r: MutasiRow) {
    if (!confirm(tr('mutasi.confirm_undo', { event: tr(ev(r.kode_peristiwa)), name: r.nama }))) return;
    error = '';
    try {
      await batalkanStatus(r.penduduk_id);
      await muat();
    } catch (err) {
      error = msg(err);
    }
  }

  // Ringkasan detail: sebab kematian diterjemahkan, nilai lain ditampilkan apa adanya.
  const ringkas = (tt: (k: MessageKey) => string, r: MutasiRow) =>
    Object.entries(r.detail ?? {})
      .map(([k, v]) => (k === 'sebab' && (CAUSES as readonly string[]).includes(v) ? tt(`cause.${v}` as MessageKey) : v))
      .join(' · ');

  const bisaBatal = (r: MutasiRow) => STATUS_TO_EVENT[r.status_dasar] === r.kode_peristiwa;
  const asEvent = (c: number) => c as EventCode;

  const jkOptions = $derived([{ value: 'L', label: $t('sex.L') }, { value: 'P', label: $t('sex.P') }]);
  const shdkOptions = $derived(SHDK_CODES.map((c) => ({ value: c, label: $t(shdk(c)) })));
  const statusEventOptions = $derived(STATUS_EVENTS.map((c) => ({ value: c, label: $t(ev(c)) })));
  const causeOptions = $derived(CAUSES.map((c) => ({ value: c, label: $t(`cause.${c}` as MessageKey) })));
  const eventOptions = $derived([{ value: 0, label: $t('mutasi.all_events') }, ...EVENT_CODES.map((c) => ({ value: c, label: $t(ev(c)) }))]);
</script>

<div class="card">
  <div class="card-header flex-wrap gap-2">
    <h3 class="text-lg font-medium">{$t('mutasi.title')}</h3>
    <div class="ml-auto flex flex-wrap gap-2">
      <button class="btn-default" onclick={() => buka('lahir')}><i class="fas fa-baby"></i> {$t('mutasi.birth')}</button>
      <button class="btn-default" onclick={() => buka('pindah_masuk')}><i class="fas fa-sign-in-alt"></i> {$t('mutasi.move_in')}</button>
      <button class="btn-primary" onclick={() => buka('status')}><i class="fas fa-plus"></i> {$t('mutasi.record')}</button>
    </div>
  </div>
  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}

    {#if mode === 'lahir' || mode === 'pindah_masuk'}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpanMasuk}>
        <h4 class="mb-3 font-medium">{mode === 'lahir' ? $t('mutasi.form_birth') : $t('mutasi.form_move_in')}</h4>
        <div class="grid gap-3 md:grid-cols-3">
          <div><label class="label" for="m-nik">{$t('penduduk.nik')}</label><input id="m-nik" class="input" maxlength="16" bind:value={masuk.nik} required /></div>
          <div><label class="label" for="m-nama">{$t('penduduk.name')}</label><input id="m-nama" class="input" bind:value={masuk.nama} required /></div>
          <div>
            <label class="label" for="m-jk">{$t('penduduk.sex')}</label>
            <Select id="m-jk" required options={jkOptions} bind:value={masuk.jenis_kelamin} />
          </div>
          <div><label class="label" for="m-tl">{$t('penduduk.pob')}</label><input id="m-tl" class="input" bind:value={masuk.tempat_lahir} /></div>
          <div><label class="label" for="m-tgl">{$t('penduduk.dob')}</label><DatePicker id="m-tgl" bind:value={masuk.tanggal_lahir} max={today()} required /></div>
          {#if mode === 'pindah_masuk'}
            <div><label class="label" for="m-tp">{$t('mutasi.move_in_date')}</label><DatePicker id="m-tp" bind:value={masuk.tgl_peristiwa} max={today()} required /></div>
            <div><label class="label" for="m-asal">{$t('mutasi.origin')}</label><input id="m-asal" class="input" bind:value={masuk.detail.alamat_asal} /></div>
            <div><label class="label" for="m-maksud">{$t('mutasi.purpose')}</label><input id="m-maksud" class="input" bind:value={masuk.detail.maksud_tujuan_kedatangan} /></div>
          {:else}
            <div><label class="label" for="m-tempat">{$t('mutasi.birth_place')}</label><input id="m-tempat" class="input" bind:value={masuk.detail.tempat_dilahirkan} placeholder={$t('mutasi.birth_place_ph')} /></div>
            <div><label class="label" for="m-ayah">{$t('mutasi.father')}</label><input id="m-ayah" class="input" bind:value={masuk.nama_ayah} /></div>
            <div><label class="label" for="m-ibu">{$t('mutasi.mother')}</label><input id="m-ibu" class="input" bind:value={masuk.nama_ibu} /></div>
          {/if}
          <div class="md:col-span-2">
            <span class="label">{$t('mutasi.join_family')}</span>
            {#key pickerKey}
              <KeluargaPicker onpilih={(k) => (masuk.keluarga_id = k.id)} onhapus={() => (masuk.keluarga_id = 0)} />
            {/key}
          </div>
          {#if masuk.keluarga_id}
            <div>
              <label class="label" for="m-shdk">{$t('mutasi.relationship')}</label>
              <Select id="m-shdk" required options={shdkOptions.filter((o) => o.value !== SHDK_KEPALA)} bind:value={masuk.hubungan_keluarga} />
            </div>
          {/if}
          <div class="md:col-span-3"><label class="label" for="m-cat">{$t('common.note')}</label><input id="m-cat" class="input" bind:value={masuk.catatan} /></div>
        </div>
        <div class="mt-4 flex gap-2">
          <button class="btn-success">{$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => (mode = null)}>{$t('common.cancel')}</button>
        </div>
      </form>
    {/if}

    {#if mode === 'status'}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpanStatus}>
        <h4 class="mb-3 font-medium">{$t('mutasi.form_event')}</h4>
        <div class="grid gap-3 md:grid-cols-3">
          <div class="md:col-span-2">
            <span class="label">{$t('mutasi.resident')}</span>
            {#key pickerKey}<PendudukPicker lepas={false} onpilih={(p) => (st.penduduk_id = p.id)} />{/key}
          </div>
          <div>
            <label class="label" for="s-kode">{$t('mutasi.event')}</label>
            <Select id="s-kode" required options={statusEventOptions} bind:value={st.kode_peristiwa} onchange={() => (st.detail = {})} />
          </div>
          <div><label class="label" for="s-tgl">{$t('mutasi.event_date')}</label><DatePicker id="s-tgl" bind:value={st.tgl_peristiwa} max={today()} required /></div>
          <div><label class="label" for="s-lapor">{$t('mutasi.report_date')}</label><DatePicker id="s-lapor" bind:value={st.tgl_lapor} max={today()} /></div>
          {#if st.kode_peristiwa === EVENT.MATI}
            <div><label class="label" for="s-di">{$t('mutasi.died_at')}</label><input id="s-di" class="input" bind:value={st.detail.meninggal_di} /></div>
            <div><label class="label" for="s-jam">{$t('mutasi.time')}</label><input id="s-jam" type="time" class="input" bind:value={st.detail.jam_mati} /></div>
            <div>
              <label class="label" for="s-sebab">{$t('mutasi.cause')}</label>
              <Select id="s-sebab" options={causeOptions} bind:value={st.detail.sebab} />
            </div>
            <div><label class="label" for="s-akta">{$t('mutasi.death_no')}</label><input id="s-akta" class="input" bind:value={st.detail.akta_mati} /></div>
          {:else if st.kode_peristiwa === EVENT.PINDAH_KELUAR || st.kode_peristiwa === EVENT.PERGI}
            <div class="md:col-span-2"><label class="label" for="s-tuju">{$t('mutasi.destination')}</label><input id="s-tuju" class="input" bind:value={st.detail.alamat_tujuan} /></div>
          {/if}
          <div class="md:col-span-3"><label class="label" for="s-cat">{$t('common.note')}</label><input id="s-cat" class="input" bind:value={st.catatan} /></div>
        </div>
        <p class="mt-2 text-xs text-gray-500">{$t('mutasi.head_warning')}</p>
        <div class="mt-3 flex gap-2">
          <button class="btn-success">{$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => (mode = null)}>{$t('common.cancel')}</button>
        </div>
      </form>
    {/if}

    <form class="mb-4 flex flex-wrap items-end gap-2" onsubmit={cariData}>
      <div class="w-48"><Select options={eventOptions} required aria-label={$t('mutasi.event')} bind:value={f.kode} /></div>
      <DatePicker class="w-40" bind:value={f.dari} aria-label={$t('common.from')} />
      <DatePicker class="w-40" bind:value={f.sampai} aria-label={$t('common.to')} />
      <input class="input !w-56" placeholder={$t('penduduk.search_ph')} bind:value={f.cari} />
      <button class="btn-default">{$t('common.search')}</button>
    </form>

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('mutasi.col_event_date')}</th><th class="border-b p-2">{$t('mutasi.event')}</th><th class="border-b p-2">{$t('penduduk.nik')}</th>
            <th class="border-b p-2">{$t('penduduk.name')}</th><th class="border-b p-2">{$t('mutasi.col_info')}</th><th class="border-b p-2">{$t('mutasi.col_report')}</th><th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as r (r.id)}
            <tr class="hover:bg-gray-50">
              <td class="whitespace-nowrap border-b p-2">{r.tgl_peristiwa}</td>
              <td class="border-b p-2"><span class="rounded px-2 py-0.5 text-xs {EVENT_COLOR[asEvent(r.kode_peristiwa)]}">{$t(ev(r.kode_peristiwa))}</span></td>
              <td class="border-b p-2">{r.nik}</td><td class="border-b p-2">{r.nama}</td>
              <td class="border-b p-2 text-gray-600">{ringkas($t, r)}{r.catatan ? ' — ' + r.catatan : ''}</td>
              <td class="whitespace-nowrap border-b p-2">{r.tgl_lapor}</td>
              <td class="border-b p-2 text-right">
                {#if bisaBatal(r)}<button class="btn-default !py-0.5 text-red-600" onclick={() => batal(r)}><i class="fas fa-undo"></i> {$t('mutasi.undo')}</button>{/if}
              </td>
            </tr>
          {:else}
            <tr><td colspan="7" class="p-4 text-center text-gray-500">{$t('mutasi.empty')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  <Pagination page={f.page} {total} {size} onchange={(p) => { f.page = p; muat(); }} />
</div>
