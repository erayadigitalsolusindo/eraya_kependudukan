import { api } from '$lib/api/client';

export interface Unit {
  id: number;
  /** 0 = unit tingkat atas */
  parent_id: number;
  nama: string;
  jenis: string;
  keterangan: string;
  urut: number;
  aktif: boolean;
}

export interface Anggota {
  id: number;
  unit_id: number;
  /** 0 = bukan tautan ke data warga */
  penduduk_id: number;
  nama: string;
  jabatan: string;
  urut: number;
  mulai: string;
  /** kosong = masih menjabat */
  selesai: string;
  /** warga tertaut punya pas foto */
  ada_foto: boolean;
  /** 'L' | 'P' | '' (tidak tertaut) */
  jk: string;
}

export interface Struktur {
  unit: Unit[];
  anggota: Anggota[];
}

export interface UnitInput {
  parent_id: number;
  nama: string;
  jenis: string;
  keterangan: string;
  urut: number;
  aktif: boolean;
}

export interface AnggotaInput {
  unit_id: number;
  penduduk_id: number;
  nama: string;
  jabatan: string;
  urut: number;
  mulai?: string;
}

export const getStruktur = (riwayat: boolean) => api<Struktur>(`/struktur${riwayat ? '?riwayat=1' : ''}`);

export const tambahUnit = (b: UnitInput) => api<{ id: number }>('/struktur/unit', { method: 'POST', body: b });
export const ubahUnit = (id: number, b: UnitInput) => api(`/struktur/unit/${id}`, { method: 'PUT', body: b });
export const hapusUnit = (id: number) => api(`/struktur/unit/${id}`, { method: 'DELETE' });

export const tambahAnggota = (b: AnggotaInput) => api<{ id: number }>('/struktur/anggota', { method: 'POST', body: b });
export const ubahAnggota = (id: number, b: AnggotaInput) => api(`/struktur/anggota/${id}`, { method: 'PUT', body: b });
export const berhentiAnggota = (id: number) => api(`/struktur/anggota/${id}/berhenti`, { method: 'POST', body: {} });
export const hapusAnggota = (id: number) => api(`/struktur/anggota/${id}`, { method: 'DELETE' });
