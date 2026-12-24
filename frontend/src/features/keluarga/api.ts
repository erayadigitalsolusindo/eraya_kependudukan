import { api } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { KeluargaDetail, KeluargaInput, KeluargaRow } from './types';

export const listKeluarga = (p: { page?: number; cari?: string }) => api<Page<KeluargaRow>>(`/keluarga${qs(p)}`);
export const getKeluarga = (id: number | string) => api<KeluargaDetail>(`/keluarga/${id}`);
export const createKeluarga = (input: KeluargaInput) => api<{ id: number }>('/keluarga', { method: 'POST', body: input });
export const deleteKeluarga = (id: number | string) => api(`/keluarga/${id}`, { method: 'DELETE' });

export const addAnggota = (id: number | string, penduduk_id: number, hubungan_keluarga: number) =>
  api(`/keluarga/${id}/anggota`, { method: 'POST', body: { penduduk_id, hubungan_keluarga } });
export const setHubungan = (id: number | string, pid: number, hubungan_keluarga: number) =>
  api(`/keluarga/${id}/anggota/${pid}`, { method: 'PUT', body: { hubungan_keluarga } });
export const removeAnggota = (id: number | string, pid: number) => api(`/keluarga/${id}/anggota/${pid}`, { method: 'DELETE' });

// Operasi KK (satu transaksi di server; aturan "satu kepala per KK" dijaga di sana).
export interface AnggotaHubungan {
  penduduk_id: number;
  hubungan_keluarga: number;
}
export const gantiKepala = (id: number | string, penduduk_id: number, hubungan_kepala_lama: number) =>
  api(`/keluarga/${id}/ganti-kepala`, { method: 'POST', body: { penduduk_id, hubungan_kepala_lama } });
export const pindahKeluarga = (id: number | string, wilayah_id: number, alamat?: string) =>
  api(`/keluarga/${id}/pindah`, { method: 'POST', body: { wilayah_id, alamat } });
export const pecahKeluarga = (
  id: number | string,
  body: { no_kk: string; wilayah_id?: number; alamat?: string; kepala_penduduk_id: number; anggota: AnggotaHubungan[] }
) => api<{ id: number }>(`/keluarga/${id}/pecah`, { method: 'POST', body });
export const gabungKeluarga = (id: number | string, ke_keluarga_id: number, anggota: AnggotaHubungan[]) =>
  api<{ id: number }>(`/keluarga/${id}/gabung`, { method: 'POST', body: { ke_keluarga_id, anggota } });
