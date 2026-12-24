<script lang="ts">
  import { onMount } from 'svelte';
  import { getReferensi } from '$features/penduduk/api';
  import Select from '$lib/components/Select.svelte';
  import { t, type MessageKey } from '$lib/i18n';
  import { locale } from '$lib/i18n';
  import { masterData, muatRef, pekerjaanKustom } from '$lib/pekerjaan';

  // Pilihan data referensi: kode dari server (/referensi), label dari kamus `ref.<kelompok>.<kode>`.
  let { id, group, value = $bindable<number | ''>(''), required = false }: { id?: string; group: string; value?: number | ''; required?: boolean } = $props();

  let codes = $state<number[]>([]);
  onMount(async () => {
    codes = (await getReferensi())[group] ?? [];
    await muatRef();
  });
  // Master data (dinamis) bila kelompok ini dikelola di server; selain itu kode baku + kamus. Pilihan nonaktif hanya muncul bila sedang terpilih.
  const baku = $derived(
    $masterData[group]
      ? $masterData[group]
          .filter((i) => i.aktif || i.kode === value)
          .map((i) => ({ value: i.kode, label: $locale === 'en' ? i.nama_en : i.nama_id }))
      : codes.map((c) => ({ value: c, label: $t(`ref.${group}.${c}` as MessageKey) }))
  );
  // Pekerjaan tambahan desa (sudah disetujui) disisipkan sebelum "Lainnya" (kode terakhir) agar "Lainnya" tetap di bawah.
  const options = $derived(
    group === 'pekerjaan' && $pekerjaanKustom.length
      ? [...baku.slice(0, -1), ...$pekerjaanKustom.map((k) => ({ value: k.kode, label: k.nama })), ...baku.slice(-1)]
      : baku
  );
</script>

<Select {id} {options} {required} placeholder={$t('penduduk.select_ph')} bind:value />
