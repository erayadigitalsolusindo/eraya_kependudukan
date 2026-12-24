import { api, apiBlob } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type {
  ArsipDetail, ArsipRow, KodeGroup, Pamong, PamongInput, Profil, SuratInput, SuratStatus, TemplateDetail, TemplateInput, TemplateRow
} from './types';

// arsip
export const listSurat = (p: { page?: number; status?: SuratStatus | ''; tahun?: number | ''; cari?: string }) => api<Page<ArsipRow>>(`/surat${qs(p)}`);
export const getSurat = (id: number | string) => api<ArsipDetail>(`/surat/${id}`);
export const previewSurat = (i: SuratInput) => api<{ dokumen: string }>('/surat/preview', { method: 'POST', body: i });
export const createSurat = (i: SuratInput) => api<{ id: number }>('/surat', { method: 'POST', body: i });
export const updateSurat = (id: number | string, i: SuratInput) => api(`/surat/${id}`, { method: 'PUT', body: i });
export const deleteSurat = (id: number | string) => api(`/surat/${id}`, { method: 'DELETE' });
export const terbitkanSurat = (id: number | string) => api<{ nomor_surat: string }>(`/surat/${id}/terbitkan`, { method: 'POST' });
export const batalkanSurat = (id: number | string, alasan: string) => api(`/surat/${id}/batal`, { method: 'POST', body: { alasan } });
export const downloadPdf = (id: number | string) => apiBlob(`/surat/${id}/pdf`);

// template
export const listTemplate = (aktif = false) => api<TemplateRow[]>(`/surat/template${aktif ? '?aktif=1' : ''}`);
export const getTemplate = (id: number | string) => api<TemplateDetail>(`/surat/template/${id}`);
export const createTemplate = (i: TemplateInput) => api<{ id: number }>('/surat/template', { method: 'POST', body: i });
/** Pada template bawaan, id yang dikembalikan adalah id versi desa. */
export const updateTemplate = (id: number | string, i: TemplateInput) => api<{ id: number }>(`/surat/template/${id}`, { method: 'PUT', body: i });
/** Hapus versi desa; mengembalikan id template bawaan. */
export const resetTemplate = (id: number | string) => api<{ id: number }>(`/surat/template/${id}/kembalikan`, { method: 'POST' });
export const copyTemplate = (id: number | string) => api<{ id: number }>(`/surat/template/${id}/salin`, { method: 'POST' });
export const deleteTemplate = (id: number | string) => api(`/surat/template/${id}`, { method: 'DELETE' });
export const listKode = () => api<KodeGroup[]>('/surat/kode');

// perangkat & identitas
export const listPamong = () => api<Pamong[]>('/surat/pamong');
export const createPamong = (i: PamongInput) => api<{ id: number }>('/surat/pamong', { method: 'POST', body: i });
export const updatePamong = (id: number, i: PamongInput) => api(`/surat/pamong/${id}`, { method: 'PUT', body: i });
export const deletePamong = (id: number) => api(`/surat/pamong/${id}`, { method: 'DELETE' });
export const getProfil = () => api<Profil>('/surat/profil');
export const updateProfil = (i: Profil) => api('/surat/profil', { method: 'PUT', body: i });
