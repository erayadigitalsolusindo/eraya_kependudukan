import { api } from '$lib/api/client';
import { qs } from '$lib/api/types';
import type { Ringkasan, TemuanPage } from './types';

/** `fresh` = lewati cache server (hasil di-cache ±60 detik). */
export const getRingkasan = (fresh = false) => api<Ringkasan>(`/kualitas${qs({ fresh: fresh ? 1 : undefined })}`);
export const getTemuan = (kode: string, page: number) => api<TemuanPage>(`/kualitas/${kode}${qs({ page })}`);
