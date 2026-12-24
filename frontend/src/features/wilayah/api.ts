import { api } from '$lib/api/client';
import type { Wilayah, WilayahLevel } from './types';

export const listWilayah = () => api<Wilayah[]>('/wilayah');

export const createWilayah = (input: { parent_id: number | null; level: WilayahLevel; nama: string }) =>
  api<{ id: number }>('/wilayah', { method: 'POST', body: input });

export const updateWilayah = (id: number, nama: string) => api(`/wilayah/${id}`, { method: 'PUT', body: { nama } });

/** Menghapus wilayah beserta seluruh sub-wilayah dan semua datanya (keluarga, penduduk, dst). */
export const deleteWilayah = (id: number) => api(`/wilayah/${id}?cascade=1`, { method: 'DELETE' });
