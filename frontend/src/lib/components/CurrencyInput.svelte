<script lang="ts">
  // Nominal rupiah dengan pemisah ribuan (1.500.000); nilai terikat berupa angka, '' bila kosong.
  let { value = $bindable<number | ''>(''), id }: { value?: number | ''; id?: string } = $props();

  const fmt = (v: number | '') => (v === '' ? '' : new Intl.NumberFormat('id-ID').format(v));
  const shown = $derived(fmt(value));

  function oninput(e: Event) {
    const el = e.currentTarget as HTMLInputElement;
    const digits = el.value.replace(/\D/g, '').slice(0, 12);
    value = digits === '' ? '' : Number(digits);
    el.value = fmt(value); // paksa tampilan terformat walau nilai tidak berubah
  }
</script>

<div class="relative">
  <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm text-gray-500">Rp</span>
  <input {id} class="input pl-9 text-right" inputmode="numeric" autocomplete="off" placeholder="0" value={shown} {oninput} />
</div>
