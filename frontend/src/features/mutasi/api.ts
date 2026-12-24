import { api } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { MasukInput, MutasiFilter, MutasiRow, StatusInput } from './types';

export const listMutasi = (f: MutasiFilter) => api<Page<MutasiRow>>(`/mutasi${qs({ ...f })}`);
export const catatMasuk = (input: MasukInput) => api<{ id: number }>('/mutasi/masuk', { method: 'POST', body: input });
export const catatStatus = (input: StatusInput) => api<{ log_id: number }>('/mutasi/status', { method: 'POST', body: input });
export const batalkanStatus = (pendudukId: number) => api(`/mutasi/status/${pendudukId}`, { method: 'DELETE' });
