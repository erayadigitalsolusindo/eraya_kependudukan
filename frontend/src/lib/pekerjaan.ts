import { derived, writable } from 'svelte/store';
import { api } from '$lib/api/client';
import { locale, t, type MessageKey } from '$lib/i18n';

export interface PekerjaanKustom {
  kode: number;
  nama: string;
}

/** Pilihan master data (tabel master_data di server). */
export interface MasterItem {
  kode: number;
  nama_id: string;
  nama_en: string;
  aktif: boolean;
  urut: number;
}
export type MasterData = Record<string, MasterItem[]>;

/** Pekerjaan tambahan desa yang sudah disetujui Administrator desa (kode >= 100). */
export const pekerjaanKustom = writable<PekerjaanKustom[]>([]);
/** Master data per kelompok (agama, pendidikan, dst.). */
export const masterData = writable<MasterData>({});

/** Muat pekerjaan tambahan desa + master data; dipanggil halaman yang menampilkan/memilih data referensi. */
export async function muatRef(): Promise<void> {
  await Promise.all([
    api<PekerjaanKustom[]>('/pekerjaan/disetujui').then((v) => pekerjaanKustom.set(v)).catch(() => {}),
    api<MasterData>('/master').then((v) => masterData.set(v)).catch(() => {})
  ]);
}

/** Label data referensi menurut bahasa aktif. Urutan: master data -> pekerjaan tambahan desa -> kamus bawaan. */
export const refText = derived([t, locale, pekerjaanKustom, masterData], ([$t, $l, $kustom, $master]) => (group: string, code: number | null | undefined): string => {
  if (!code) return '';
  const m = $master[group]?.find((i) => i.kode === code);
  if (m) return $l === 'en' ? m.nama_en : m.nama_id;
  if (group === 'pekerjaan' && code >= 100) return $kustom.find((k) => k.kode === code)?.nama ?? '';
  return $t(`ref.${group}.${code}` as MessageKey);
});
