import { api, apiBlob } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { JejakItem, Penerima, Program, ProgramInput } from './types';

export const listProgram = () => api<{ data: Program[] }>('/bantuan');
export const getProgram = (id: number | string) => api<Program>(`/bantuan/${id}`);
export const createProgram = (b: ProgramInput) => api<{ id: number }>('/bantuan', { method: 'POST', body: b });
export const updateProgram = (id: number | string, b: ProgramInput & { aktif: boolean }) => api(`/bantuan/${id}`, { method: 'PUT', body: b });

export const listPenerima = (id: number | string, p: { page?: number; status?: string; cari?: string }) =>
  api<Page<Penerima>>(`/bantuan/${id}/penerima${qs(p)}`);
export const daftarPenerima = (id: number | string, b: { penduduk_id?: number; keluarga_id?: number; catatan: string }) =>
  api<{ id: number }>(`/bantuan/${id}/penerima`, { method: 'POST', body: b });
export const salurkan = (pid: number, b: { tanggal: string; jumlah?: number; catatan: string }) =>
  api(`/bantuan/penerima/${pid}/salurkan`, { method: 'POST', body: b });
export const batalPenerima = (pid: number, alasan: string) => api(`/bantuan/penerima/${pid}/batal`, { method: 'POST', body: { alasan } });
export const getJejak = (pid: number) => api<{ data: JejakItem[] }>(`/bantuan/penerima/${pid}/riwayat`);
export const listFoto = (pid: number) => api<{ data: { id: number; waktu: string; oleh: string }[] }>(`/bantuan/penerima/${pid}/foto`);
/** Foto sebagai object URL (panggil URL.revokeObjectURL bila sudah tidak dipakai). */
export const getFotoUrl = async (pid: number, fid: number): Promise<string> => URL.createObjectURL(await apiBlob(`/bantuan/penerima/${pid}/foto/${fid}`));
export const addFoto = (pid: number, foto: Blob) => api<{ id: number }>(`/bantuan/penerima/${pid}/foto`, { method: 'POST', raw: foto });
export const deleteFoto = (pid: number, fid: number) => api(`/bantuan/penerima/${pid}/foto/${fid}`, { method: 'DELETE' });
export const bantuanWarga = (p: { penduduk_id?: number; keluarga_id?: number }) => api<{ data: Penerima[] }>(`/bantuan/warga${qs(p)}`);
