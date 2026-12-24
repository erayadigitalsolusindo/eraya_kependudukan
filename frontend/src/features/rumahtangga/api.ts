import { api, apiBlob } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { RumahDetail, RumahInput, RumahRingkasan, RumahRow } from './types';

export const listRumah = (p: { page?: number; cari?: string }) =>
  api<Page<RumahRow> & { ringkasan: RumahRingkasan }>(`/rumah-tangga${qs(p)}`);
export const getRumah = (id: number | string) => api<RumahDetail>(`/rumah-tangga/${id}`);
export const createRumah = (input: RumahInput) => api<{ id: number }>('/rumah-tangga', { method: 'POST', body: input });
export const updateRumah = (id: number | string, input: RumahInput) => api(`/rumah-tangga/${id}`, { method: 'PUT', body: input });
export const deleteRumah = (id: number | string) => api(`/rumah-tangga/${id}`, { method: 'DELETE' });

export const addPenghuni = (id: number | string, p: { penduduk_id?: number; keluarga_id?: number }) =>
  api(`/rumah-tangga/${id}/penghuni`, { method: 'POST', body: p });
export const removePenghuni = (id: number | string, pid: number) => api(`/rumah-tangga/${id}/penghuni/${pid}`, { method: 'DELETE' });

/** Foto sebagai object URL (panggil URL.revokeObjectURL bila sudah tidak dipakai). */
export const getRumahFoto = async (id: number | string, fid: number): Promise<string> =>
  URL.createObjectURL(await apiBlob(`/rumah-tangga/${id}/foto/${fid}`));
export const addRumahFoto = (id: number | string, foto: Blob) => api<{ id: number }>(`/rumah-tangga/${id}/foto`, { method: 'POST', raw: foto });
export const deleteRumahFoto = (id: number | string, fid: number) => api(`/rumah-tangga/${id}/foto/${fid}`, { method: 'DELETE' });
