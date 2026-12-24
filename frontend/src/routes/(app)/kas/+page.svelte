<script lang="ts">
  import { onMount } from 'svelte';
  import {
    batalTransaksi, bayarTagihan, createJenis, createTransaksi, generateTagihan, getRingkasan, listJenis, listTagihan, listTransaksi, updateJenis
  } from '$features/kas/api';
  import type { IuranJenis, KasJenis, Ringkasan, Tagihan, Transaksi } from '$features/kas/types';
  import CurrencyInput from '$lib/components/CurrencyInput.svelte';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import KasBeranda from '$features/kas/components/KasBeranda.svelte';
  import KasTahunan from '$features/kas/components/KasTahunan.svelte';
  import Pagination from '$lib/components/Pagination.svelte';
  import { t, tr } from '$lib/i18n';
  import { downloadCsv } from '$lib/utils/csv';
  import { fmtTanggal, today } from '$lib/utils/date';
  import { rupiah } from '$lib/utils/rupiah';

  type Tab = 'ringkasan' | 'tahunan' | 'buku' | 'tagihan' | 'jenis';
  let tab = $state<Tab>('ringkasan');
  let error = $state('');
  let info = $state('');
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  // ------------------------------------------------ ringkasan
  const now = new Date();
  let tahun = $state(now.getFullYear());
  let ring = $state<Ringkasan | null>(null);
  const bulanNama = $derived(tr('kas.months').split(','));
  const maxBulan = $derived(Math.max(1, ...(ring?.bulan ?? []).flatMap((b) => [b.masuk, b.keluar])));

  async function muatRingkasan() {
    try {
      ring = await getRingkasan(tahun);
    } catch (e) {
      error = msg(e);
    }
  }

  // ------------------------------------------------ buku kas
  let trx = $state<Transaksi[]>([]);
  let trxTotal = $state(0);
  let trxSize = $state(20);
  let trxPage = $state(1);
  let fJenis = $state('');
  let fCari = $state('');
  let showForm = $state<KasJenis | null>(null);
  let form = $state({ tanggal: today(), kategori: '', jumlah: '' as number | '', pihak: '', keterangan: '' });

  async function muatTransaksi() {
    try {
      const r = await listTransaksi({ page: trxPage, jenis: fJenis, cari: fCari });
      trx = r.data;
      trxTotal = r.total;
      trxSize = r.size;
    } catch (e) {
      error = msg(e);
    }
  }

  function bukaForm(j: KasJenis) {
    showForm = showForm === j ? null : j;
    form = { tanggal: today(), kategori: '', jumlah: '', pihak: '', keterangan: '' };
  }

  async function simpanTransaksi(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    if (!showForm || form.jumlah === '' || form.jumlah <= 0) return;
    try {
      await createTransaksi({ ...form, jenis: showForm, jumlah: form.jumlah });
      showForm = null;
      trxPage = 1;
      await Promise.all([muatTransaksi(), muatRingkasan()]);
    } catch (err) {
      error = msg(err);
    }
  }

  async function batal(x: Transaksi) {
    const alasan = prompt(tr('kas.cancel_prompt'));
    if (!alasan?.trim()) return;
    error = '';
    try {
      await batalTransaksi(x.id, alasan.trim());
      await Promise.all([muatTransaksi(), muatRingkasan(), muatTagihan()]);
    } catch (err) {
      error = msg(err);
    }
  }

  function unduh() {
    downloadCsv(`buku-kas-${tahun}`, [
      [tr('kas.date'), tr('kas.type'), tr('kas.category'), tr('kas.amount'), tr('kas.party'), tr('kas.note'), tr('kas.status')],
      ...trx.map((x) => [x.tanggal, x.jenis, x.kategori, x.jumlah, x.pihak, x.keterangan, x.status])
    ]);
  }

  // ------------------------------------------------ tagihan
  let tagihan = $state<Tagihan[]>([]);
  let tgTotal = $state(0);
  let tgSize = $state(25);
  let tgPage = $state(1);
  let totalBelum = $state(0);
  let totalLunas = $state(0);
  let periode = $state(now.toISOString().slice(0, 7));
  let fJenisId = $state<number | ''>('');
  let fStatus = $state('');
  let fKepala = $state('');
  let jenis = $state<IuranJenis[]>([]);
  const jenisAktif = $derived(jenis.filter((j) => j.aktif));

  async function muatTagihan() {
    try {
      const r = await listTagihan({ page: tgPage, periode, jenis_id: fJenisId, status: fStatus, cari: fKepala });
      tagihan = r.data;
      tgTotal = r.total;
      tgSize = r.size;
      totalBelum = r.total_belum;
      totalLunas = r.total_lunas;
    } catch (e) {
      error = msg(e);
    }
  }

  async function muatJenis() {
    try {
      jenis = (await listJenis()).data;
    } catch (e) {
      error = msg(e);
    }
  }

  async function buatTagihan() {
    error = info = '';
    const jid = fJenisId === '' ? jenisAktif[0]?.id : fJenisId;
    if (!jid) {
      error = tr('kas.type_none');
      return;
    }
    try {
      const r = await generateTagihan(jid, periode);
      info = tr('kas.generated', { n: r.dibuat });
      tgPage = 1;
      await Promise.all([muatTagihan(), muatRingkasan()]);
    } catch (e) {
      error = msg(e);
    }
  }

  async function bayar(x: Tagihan) {
    error = info = '';
    const input = prompt(`${tr('kas.amount')} — ${x.kepala || x.no_kk} (${x.jenis} ${x.periode})`, String(x.nominal));
    if (input === null) return;
    const jumlah = Number(input.replace(/\D/g, ''));
    if (!jumlah) return;
    try {
      await bayarTagihan(x.id, today(), jumlah);
      await Promise.all([muatTagihan(), muatTransaksi(), muatRingkasan()]);
    } catch (e) {
      error = msg(e);
    }
  }

  // ------------------------------------------------ jenis iuran
  let jf = $state({ nama: '', nominal: '' as number | '' });
  async function tambahJenis(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    try {
      await createJenis({ nama: jf.nama, nominal: jf.nominal === '' ? 0 : jf.nominal });
      jf = { nama: '', nominal: '' };
      await muatJenis();
    } catch (err) {
      error = msg(err);
    }
  }
  async function toggleJenis(j: IuranJenis) {
    try {
      await updateJenis(j.id, { nama: j.nama, nominal: j.nominal, aktif: !j.aktif });
      await muatJenis();
    } catch (e) {
      error = msg(e);
    }
  }

  onMount(() => {
    muatRingkasan();
    muatTransaksi();
    muatTagihan();
    muatJenis();
  });

  const sugg = $derived(tr(showForm === 'masuk' ? 'kas.sugg_in' : 'kas.sugg_out').split(','));
  const tabs: { id: Tab; key: 'kas.tab.home' | 'kas.tab.year' | 'kas.tab.book' | 'kas.tab.dues' | 'kas.tab.types' }[] = [
    { id: 'ringkasan', key: 'kas.tab.home' },
    { id: 'tahunan', key: 'kas.tab.year' },
    { id: 'buku', key: 'kas.tab.book' },
    { id: 'tagihan', key: 'kas.tab.dues' },
    { id: 'jenis', key: 'kas.tab.types' }
  ];
</script>

{#if tab !== 'ringkasan' && tab !== 'tahunan'}
<div class="mb-4 grid gap-3 md:grid-cols-4">
  <div class="card flex items-center gap-4 p-4">
    <i class="fas fa-wallet text-3xl text-primary"></i>
    <div><div class="text-2xl font-semibold {ring && ring.saldo < 0 ? 'text-red-600' : ''}">{rupiah(ring?.saldo ?? 0)}</div><div class="text-sm text-gray-500">{$t('kas.balance')}</div></div>
  </div>
  <div class="card flex items-center gap-4 p-4">
    <i class="fas fa-arrow-down text-3xl text-green-600"></i>
    <div><div class="text-2xl font-semibold">{rupiah(ring?.total_masuk ?? 0)}</div><div class="text-sm text-gray-500">{$t('kas.in')}</div></div>
  </div>
  <div class="card flex items-center gap-4 p-4">
    <i class="fas fa-arrow-up text-3xl text-red-500"></i>
    <div><div class="text-2xl font-semibold">{rupiah(ring?.total_keluar ?? 0)}</div><div class="text-sm text-gray-500">{$t('kas.out')}</div></div>
  </div>
  <div class="card flex items-center gap-4 p-4">
    <i class="fas fa-hourglass-half text-3xl text-orange-500"></i>
    <div><div class="text-2xl font-semibold">{rupiah(ring?.tunggakan ?? 0)}</div><div class="text-sm text-gray-500">{$t('kas.arrears')} · {$t('kas.arrears_n', { n: ring?.jumlah_tunggakan ?? 0 })}</div></div>
  </div>
</div>
{/if}

{#if error}<div class="alert-danger">{error}</div>{/if}
{#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 p-3 text-sm text-green-800">{info}</div>{/if}

<div class="card">
  <div class="card-header print:hidden flex-wrap gap-2">
    <h3 class="text-lg font-medium">{$t('kas.title')}</h3>
    <div class="ml-auto flex flex-wrap gap-1">
      {#each tabs as x (x.id)}
        <button class="{tab === x.id ? 'btn-primary' : 'btn-default'}" onclick={() => (tab = x.id)}>{$t(x.key)}</button>
      {/each}
    </div>
  </div>
  <div class="card-body">
    {#if tab === 'ringkasan'}
      <KasBeranda {ring} onchange={async () => { await Promise.all([muatRingkasan(), muatTransaksi(), muatTagihan()]); }} onerror={(e) => (error = msg(e))} />
    {:else if tab === 'tahunan'}
      <KasTahunan {ring} bind:tahun onyear={muatRingkasan} />
    {:else if tab === 'buku'}
      <div class="mb-4 flex flex-wrap gap-2">
        <button class="btn-success" onclick={() => bukaForm('masuk')}><i class="fas fa-arrow-down"></i> {$t('kas.add_in')}</button>
        <button class="btn-danger" onclick={() => bukaForm('keluar')}><i class="fas fa-arrow-up"></i> {$t('kas.add_out')}</button>
        <button class="btn-default ml-auto" onclick={unduh}><i class="fas fa-download"></i> {$t('kas.export')}</button>
      </div>

      {#if showForm}
        <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpanTransaksi}>
          <div class="mb-3 font-medium {showForm === 'masuk' ? 'text-green-700' : 'text-red-700'}">{showForm === 'masuk' ? $t('kas.add_in') : $t('kas.add_out')}</div>
          <div class="grid gap-3 md:grid-cols-3">
            <div><label class="label" for="k-tgl">{$t('kas.date')}</label><DatePicker id="k-tgl" required bind:value={form.tanggal} /></div>
            <div>
              <label class="label" for="k-kat">{$t('kas.category')}</label>
              <input id="k-kat" class="input" list="k-sugg" required maxlength="60" bind:value={form.kategori} />
              <datalist id="k-sugg">{#each sugg as s (s)}<option value={s}></option>{/each}</datalist>
            </div>
            <div><label class="label" for="k-jml">{$t('kas.amount')}</label><CurrencyInput id="k-jml" bind:value={form.jumlah} /></div>
            <div><label class="label" for="k-pihak">{$t('kas.party')}</label><input id="k-pihak" class="input" maxlength="120" placeholder={$t('kas.party_ph')} bind:value={form.pihak} /></div>
            <div class="md:col-span-2"><label class="label" for="k-ket">{$t('kas.note')}</label><input id="k-ket" class="input" maxlength="500" bind:value={form.keterangan} /></div>
          </div>
          <button class="btn-success mt-4">{$t('common.save')}</button>
        </form>
      {/if}

      <div class="mb-4 grid gap-4 lg:grid-cols-2">
        <div class="rounded border border-gray-200 p-3">
          <div class="mb-2 flex items-center gap-2">
            <h4 class="font-medium">{$t('kas.monthly')}</h4>
            <input class="input ml-auto !w-24" type="number" min="2000" max="2100" aria-label={$t('kas.year')} bind:value={tahun} onchange={muatRingkasan} />
          </div>
          <div class="flex h-32 items-end gap-1" role="img" aria-label={$t('kas.monthly')}>
            {#each ring?.bulan ?? [] as b (b.bulan)}
              <div class="flex flex-1 flex-col items-center gap-0.5">
                <div class="flex h-24 w-full items-end gap-px">
                  <div class="w-1/2 rounded-t bg-green-500" style="height:{(b.masuk / maxBulan) * 100}%" title="{rupiah(b.masuk)}"></div>
                  <div class="w-1/2 rounded-t bg-red-400" style="height:{(b.keluar / maxBulan) * 100}%" title="{rupiah(b.keluar)}"></div>
                </div>
                <span class="text-[10px] text-gray-500">{bulanNama[b.bulan - 1]}</span>
              </div>
            {/each}
          </div>
        </div>
        <div class="rounded border border-gray-200 p-3">
          <h4 class="mb-2 font-medium">{$t('kas.by_category')} ({tahun})</h4>
          <table class="w-full text-sm">
            <tbody>
              {#each ring?.kategori ?? [] as k (k.jenis + k.kategori)}
                <tr>
                  <td class="py-0.5"><span class="inline-block w-12 text-xs {k.jenis === 'masuk' ? 'text-green-700' : 'text-red-600'}">{k.jenis === 'masuk' ? $t('kas.in_short') : $t('kas.out_short')}</span>{k.kategori}</td>
                  <td class="py-0.5 text-right">{rupiah(k.jumlah)}</td>
                </tr>
              {:else}
                <tr><td class="text-gray-500">{$t('common.no_data')}</td></tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>

      <form class="mb-3 flex flex-wrap gap-2" onsubmit={(e) => { e.preventDefault(); trxPage = 1; muatTransaksi(); }}>
        <select class="input !w-40" aria-label={$t('kas.type')} bind:value={fJenis} onchange={() => { trxPage = 1; muatTransaksi(); }}>
          <option value="">{$t('kas.filter_all')}</option><option value="masuk">{$t('kas.in_short')}</option><option value="keluar">{$t('kas.out_short')}</option>
        </select>
        <input class="input max-w-sm" placeholder={$t('kas.search_ph')} bind:value={fCari} />
        <button class="btn-default">{$t('common.search')}</button>
      </form>

      <div class="overflow-x-auto">
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr>
              <th class="border-b p-2">{$t('kas.date')}</th><th class="border-b p-2">{$t('kas.category')}</th><th class="border-b p-2">{$t('kas.party')}</th>
              <th class="border-b p-2">{$t('kas.note')}</th><th class="border-b p-2 text-right">{$t('kas.in_short')}</th><th class="border-b p-2 text-right">{$t('kas.out_short')}</th><th class="border-b p-2"></th>
            </tr>
          </thead>
          <tbody>
            {#each trx as x (x.id)}
              <tr class="hover:bg-gray-50 {x.status === 'batal' ? 'text-gray-400 line-through' : ''}">
                <td class="whitespace-nowrap border-b p-2">{fmtTanggal(x.tanggal)}</td>
                <td class="border-b p-2">{x.kategori}{#if x.dari_iuran}<span class="ml-1 text-xs text-gray-400 no-underline">({$t('kas.from_dues')})</span>{/if}</td>
                <td class="border-b p-2">{x.pihak || '-'}</td>
                <td class="border-b p-2">{x.keterangan || '-'}{#if x.status === 'batal'}<div class="text-xs not-italic text-red-500 no-underline">{$t('kas.cancelled')}: {x.alasan_batal}</div>{/if}</td>
                <td class="border-b p-2 text-right text-green-700">{x.jenis === 'masuk' ? rupiah(x.jumlah) : ''}</td>
                <td class="border-b p-2 text-right text-red-600">{x.jenis === 'keluar' ? rupiah(x.jumlah) : ''}</td>
                <td class="border-b p-2 text-right">{#if x.status === 'sah'}<button class="btn-default !py-0.5 text-red-600" onclick={() => batal(x)}>{$t('kas.cancel')}</button>{/if}</td>
              </tr>
            {:else}
              <tr><td colspan="7" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination page={trxPage} total={trxTotal} size={trxSize} onchange={(p) => { trxPage = p; muatTransaksi(); }} />
    {:else if tab === 'tagihan'}
      <p class="mb-3 text-sm text-gray-500">{$t('kas.generate_hint')}</p>
      <form class="mb-4 flex flex-wrap items-end gap-2" onsubmit={(e) => { e.preventDefault(); tgPage = 1; muatTagihan(); }}>
        <div><label class="label" for="t-per">{$t('kas.period')}</label><input id="t-per" class="input" type="month" required bind:value={periode} /></div>
        <div>
          <label class="label" for="t-jenis">{$t('kas.tab.types')}</label>
          <select id="t-jenis" class="input" bind:value={fJenisId}>
            <option value="">{$t('kas.filter_all')}</option>
            {#each jenisAktif as j (j.id)}<option value={j.id}>{j.nama}</option>{/each}
          </select>
        </div>
        <div>
          <label class="label" for="t-st">{$t('kas.status')}</label>
          <select id="t-st" class="input" bind:value={fStatus}>
            <option value="">{$t('common.all')}</option><option value="belum">{$t('kas.unpaid')}</option><option value="lunas">{$t('kas.paid')}</option>
          </select>
        </div>
        <input class="input max-w-xs" placeholder={$t('kas.family')} aria-label={$t('kas.family')} bind:value={fKepala} />
        <button class="btn-default">{$t('common.search')}</button>
        <button type="button" class="btn-primary ml-auto" onclick={buatTagihan}><i class="fas fa-plus"></i> {$t('kas.generate')}</button>
      </form>
      <div class="mb-3 flex gap-6 text-sm">
        <span>{$t('kas.total_unpaid')}: <b class="text-orange-600">{rupiah(totalBelum)}</b></span>
        <span>{$t('kas.total_paid')}: <b class="text-green-700">{rupiah(totalLunas)}</b></span>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr>
              <th class="border-b p-2">{$t('kas.period')}</th><th class="border-b p-2">{$t('kas.tab.types')}</th><th class="border-b p-2">{$t('kas.family')}</th>
              <th class="border-b p-2 text-right">{$t('kas.amount')}</th><th class="border-b p-2">{$t('kas.status')}</th><th class="border-b p-2"></th>
            </tr>
          </thead>
          <tbody>
            {#each tagihan as x (x.id)}
              <tr class="hover:bg-gray-50">
                <td class="border-b p-2">{x.periode}</td>
                <td class="border-b p-2">{x.jenis}</td>
                <td class="border-b p-2">{x.kepala || '-'}<div class="text-xs text-gray-500">{x.no_kk}</div></td>
                <td class="border-b p-2 text-right">{rupiah(x.nominal)}</td>
                <td class="border-b p-2">
                  {#if x.status === 'lunas'}<span class="text-green-700"><i class="fas fa-check-circle"></i> {$t('kas.paid')}</span><div class="text-xs text-gray-500">{fmtTanggal(x.tanggal_bayar)}</div>
                  {:else}<span class="text-orange-600">{$t('kas.unpaid')}</span>{/if}
                </td>
                <td class="border-b p-2 text-right">{#if x.status === 'belum'}<button class="btn-success !py-0.5" onclick={() => bayar(x)}>{$t('kas.pay')}</button>{/if}</td>
              </tr>
            {:else}
              <tr><td colspan="6" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination page={tgPage} total={tgTotal} size={tgSize} onchange={(p) => { tgPage = p; muatTagihan(); }} />
    {:else}
      <p class="mb-3 text-sm text-gray-500">{$t('kas.type_hint')}</p>
      <form class="mb-4 flex flex-wrap items-end gap-2 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={tambahJenis}>
        <div><label class="label" for="j-nama">{$t('kas.type_name')}</label><input id="j-nama" class="input" required maxlength="60" bind:value={jf.nama} /></div>
        <div><label class="label" for="j-nom">{$t('kas.type_amount')}</label><CurrencyInput id="j-nom" bind:value={jf.nominal} /></div>
        <button class="btn-success">{$t('kas.type_add')}</button>
      </form>
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left"><tr><th class="border-b p-2">{$t('kas.type_name')}</th><th class="border-b p-2 text-right">{$t('kas.type_amount')}</th><th class="border-b p-2"></th></tr></thead>
        <tbody>
          {#each jenis as j (j.id)}
            <tr class={j.aktif ? '' : 'text-gray-400'}>
              <td class="border-b p-2">{j.nama}</td>
              <td class="border-b p-2 text-right">{rupiah(j.nominal)}</td>
              <td class="border-b p-2 text-right"><button class="btn-default !py-0.5" onclick={() => toggleJenis(j)}>{j.aktif ? $t('kas.cancel') : $t('kas.type_active')}</button></td>
            </tr>
          {:else}
            <tr><td colspan="3" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
</div>
