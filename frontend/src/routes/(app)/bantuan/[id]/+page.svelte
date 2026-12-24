<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { batalPenerima, daftarPenerima, getProgram, listPenerima, salurkan, updateProgram } from '$features/bantuan/api';
  import FotoBukti from '$features/bantuan/components/FotoBukti.svelte';
  import Jejak from '$features/bantuan/components/Jejak.svelte';
  import { BANTUAN_JENIS, BANTUAN_SASARAN, BANTUAN_SUMBER, PENERIMA_STATUS, type Penerima, type Program } from '$features/bantuan/types';
  import CurrencyInput from '$lib/components/CurrencyInput.svelte';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import KeluargaPicker from '$lib/components/KeluargaPicker.svelte';
  import Pagination from '$lib/components/Pagination.svelte';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { level } from '$lib/stores/me';
  import { downloadCsv } from '$lib/utils/csv';
  import { fmtTanggal, today } from '$lib/utils/date';
  import { rupiah } from '$lib/utils/rupiah';

  const id = page.params.id as string;
  const key = (p: string, v: string) => `${p}.${v}` as MessageKey;
  const warna: Record<string, string> = { terdaftar: 'bg-yellow-100 text-yellow-800', diterima: 'bg-green-100 text-green-800', batal: 'bg-gray-200 text-gray-600' };
  const bisaUbah = $derived($level('bantuan') >= 2);
  const bisaBatal = $derived($level('bantuan') >= 3);
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  let p = $state<Program | null>(null);
  let error = $state('');
  let info = $state('');

  // ------------------------------------------------ program
  let edit = $state(false);
  let ef = $state({ nama: '', sumber: 'pusat', jenis: 'uang', sasaran: 'keluarga', nilai: '' as number | '', bentuk: '', kuota: '' as number | '', mulai: '', selesai: '', keterangan: '', aktif: true });

  async function muatProgram() {
    try {
      p = await getProgram(id);
    } catch (e) {
      error = msg(e);
    }
  }
  function bukaEdit() {
    if (!p) return;
    ef = { nama: p.nama, sumber: p.sumber, jenis: p.jenis, sasaran: p.sasaran, nilai: p.nilai, bentuk: p.bentuk, kuota: p.kuota || '', mulai: p.mulai, selesai: p.selesai, keterangan: p.keterangan, aktif: p.aktif };
    edit = !edit;
  }
  async function simpanProgram(e: SubmitEvent) {
    e.preventDefault();
    error = info = '';
    try {
      await updateProgram(id, { ...ef, nilai: ef.nilai === '' ? 0 : ef.nilai, kuota: ef.kuota === '' ? 0 : ef.kuota } as Parameters<typeof updateProgram>[1]);
      edit = false;
      await muatProgram();
    } catch (err) {
      error = msg(err);
    }
  }

  // ------------------------------------------------ penerima
  let rows = $state<Penerima[]>([]);
  let total = $state(0);
  let size = $state(25);
  let pageNo = $state(1);
  let fStatus = $state('');
  let cari = $state('');
  let terbuka = $state<number | null>(null); // baris yang jejaknya dibuka

  async function muatPenerima() {
    try {
      const r = await listPenerima(id, { page: pageNo, status: fStatus, cari });
      rows = r.data;
      total = r.total;
      size = r.size;
    } catch (e) {
      error = msg(e);
    }
  }
  onMount(() => {
    muatProgram();
    muatPenerima();
  });

  // ------------------------------------------------ daftar penerima
  let showAdd = $state(false);
  let pilihPenduduk = $state(0);
  let pilihKeluarga = $state(0);
  let catatanAdd = $state('');
  let pickerKey = $state(0);

  async function tambah(e: SubmitEvent) {
    e.preventDefault();
    error = info = '';
    if (!p || (p.sasaran === 'penduduk' ? !pilihPenduduk : !pilihKeluarga)) {
      error = tr('bantuan.pick_first');
      return;
    }
    try {
      await daftarPenerima(id, p.sasaran === 'penduduk' ? { penduduk_id: pilihPenduduk, catatan: catatanAdd } : { keluarga_id: pilihKeluarga, catatan: catatanAdd });
      pilihPenduduk = pilihKeluarga = 0;
      catatanAdd = '';
      pickerKey++; // kosongkan kolom pencarian
      info = tr('bantuan.added');
      pageNo = 1;
      await Promise.all([muatPenerima(), muatProgram()]);
    } catch (err) {
      error = msg(err);
    }
  }

  // ------------------------------------------------ salurkan
  let salurId = $state<number | null>(null);
  let sf = $state({ tanggal: today(), jumlah: '' as number | '', catatan: '' });

  function bukaSalur(r: Penerima) {
    salurId = salurId === r.id ? null : r.id;
    sf = { tanggal: today(), jumlah: p && p.nilai > 0 ? p.nilai : '', catatan: '' };
  }
  async function simpanSalur(e: SubmitEvent, r: Penerima) {
    e.preventDefault();
    error = info = '';
    try {
      await salurkan(r.id, { tanggal: sf.tanggal, jumlah: sf.jumlah === '' ? undefined : sf.jumlah, catatan: sf.catatan });
      salurId = null;
      terbuka = r.id; // lanjut unggah foto bukti
      info = tr('bantuan.delivered_ok');
      await Promise.all([muatPenerima(), muatProgram()]);
    } catch (err) {
      error = msg(err);
    }
  }

  async function batal(r: Penerima) {
    const alasan = prompt(tr('bantuan.cancel_prompt'));
    if (!alasan?.trim()) return;
    error = info = '';
    try {
      await batalPenerima(r.id, alasan.trim());
      await Promise.all([muatPenerima(), muatProgram()]);
    } catch (err) {
      error = msg(err);
    }
  }

  /** Unduh seluruh penerima (semua halaman) sebagai CSV. */
  async function unduh() {
    if (!p) return;
    try {
      const semua: Penerima[] = [];
      for (let n = 1; ; n++) {
        const r = await listPenerima(id, { page: n, status: fStatus, cari });
        semua.push(...r.data);
        if (semua.length >= r.total || !r.data.length) break;
      }
      downloadCsv(`bantuan-${p.nama}`, [
        [tr('bantuan.recipient_name'), tr('bantuan.ident'), tr('bantuan.area'), tr('kas.status'), tr('bantuan.date_received'), tr('bantuan.amount'), tr('bantuan.note'), tr('bantuan.reason'), tr('bantuan.registered_by'), tr('bantuan.delivered_by')],
        ...semua.map((r) => [r.nama, r.ident, r.wilayah, tr(key('bantuan.pstatus', r.status)), r.tanggal_terima, r.jumlah ?? '', r.catatan, r.alasan_batal, r.didaftar_oleh, r.disalurkan_oleh])
      ]);
    } catch (e) {
      error = msg(e);
    }
  }
</script>

{#if p}
  <div class="card mb-4">
    <div class="card-header">
      <a class="mr-3 text-gray-500 hover:text-gray-700" href="/bantuan" aria-label={$t('common.back')}><i class="fas fa-arrow-left"></i></a>
      <h3 class="text-lg font-medium">{p.nama}</h3>
      {#if !p.aktif}<span class="ml-2 rounded bg-gray-200 px-1.5 text-xs text-gray-700">{$t('bantuan.closed')}</span>{/if}
      {#if bisaUbah}<button class="btn-default ml-auto" onclick={bukaEdit}><i class="fas fa-pen"></i> {$t('common.edit')}</button>{/if}
    </div>
    <div class="card-body">
      <dl class="grid gap-3 text-sm md:grid-cols-4">
        <div><dt class="text-gray-500">{$t('bantuan.source')}</dt><dd>{$t(key('bantuan.src', p.sumber))}</dd></div>
        <div><dt class="text-gray-500">{$t('bantuan.kind')}</dt><dd>{$t(key('bantuan.kind', p.jenis))}{#if p.bentuk} · {p.bentuk}{/if}</dd></div>
        <div><dt class="text-gray-500">{$t('bantuan.target')}</dt><dd>{$t(key('bantuan.target', p.sasaran))}</dd></div>
        <div><dt class="text-gray-500">{$t('bantuan.value_per_recipient')}</dt><dd>{p.nilai ? rupiah(p.nilai) : '–'}</dd></div>
        <div><dt class="text-gray-500">{$t('bantuan.period')}</dt><dd>{fmtTanggal(p.mulai)}{#if p.selesai} – {fmtTanggal(p.selesai)}{/if}</dd></div>
        <div><dt class="text-gray-500">{$t('bantuan.recipients')}</dt><dd>{p.penerima}{#if p.kuota} / {p.kuota}{/if}</dd></div>
        <div><dt class="text-gray-500">{$t('bantuan.delivered')}</dt><dd>{p.diterima} · {rupiah(p.tersalur)}</dd></div>
        <div><dt class="text-gray-500">{$t('bantuan.cancelled')}</dt><dd>{p.batal}</dd></div>
        {#if p.keterangan}<div class="md:col-span-4"><dt class="text-gray-500">{$t('bantuan.desc')}</dt><dd class="whitespace-pre-line">{p.keterangan}</dd></div>{/if}
      </dl>

      {#if edit}
        <form class="mt-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpanProgram}>
          <div class="grid gap-3 md:grid-cols-3">
            <div class="md:col-span-3"><label class="label" for="e-nama">{$t('bantuan.name')}</label><input id="e-nama" class="input" required maxlength="120" bind:value={ef.nama} /></div>
            <div><label class="label" for="e-sumber">{$t('bantuan.source')}</label><select id="e-sumber" class="input" bind:value={ef.sumber}>{#each BANTUAN_SUMBER as s (s)}<option value={s}>{$t(key('bantuan.src', s))}</option>{/each}</select></div>
            <div><label class="label" for="e-jenis">{$t('bantuan.kind')}</label><select id="e-jenis" class="input" bind:value={ef.jenis}>{#each BANTUAN_JENIS as s (s)}<option value={s}>{$t(key('bantuan.kind', s))}</option>{/each}</select></div>
            <div><label class="label" for="e-sasaran">{$t('bantuan.target')}</label><select id="e-sasaran" class="input" bind:value={ef.sasaran}>{#each BANTUAN_SASARAN as s (s)}<option value={s}>{$t(key('bantuan.target', s))}</option>{/each}</select></div>
            <div><label class="label" for="e-nilai">{$t('bantuan.value_per_recipient')}</label><CurrencyInput id="e-nilai" bind:value={ef.nilai} /></div>
            <div><label class="label" for="e-bentuk">{$t('bantuan.form_of_aid')}</label><input id="e-bentuk" class="input" maxlength="120" bind:value={ef.bentuk} /></div>
            <div><label class="label" for="e-kuota">{$t('bantuan.quota')}</label><input id="e-kuota" class="input" type="number" min="1" placeholder={$t('bantuan.quota_ph')} bind:value={ef.kuota} /></div>
            <div><label class="label" for="e-mulai">{$t('bantuan.start')}</label><DatePicker id="e-mulai" required bind:value={ef.mulai} /></div>
            <div><label class="label" for="e-selesai">{$t('bantuan.end')}</label><DatePicker id="e-selesai" bind:value={ef.selesai} /></div>
            <label class="flex items-end gap-2 pb-1.5 text-sm"><input type="checkbox" bind:checked={ef.aktif} /> {$t('bantuan.active')}</label>
            <div class="md:col-span-3"><label class="label" for="e-ket">{$t('bantuan.desc')}</label><textarea id="e-ket" class="input" rows="2" maxlength="1000" bind:value={ef.keterangan}></textarea></div>
          </div>
          <button class="btn-success mt-4">{$t('common.save')}</button>
        </form>
      {/if}
    </div>
  </div>

  <div class="card">
    <div class="card-header">
      <h3 class="text-lg font-medium">{$t('bantuan.recipients')}</h3>
      <div class="ml-auto flex gap-2">
        <button class="btn-default" onclick={unduh}><i class="fas fa-download"></i> CSV</button>
        {#if bisaUbah && p.aktif}<button class="btn-primary" onclick={() => (showAdd = !showAdd)}><i class="fas fa-plus"></i> {$t('bantuan.add_recipient')}</button>{/if}
      </div>
    </div>
    <div class="card-body">
      <p class="mb-3 text-sm text-gray-500">{$t('bantuan.transparency_hint')}</p>
      {#if error}<div class="alert-danger">{error}</div>{/if}
      {#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 p-3 text-sm text-green-800">{info}</div>{/if}

      {#if showAdd && p.aktif}
        <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={tambah}>
          <div class="grid gap-3 md:grid-cols-3">
            <div class="md:col-span-2">
              <span class="label">{p.sasaran === 'penduduk' ? $t('bantuan.pick_resident') : $t('bantuan.pick_family')}</span>
              {#key pickerKey}
                {#if p.sasaran === 'penduduk'}
                  <PendudukPicker lepas={false} status="hidup" onpilih={(x) => (pilihPenduduk = x.id)} onhapus={() => (pilihPenduduk = 0)} />
                {:else}
                  <KeluargaPicker onpilih={(k) => (pilihKeluarga = k.id)} onhapus={() => (pilihKeluarga = 0)} />
                {/if}
              {/key}
            </div>
            <div><label class="label" for="a-cat">{$t('bantuan.note')}</label><input id="a-cat" class="input" maxlength="500" bind:value={catatanAdd} /></div>
          </div>
          <button class="btn-success mt-4">{$t('bantuan.register')}</button>
        </form>
      {/if}

      <form class="mb-4 flex flex-wrap gap-2" onsubmit={(e) => { e.preventDefault(); pageNo = 1; muatPenerima(); }}>
        <select class="input !w-44" aria-label={$t('kas.status')} bind:value={fStatus} onchange={() => { pageNo = 1; muatPenerima(); }}>
          <option value="">{$t('bantuan.all_status')}</option>
          {#each PENERIMA_STATUS as s (s)}<option value={s}>{$t(key('bantuan.pstatus', s))}</option>{/each}
        </select>
        <input class="input max-w-sm" placeholder={$t('bantuan.search_ph')} bind:value={cari} />
        <button class="btn-default">{$t('common.search')}</button>
      </form>

      <div class="overflow-x-auto">
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr>
              <th class="border-b p-2">{$t('bantuan.recipient_name')}</th><th class="border-b p-2">{$t('bantuan.area')}</th><th class="border-b p-2">{$t('kas.status')}</th>
              <th class="border-b p-2">{$t('bantuan.date_received')}</th><th class="border-b p-2 text-right">{$t('bantuan.amount')}</th><th class="border-b p-2">{$t('bantuan.registered_by')}</th><th class="border-b p-2"></th>
            </tr>
          </thead>
          <tbody>
            {#each rows as r (r.id)}
              <tr class="hover:bg-gray-50 {r.status === 'batal' ? 'text-gray-400' : ''}">
                <td class="border-b p-2">
                  {r.nama || '–'}
                  <div class="text-xs text-gray-500">{r.ident}</div>
                  {#if r.foto}<div class="text-xs text-gray-500"><i class="fas fa-camera"></i> {r.foto}</div>{/if}
                  {#if r.catatan}<div class="text-xs text-gray-500">{r.catatan}</div>{/if}
                </td>
                <td class="border-b p-2">{r.wilayah}</td>
                <td class="border-b p-2">
                  <span class="rounded px-2 py-0.5 text-xs {warna[r.status]}">{$t(key('bantuan.pstatus', r.status))}</span>
                  {#if r.status === 'batal' && r.alasan_batal}<div class="text-xs">{r.alasan_batal}</div>{/if}
                </td>
                <td class="whitespace-nowrap border-b p-2">{r.tanggal_terima ? fmtTanggal(r.tanggal_terima) : '–'}</td>
                <td class="border-b p-2 text-right">{r.jumlah === null ? '–' : rupiah(r.jumlah)}</td>
                <td class="border-b p-2 text-xs">
                  {r.didaftar_oleh || '–'}
                  {#if r.disalurkan_oleh}<div class="text-gray-500">{$t('bantuan.delivered_by')}: {r.disalurkan_oleh}</div>{/if}
                </td>
                <td class="whitespace-nowrap border-b p-2 text-right">
                  {#if bisaUbah && r.status === 'terdaftar'}<button class="btn-success !py-0.5" onclick={() => bukaSalur(r)}><i class="fas fa-hand-holding-heart"></i> {$t('bantuan.deliver')}</button>{/if}
                  {#if bisaBatal && r.status !== 'batal'}<button class="btn-danger !py-0.5" aria-label={$t('bantuan.cancelled')} onclick={() => batal(r)}><i class="fas fa-ban"></i></button>{/if}
                  <button class="btn-default !py-0.5" aria-label={$t('bantuan.trail')} onclick={() => (terbuka = terbuka === r.id ? null : r.id)}><i class="fas fa-clock-rotate-left"></i></button>
                </td>
              </tr>
              {#if salurId === r.id}
                <tr>
                  <td colspan="7" class="border-b bg-gray-50 p-3">
                    <form class="grid gap-3 md:grid-cols-4" onsubmit={(e) => simpanSalur(e, r)}>
                      <div><label class="label" for="s-tgl">{$t('bantuan.date_received')}</label><DatePicker id="s-tgl" required min={p.mulai} bind:value={sf.tanggal} /></div>
                      <div><label class="label" for="s-jml">{$t('bantuan.amount')}</label><CurrencyInput id="s-jml" bind:value={sf.jumlah} /></div>
                      <div><label class="label" for="s-cat">{$t('bantuan.note')}</label><input id="s-cat" class="input" maxlength="500" bind:value={sf.catatan} /></div>
                      <div class="flex items-end"><button class="btn-success">{$t('bantuan.confirm_delivery')}</button></div>
                    </form>
                    <p class="mt-2 text-xs text-gray-500">{$t('bantuan.photo_after_hint')}</p>
                  </td>
                </tr>
              {/if}
              {#if terbuka === r.id}
                <tr>
                  <td colspan="7" class="border-b bg-gray-50 p-3">
                    <div class="grid gap-4 md:grid-cols-2">
                      <FotoBukti pid={r.id} {bisaUbah} terkunci={r.status === 'batal'} onchange={(n) => (r.foto = n)} />
                      <Jejak pid={r.id} />
                    </div>
                  </td>
                </tr>
              {/if}
            {:else}
              <tr><td colspan="7" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
    <Pagination page={pageNo} {total} {size} onchange={(n) => { pageNo = n; muatPenerima(); }} />
  </div>
{:else if error}
  <div class="alert-danger">{error}</div>
{/if}
