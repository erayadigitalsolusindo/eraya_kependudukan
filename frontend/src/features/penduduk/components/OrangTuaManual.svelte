<script lang="ts">
  import { listPenduduk } from '../api';
  import { t } from '$lib/i18n';

  // Isian manual orang tua yang tidak terdaftar di desa ini (mis. tinggal di desa lain): NIK + nama.
  let { nik = $bindable(''), nama = $bindable('') }: { nik: string; nama: string } = $props();

  let cek = $state<'' | 'cari' | 'ada' | 'tidak'>('');
  let ditemukan = $state('');

  $effect(() => {
    const n = nik;
    ditemukan = '';
    if (!/^\d{16}$/.test(n)) {
      cek = '';
      return;
    }
    cek = 'cari';
    let batal = false;
    listPenduduk({ cari: n, status: 'semua' })
      .then((r) => {
        if (batal) return;
        const p = r.data.find((x) => x.nik === n);
        cek = p ? 'ada' : 'tidak';
        ditemukan = p ? p.nama : '';
      })
      .catch(() => !batal && (cek = ''));
    return () => (batal = true);
  });
</script>

<div class="grid gap-2">
  <input class="input" inputmode="numeric" maxlength="16" placeholder={$t('penduduk.parent_manual_nik')} value={nik}
    oninput={(e) => (nik = e.currentTarget.value.replace(/\D/g, '').slice(0, 16))} />
  <input class="input" maxlength="100" placeholder={$t('penduduk.parent_manual_nama')} bind:value={nama} />
  {#if cek === 'ada'}
    <p class="text-xs text-green-700"><i class="fas fa-circle-check"></i> {$t('penduduk.parent_manual_found', { name: ditemukan })}</p>
  {:else if cek === 'tidak'}
    <p class="text-xs text-amber-700"><i class="fas fa-triangle-exclamation"></i> {$t('penduduk.parent_manual_outside')}</p>
  {/if}
</div>
