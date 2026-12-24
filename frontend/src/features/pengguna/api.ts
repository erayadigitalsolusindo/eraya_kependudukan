import { api } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { Grup, ModulInfo, UserRow } from './types';

export const listUsers = (p: { page?: number; cari?: string }) => api<Page<UserRow>>(`/pengguna${qs(p)}`);

export const createUser = (i: { username: string; nama: string; email: string; password: string; grup_id: number }) =>
  api<{ id: number }>('/pengguna', { method: 'POST', body: i });

export const updateUser = (id: number, i: { nama: string; email: string; grup_id: number; aktif: boolean }) =>
  api(`/pengguna/${id}`, { method: 'PUT', body: i });

export const resetPassword = (id: number, password: string) => api(`/pengguna/${id}/password`, { method: 'POST', body: { password } });

export const listGrup = () => api<Grup[]>('/grup');
export const listModul = () => api<ModulInfo[]>('/modul');
export const createGrup = (i: { nama: string; akses: Record<string, number> }) => api<{ id: number }>('/grup', { method: 'POST', body: i });
export const updateGrup = (id: number, i: { nama: string; akses: Record<string, number> }) => api(`/grup/${id}`, { method: 'PUT', body: i });
export const deleteGrup = (id: number) => api(`/grup/${id}`, { method: 'DELETE' });

export const changeOwnPassword = (old_password: string, new_password: string) =>
  api('/me/password', { method: 'POST', body: { old_password, new_password } });
