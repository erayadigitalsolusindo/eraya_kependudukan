import { api } from '$lib/api/client';
import { qs } from '$lib/api/types';

export type UsulanStatus = 'menunggu' | 'disetujui' | 'ditolak';

export interface Usulan {
  id: number;
  nama: string;
  status: UsulanStatus;
  kode: number;
  alasan: string;
  tanggal: string;
  pengaju: string;
  /** penduduk yang memakai teks ini */
  jumlah: number;
}

export const listUsulan = (status: UsulanStatus) => api<Usulan[]>(`/pekerjaan/usulan${qs({ status })}`);
export const setujuiUsulan = (id: number, nama: string) =>
  api<{ kode: number; penduduk: number }>(`/pekerjaan/usulan/${id}/setujui`, { method: 'POST', body: { nama } });
export const tolakUsulan = (id: number, alasan: string) => api(`/pekerjaan/usulan/${id}/tolak`, { method: 'POST', body: { alasan } });
