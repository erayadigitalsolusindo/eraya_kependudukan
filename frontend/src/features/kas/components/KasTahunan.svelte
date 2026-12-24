<script lang="ts">
  // Laporan tahunan: saldo awal tahun, masuk/keluar tiap bulan, saldo akhir, dan rincian per kategori. Bisa dicetak.
  import type { Ringkasan } from '$features/kas/types';
  import { t, tr } from '$lib/i18n';
  import { rupiah } from '$lib/utils/rupiah';

  let { ring, tahun = $bindable(), onyear }: { ring: Ringkasan | null; tahun: number; onyear: () => void } = $props();

  const bulanNama = $derived(tr('kas.months').split(','));
  const masuk = $derived((ring?.bulan ?? []).reduce((a, b) => a + b.masuk, 0));
  const keluar = $derived((ring?.bulan ?? []).reduce((a, b) => a + b.keluar, 0));
  const awal = $derived(ring?.saldo_awal_tahun ?? 0);
  const akhir = $derived(awal + masuk - keluar);
  // saldo akhir tiap bulan (berjalan dari saldo awal tahun)
  const baris = $derived.by(() => {
    let s = awal;
    return (ring?.bulan ?? []).map((b) => {
      s += b.masuk - b.keluar;
      return { ...b, saldo: s };
    });
  });
  const masukKat = $derived((ring?.kategori ?? []).filter((k) => k.jenis === 'masuk'));
  const keluarKat = $derived((ring?.kategori ?? []).filter((k) => k.jenis === 'keluar'));
</script>

<div class="kas-laporan">
<div class="no-print mb-4 flex flex-wrap items-center gap-2 print:hidden">
  <label class="font-medium" for="kt-tahun">{$t('kas.year')}</label>
  <input id="kt-tahun" class="input !w-28" type="number" min="2000" max="2100" bind:value={tahun} onchange={onyear} />
  <button class="btn-default ml-auto" onclick={() => window.print()}><i class="fas fa-print"></i> {$t('kas.year.print')}</button>
</div>

<h2 class="mb-3 hidden text-xl font-bold print:block">{$t('kas.year.title', { tahun })}</h2>

<div class="mb-4 grid grid-cols-2 gap-3 md:grid-cols-4">
  <div class="card p-4"><div class="text-sm text-gray-500">{$t('kas.year.start', { tahun })}</div><div class="text-xl font-semibold {awal < 0 ? 'text-red-600' : ''}">{rupiah(awal)}</div></div>
  <div class="card p-4"><div class="text-sm text-gray-500">{$t('kas.in')}</div><div class="text-xl font-semibold text-green-700">{rupiah(masuk)}</div></div>
  <div class="card p-4"><div class="text-sm text-gray-500">{$t('kas.out')}</div><div class="text-xl font-semibold text-red-600">{rupiah(keluar)}</div></div>
  <div class="card bg-primary p-4 text-white print:border print:bg-white print:text-black"><div class="text-sm opacity-90">{$t('kas.year.end', { tahun })}</div><div class="text-xl font-bold">{rupiah(akhir)}</div></div>
</div>
<p class="mb-3 text-sm text-gray-500 print:hidden">{$t('kas.year.hint')}</p>

<div class="mb-4 overflow-x-auto">
  <table class="w-full border border-gray-200 text-sm">
    <thead class="bg-gray-50 text-left">
      <tr>
        <th class="border-b p-2">{$t('kas.year.month')}</th><th class="border-b p-2 text-right">{$t('kas.in')}</th>
        <th class="border-b p-2 text-right">{$t('kas.out')}</th><th class="border-b p-2 text-right">{$t('kas.year.cash_end')}</th>
      </tr>
    </thead>
    <tbody>
      {#each baris as b (b.bulan)}
        <tr class={b.masuk === 0 && b.keluar === 0 ? 'text-gray-400' : ''}>
          <td class="border-b p-2">{bulanNama[b.bulan - 1]}</td>
          <td class="border-b p-2 text-right">{b.masuk ? rupiah(b.masuk) : '-'}</td>
          <td class="border-b p-2 text-right">{b.keluar ? rupiah(b.keluar) : '-'}</td>
          <td class="border-b p-2 text-right {b.saldo < 0 ? 'text-red-600' : ''}">{rupiah(b.saldo)}</td>
        </tr>
      {/each}
    </tbody>
    <tfoot>
      <tr class="bg-gray-50 font-semibold">
        <td class="p-2">{$t('kas.year.total')}</td><td class="p-2 text-right">{rupiah(masuk)}</td><td class="p-2 text-right">{rupiah(keluar)}</td><td class="p-2 text-right">{rupiah(akhir)}</td>
      </tr>
    </tfoot>
  </table>
</div>

<div class="grid gap-3 md:grid-cols-2">
  {#each [{ judul: 'kas.home.in_from', daftar: masukKat, total: masuk }, { judul: 'kas.home.out_for', daftar: keluarKat, total: keluar }] as blok (blok.judul)}
    <div class="card p-4">
      <h4 class="mb-2 font-medium">{$t(blok.judul as 'kas.home.in_from')}</h4>
      {#each blok.daftar as k (k.kategori)}
        <div class="flex justify-between border-b border-gray-100 py-1 text-sm">
          <span>{k.kategori}</span>
          <span>{rupiah(k.jumlah)} <span class="text-xs text-gray-400">({blok.total ? Math.round((k.jumlah / blok.total) * 100) : 0}%)</span></span>
        </div>
      {:else}
        <p class="text-sm text-gray-500">{$t('kas.year.none')}</p>
      {/each}
    </div>
  {/each}
</div>
</div>
