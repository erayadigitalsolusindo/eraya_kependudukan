import { api, apiBlob } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { Penduduk, PendudukDetail, PendudukInput, StatusDasar } from './types';

export interface PendudukQuery {
  page?: number;
  cari?: string;
  lepas?: boolean;
  status?: StatusDasar | 'semua';
  jk?: 'L' | 'P' | '';
}

export const listPenduduk = (p: PendudukQuery) =>
  api<Page<Penduduk>>(`/penduduk${qs({ page: p.page, cari: p.cari, status: p.status, jk: p.jk, lepas: p.lepas ? 1 : undefined })}`);

export const getPenduduk = (id: number | string) => api<PendudukDetail>(`/penduduk/${id}`);
export const createPenduduk = (input: PendudukInput) => api<{ id: number }>('/penduduk', { method: 'POST', body: input });
export const updatePenduduk = (id: number | string, input: PendudukInput) => api(`/penduduk/${id}`, { method: 'PUT', body: input });

export type Referensi = Record<string, number[]>;
let cache: Promise<Referensi> | null = null;
/** Daftar kode referensi dari server; di-cache selama sesi halaman. */
export const getReferensi = (): Promise<Referensi> => (cache ??= api<Referensi>('/referensi').catch((e) => ((cache = null), Promise.reject(e))));

/** Pas foto sebagai object URL (panggil URL.revokeObjectURL bila sudah tidak dipakai); galat bila belum ada. */
export const getFoto = async (id: number | string): Promise<string> => URL.createObjectURL(await apiBlob(`/penduduk/${id}/foto`));
export const putFoto = (id: number | string, foto: Blob) => api(`/penduduk/${id}/foto`, { method: 'PUT', raw: foto });
export const deleteFoto = (id: number | string) => api(`/penduduk/${id}/foto`, { method: 'DELETE' });
