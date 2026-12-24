import { api } from '$lib/api/client';
import type { Desa, DesaCreateInput, DesaInput } from './types';

export const listDesa = () => api<Desa[]>('/desa');
export const createDesa = (input: DesaCreateInput) => api<{ id: number }>('/desa', { method: 'POST', body: input });
/** Menghapus desa beserta seluruh datanya; `konfirmasi` harus sama persis dengan nama desa. */
export const deleteDesa = (id: number, konfirmasi: string) =>
  api(`/desa/${id}?konfirmasi=${encodeURIComponent(konfirmasi)}`, { method: 'DELETE' });
export const updateDesa = (id: number, input: DesaInput) => api(`/desa/${id}`, { method: 'PUT', body: input });
