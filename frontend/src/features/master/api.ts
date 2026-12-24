import { api } from '$lib/api/client';
import { qs } from '$lib/api/types';

/** Kelompok yang dikelola sebagai master data (urutan tab). */
export const KELOMPOK = [
  'pendidikan',
  'cacat',
  'sakit_menahun',
  'asuransi',
  'cara_kb',
  'tempat_dilahirkan',
  'penolong_kelahiran',
  'agama',
  'golongan_darah',
  'jenis_kelahiran',
  'ktp_el'
] as const;
export type Kelompok = (typeof KELOMPOK)[number];

export type PermohonanStatus = 'menunggu' | 'selesai' | 'ditolak';

export interface Permohonan {
  id: number;
  desa_id: number;
  desa: string;
  kelompok: Kelompok;
  nama: string;
  catatan: string;
  status: PermohonanStatus;
  alasan: string;
  kode: number;
  pengaju: string;
  tanggal: string;
}

export interface MasterInput {
  nama_id: string;
  nama_en: string;
}

export const tambahMaster = (k: Kelompok, b: MasterInput) => api<{ kode: number }>(`/master/${k}`, { method: 'POST', body: b });
export const ubahMaster = (k: Kelompok, kode: number, b: MasterInput & { aktif: boolean; urut: number }) =>
  api(`/master/${k}/${kode}`, { method: 'PUT', body: b });

export const listPermohonan = (status: PermohonanStatus) => api<Permohonan[]>(`/master/permohonan${qs({ status })}`);
export const ajukanPermohonan = (b: { kelompok: Kelompok; nama: string; catatan: string }) =>
  api<{ id: number }>('/master/permohonan', { method: 'POST', body: b });
export const selesaikanPermohonan = (id: number, b: Partial<MasterInput>) => api<{ kode: number | null }>(`/master/permohonan/${id}/selesai`, { method: 'POST', body: b });
export const tolakPermohonan = (id: number, alasan: string) => api(`/master/permohonan/${id}/tolak`, { method: 'POST', body: { alasan } });
