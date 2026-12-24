import { api, apiBlob } from '$lib/api/client';
import { qs } from '$lib/api/types';
import type { AduanDetail, AduanInput, AduanList, AduanStatus } from './types';

export const listAduan = (p: { page?: number; status?: string; kategori?: string; cari?: string }) => api<AduanList>(`/aduan${qs(p)}`);
export const getAduan = (id: number | string) => api<AduanDetail>(`/aduan/${id}`);
export const createAduan = (input: AduanInput) => api<{ id: number; nomor: string }>('/aduan', { method: 'POST', body: input });
export const ubahStatus = (id: number | string, b: { status: AduanStatus; catatan: string; jadwal: string; petugas: string }) =>
  api(`/aduan/${id}/status`, { method: 'POST', body: b });

/** Foto sebagai object URL (panggil URL.revokeObjectURL bila sudah tidak dipakai). */
export const getAduanFoto = async (id: number | string, fid: number): Promise<string> =>
  URL.createObjectURL(await apiBlob(`/aduan/${id}/foto/${fid}`));
export const addAduanFoto = (id: number | string, foto: Blob, tahap: 'laporan' | 'bukti') =>
  api<{ id: number }>(`/aduan/${id}/foto${qs({ tahap })}`, { method: 'POST', raw: foto });
export const deleteAduanFoto = (id: number | string, fid: number) => api(`/aduan/${id}/foto/${fid}`, { method: 'DELETE' });
