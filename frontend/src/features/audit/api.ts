import { api } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { AuditFilter, AuditRow, RiwayatItem } from './types';

export const listAudit = (f: AuditFilter) => api<Page<AuditRow>>(`/audit${qs({ ...f })}`);
export const getRiwayatPenduduk = (id: number) => api<{ data: RiwayatItem[] }>(`/penduduk/${id}/riwayat`);
export const getRiwayatKeluarga = (id: number) => api<{ data: RiwayatItem[] }>(`/keluarga/${id}/riwayat`);
