import { api } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { IuranJenis, Ringkasan, Tagihan, Transaksi, TransaksiInput } from './types';

export const getRingkasan = (tahun?: number) => api<Ringkasan>(`/kas/ringkasan${qs({ tahun })}`);
export const listTransaksi = (p: { page?: number; jenis?: string; dari?: string; sampai?: string; cari?: string }) =>
  api<Page<Transaksi>>(`/kas/transaksi${qs(p)}`);
export const createTransaksi = (input: TransaksiInput) => api<{ id: number }>('/kas/transaksi', { method: 'POST', body: input });
export const batalTransaksi = (id: number, alasan: string) => api(`/kas/transaksi/${id}/batal`, { method: 'POST', body: { alasan } });

export const listJenis = () => api<{ data: IuranJenis[] }>('/kas/iuran-jenis');
export const createJenis = (b: { nama: string; nominal: number }) => api<{ id: number }>('/kas/iuran-jenis', { method: 'POST', body: b });
export const updateJenis = (id: number, b: { nama: string; nominal: number; aktif: boolean }) =>
  api(`/kas/iuran-jenis/${id}`, { method: 'PUT', body: b });

export const listTagihan = (p: { page?: number; periode?: string; jenis_id?: number | ''; status?: string; cari?: string }) =>
  api<Page<Tagihan> & { total_belum: number; total_lunas: number }>(`/kas/tagihan${qs(p)}`);
export const generateTagihan = (jenis_id: number, periode: string) =>
  api<{ dibuat: number }>('/kas/tagihan/generate', { method: 'POST', body: { jenis_id, periode } });
export const bayarTagihan = (id: number, tanggal: string, jumlah?: number) =>
  api<{ transaksi_id: number }>(`/kas/tagihan/${id}/bayar`, { method: 'POST', body: { tanggal, jumlah: jumlah ?? 0 } });
