import type { Sex } from '$features/penduduk/types';

/** Kode peristiwa penduduk; label ada di kamus `event.<kode>`. */
export const EVENT = { LAHIR: 1, MATI: 2, PINDAH_KELUAR: 3, HILANG: 4, PINDAH_MASUK: 5, PERGI: 6 } as const;
export type EventCode = (typeof EVENT)[keyof typeof EVENT];
export const EVENT_CODES: EventCode[] = [1, 2, 3, 4, 5, 6];
export type StatusEventCode = 2 | 3 | 4 | 6;

export const EVENT_COLOR: Record<EventCode, string> = {
  1: 'bg-green-100 text-green-800',
  2: 'bg-gray-200 text-gray-800',
  3: 'bg-orange-100 text-orange-800',
  4: 'bg-red-100 text-red-800',
  5: 'bg-blue-100 text-blue-800',
  6: 'bg-yellow-100 text-yellow-800'
};

/** status_dasar penduduk -> kode peristiwa yang menyebabkannya (untuk tombol "batalkan"). */
export const STATUS_TO_EVENT: Record<string, EventCode> = { mati: 2, pindah: 3, hilang: 4, pergi: 6 };

export interface MutasiRow {
  id: number;
  penduduk_id: number;
  nik: string;
  nama: string;
  kode_peristiwa: EventCode;
  tgl_peristiwa: string;
  tgl_lapor: string;
  no_kk: string;
  detail: Record<string, string>;
  catatan: string;
  status_dasar: string;
}

export interface MasukInput {
  jenis: 'lahir' | 'pindah_masuk';
  nik: string;
  nama: string;
  jenis_kelamin: Sex;
  tempat_lahir: string;
  tanggal_lahir: string;
  nama_ayah: string;
  nama_ibu: string;
  alamat: string;
  tgl_peristiwa: string;
  catatan: string;
  keluarga_id: number;
  hubungan_keluarga: number;
  detail: Record<string, string>;
}

export interface StatusInput {
  penduduk_id: number;
  kode_peristiwa: StatusEventCode;
  tgl_peristiwa: string;
  tgl_lapor: string;
  catatan: string;
  detail: Record<string, string>;
}

export interface MutasiFilter {
  page: number;
  kode: number;
  dari: string;
  sampai: string;
  cari: string;
}
