<script lang="ts">
  // Tampilan awam untuk bendahara: "uang kita berapa", masuk/keluar bulan ini, siapa belum bayar, dan catat uang dalam 3 isian.
  import { onMount } from 'svelte';
  import { bayarTagihan, createTransaksi, listTagihan } from '$features/kas/api';
  import type { KasJenis, Ringkasan, Tagihan } from '$features/kas/types';
  import CurrencyInput from '$lib/components/CurrencyInput.svelte';
  import { t, tr } from '$lib/i18n';
  import { today } from '$lib/utils/date';
  import { rupiah } from '$lib/utils/rupiah';

  let { ring, onchange, onerror }: { ring: Ringkasan | null; onchange: () => void | Promise<void>; onerror: (e: unknown) => void } = $props();

  const bln = $derived(ring?.bulan_ini);
  const selisihBulan = $derived(ring && bln ? ring.saldo - bln.saldo_awal : 0);
  const bulanNama = $derived(tr('kas.months').split(','));
  const judulBulan = $derived(bln ? `${bulanNama[Number(bln.periode.slice(5)) - 1]} ${bln.periode.slice(0, 4)}` : '');
  const masukKat = $derived((bln?.kategori ?? []).filter((k) => k.jenis === 'masuk'));
  const keluarKat = $derived((bln?.kategori ?? []).filter((k) => k.jenis === 'keluar'));
  const boros = $derived(!!bln && bln.keluar > bln.masuk);

  // ------------------------------------------------ catat uang (3 isian)
  let mode = $state<KasJenis | null>(null);
  let jumlah = $state<number | ''>('');
  let kategori = $state('');
  let catatan = $state('');
  let notice = $state('');
  const pilihan = $derived(tr(mode === 'masuk' ? 'kas.sugg_in' : 'kas.sugg_out').split(','));
  const cepat = [10000, 25000, 50000, 100000];

  function buka(j: KasJenis) {
    mode = mode === j ? null : j;
    jumlah = '';
    kategori = '';
    catatan = '';
    notice = '';
  }

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    if (!mode || jumlah === '' || jumlah <= 0 || !kategori) return;
    try {
      await createTransaksi({ tanggal: today(), jenis: mode, kategori, jumlah, pihak: '', keterangan: catatan });
      notice = tr(mode === 'masuk' ? 'kas.home.saved_in' : 'kas.home.saved_out', { n: rupiah(jumlah) });
      mode = null;
      await Promise.all([onchange(), muatBelum()]);
    } catch (err) {
      onerror(err);
    }
  }

  // ------------------------------------------------ siapa belum bayar (satu ketuk)
  let belum = $state<Tagihan[]>([]);
  let belumTotal = $state(0);
  const BELUM_TAMPIL = 8;

  async function muatBelum() {
    try {
      const r = await listTagihan({ status: 'belum', page: 1 });
      belum = r.data.slice(0, BELUM_TAMPIL);
      belumTotal = r.total;
    } catch (e) {
      onerror(e);
    }
  }

  async function sudahBayar(x: Tagihan) {
    if (!confirm(tr('kas.home.confirm_paid', { nama: x.kepala || x.no_kk, n: rupiah(x.nominal) }))) return;
    try {
      await bayarTagihan(x.id, today());
      notice = tr('kas.home.saved_in', { n: rupiah(x.nominal) });
      await Promise.all([onchange(), muatBelum()]);
    } catch (e) {
      onerror(e);
    }
  }

  onMount(muatBelum);
</script>

<div class="print:hidden">
  {#if notice}<div class="alert-success"><i class="fas fa-check-circle"></i> {notice}</div>{/if}

  <!-- 1. Uang kita sekarang -->
  <div class="mb-4 rounded-lg bg-primary p-5 text-white">
    <div class="text-sm opacity-90">{$t('kas.home.now')}</div>
    <div class="text-4xl font-bold">{rupiah(ring?.saldo ?? 0)}</div>
    {#if bln}
      <div class="mt-1 text-sm opacity-90">
        {#if selisihBulan > 0}<i class="fas fa-arrow-up"></i> {$t('kas.home.up', { n: rupiah(selisihBulan) })}
        {:else if selisihBulan < 0}<i class="fas fa-arrow-down"></i> {$t('kas.home.down', { n: rupiah(-selisihBulan) })}
        {:else}{$t('kas.home.same')}{/if}
      </div>
    {/if}
  </div>

  <!-- 2. Tombol besar -->
  <div class="mb-4 grid grid-cols-2 gap-3">
    <button class="btn-success !py-4 text-lg font-semibold" onclick={() => buka('masuk')}><i class="fas fa-plus-circle"></i> {$t('kas.home.btn_in')}</button>
    <button class="btn-danger !py-4 text-lg font-semibold" onclick={() => buka('keluar')}><i class="fas fa-minus-circle"></i> {$t('kas.home.btn_out')}</button>
  </div>

  {#if mode}
    <form class="mb-4 rounded-lg border-2 p-4 {mode === 'masuk' ? 'border-green-300 bg-green-50' : 'border-red-300 bg-red-50'}" onsubmit={simpan}>
      <div class="mb-3 text-lg font-semibold">{mode === 'masuk' ? $t('kas.home.btn_in') : $t('kas.home.btn_out')}</div>

      <div class="mb-1 font-medium">1. {$t('kas.home.q_amount')}</div>
      <div class="mb-2 text-xl"><CurrencyInput id="kh-jml" bind:value={jumlah} /></div>
      <div class="mb-4 flex flex-wrap gap-2">
        {#each cepat as c (c)}<button type="button" class="btn-default" onclick={() => (jumlah = c)}>{rupiah(c)}</button>{/each}
      </div>

      <div class="mb-1 font-medium">2. {$t(mode === 'masuk' ? 'kas.home.q_from' : 'kas.home.q_for')}</div>
      <div class="mb-4 flex flex-wrap gap-2">
        {#each pilihan as p (p)}
          <button type="button" class="{kategori === p ? 'btn-primary' : 'btn-default'} !px-4 !py-2" aria-pressed={kategori === p} onclick={() => (kategori = p)}>{p}</button>
        {/each}
      </div>

      <label class="mb-1 block font-medium" for="kh-cat">3. {$t('kas.home.q_note')}</label>
      <input id="kh-cat" class="input mb-4" maxlength="500" placeholder={$t('kas.home.note_ph')} bind:value={catatan} />

      <div class="flex items-center gap-3">
        <button class="btn-primary !px-8 !py-3 text-lg" disabled={jumlah === '' || jumlah <= 0 || !kategori}>{$t('common.save')}</button>
        <button type="button" class="btn-default" onclick={() => (mode = null)}>{$t('common.cancel')}</button>
        {#if kategori === '' && jumlah !== ''}<span class="text-sm text-gray-600">{$t('kas.home.pick_cat')}</span>{/if}
      </div>
    </form>
  {/if}

  <!-- 3. Masuk / keluar bulan ini -->
  <h3 class="mb-2 font-medium">{$t('kas.home.this_month', { bulan: judulBulan })}</h3>
  <div class="mb-3 grid grid-cols-2 gap-3">
    <div class="card p-4"><div class="text-sm text-gray-500">{$t('kas.in')}</div><div class="text-xl font-semibold text-green-700">{rupiah(bln?.masuk ?? 0)}</div></div>
    <div class="card p-4"><div class="text-sm text-gray-500">{$t('kas.out')}</div><div class="text-xl font-semibold text-red-600">{rupiah(bln?.keluar ?? 0)}</div></div>
  </div>
  {#if boros}
    <div class="mb-3 rounded border border-amber-300 bg-amber-50 p-3 text-sm text-amber-900"><i class="fas fa-exclamation-triangle"></i> {$t('kas.home.warn_over')}</div>
  {/if}

  <!-- 4. Siapa belum bayar iuran -->
  {#if (ring?.jumlah_tunggakan ?? 0) > 0}
    <div class="card mb-4">
      <div class="card-header"><h3 class="font-medium text-orange-600"><i class="fas fa-hourglass-half"></i> {$t('kas.home.unpaid', { n: ring?.jumlah_tunggakan ?? 0, total: rupiah(ring?.tunggakan ?? 0) })}</h3></div>
      <ul class="divide-y divide-gray-100">
        {#each belum as x (x.id)}
          <li class="flex items-center gap-2 px-4 py-2">
            <div class="min-w-0 flex-1">
              <div class="truncate font-medium">{x.kepala || x.no_kk}</div>
              <div class="text-xs text-gray-500">{x.jenis} · {x.periode} · {rupiah(x.nominal)}</div>
            </div>
            <button class="btn-success" onclick={() => sudahBayar(x)}>{$t('kas.pay')}</button>
          </li>
        {/each}
      </ul>
      {#if belumTotal > belum.length}<div class="border-t border-gray-100 px-4 py-2 text-sm text-gray-500">{$t('kas.home.more', { n: belumTotal - belum.length })}</div>{/if}
    </div>
  {/if}

  <!-- 5. Uang masuk dari apa / keluar untuk apa -->
  <div class="mb-4 grid gap-3 md:grid-cols-2">
    {#each [{ judul: 'kas.home.in_from', daftar: masukKat, total: bln?.masuk ?? 0, warna: 'bg-green-500' }, { judul: 'kas.home.out_for', daftar: keluarKat, total: bln?.keluar ?? 0, warna: 'bg-red-400' }] as blok (blok.judul)}
      <div class="card p-4">
        <h4 class="mb-2 font-medium">{$t(blok.judul as 'kas.home.in_from')}</h4>
        {#each blok.daftar as k (k.kategori)}
          <div class="mb-2">
            <div class="flex justify-between text-sm"><span>{k.kategori}</span><span>{rupiah(k.jumlah)}</span></div>
            <div class="h-2 rounded bg-gray-100"><div class="h-2 rounded {blok.warna}" style="width:{blok.total ? (k.jumlah / blok.total) * 100 : 0}%"></div></div>
          </div>
        {:else}
          <p class="text-sm text-gray-500">{$t('kas.home.none_yet')}</p>
        {/each}
      </div>
    {/each}
  </div>

  <button class="btn-default" onclick={() => window.print()}><i class="fas fa-print"></i> {$t('kas.home.print')}</button>
</div>

<!-- Laporan cetak (hanya tampil saat dicetak): untuk dibacakan di rapat -->
<div class="kas-laporan hidden print:block">
  <h1 class="mb-1 text-xl font-bold">{$t('kas.home.report_title', { bulan: judulBulan })}</h1>
  <table class="mb-4 w-full max-w-md text-sm">
    <tbody>
      <tr><td class="py-1">{$t('kas.home.report_start')}</td><td class="py-1 text-right">{rupiah(bln?.saldo_awal ?? 0)}</td></tr>
      <tr><td class="py-1">{$t('kas.home.report_in')}</td><td class="py-1 text-right">{rupiah(bln?.masuk ?? 0)}</td></tr>
      <tr><td class="py-1">{$t('kas.home.report_out')}</td><td class="py-1 text-right">{rupiah(bln?.keluar ?? 0)}</td></tr>
      <tr class="border-t font-bold"><td class="py-1">{$t('kas.home.report_end')}</td><td class="py-1 text-right">{rupiah(ring?.saldo ?? 0)}</td></tr>
    </tbody>
  </table>
  <div class="grid grid-cols-2 gap-6 text-sm">
    <div>
      <h2 class="mb-1 font-semibold">{$t('kas.home.in_from')}</h2>
      {#each masukKat as k (k.kategori)}<div class="flex justify-between"><span>{k.kategori}</span><span>{rupiah(k.jumlah)}</span></div>{/each}
    </div>
    <div>
      <h2 class="mb-1 font-semibold">{$t('kas.home.out_for')}</h2>
      {#each keluarKat as k (k.kategori)}<div class="flex justify-between"><span>{k.kategori}</span><span>{rupiah(k.jumlah)}</span></div>{/each}
    </div>
  </div>
  <p class="mt-4 text-sm">{$t('kas.home.report_unpaid', { n: ring?.jumlah_tunggakan ?? 0, total: rupiah(ring?.tunggakan ?? 0) })}</p>
</div>
