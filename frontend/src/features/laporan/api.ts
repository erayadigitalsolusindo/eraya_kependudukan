import { api } from '$lib/api/client';
import { qs } from '$lib/api/types';
import type { Kategori, LaporanBantuan, MutasiTahunan, Piramida, Ringkasan, Statistik, StatistikWilayah } from './types';

/** `fresh` = lewati cache server (hasil laporan di-cache ±60 detik). */
export const getRingkasan = (fresh = false) => api<Ringkasan>(`/laporan/ringkasan${qs({ fresh: fresh ? 1 : undefined })}`);
export const getStatistik = (kategori: Kategori, fresh = false) => api<Statistik>(`/laporan/statistik${qs({ kategori, fresh: fresh ? 1 : undefined })}`);
export const getPiramida = (wilayah_id: number | '' = '', fresh = false) => api<Piramida>(`/laporan/piramida${qs({ wilayah_id, fresh: fresh ? 1 : undefined })}`);
export const getMutasiTahunan = (tahun: number, fresh = false) => api<MutasiTahunan>(`/laporan/mutasi${qs({ tahun, fresh: fresh ? 1 : undefined })}`);
export const getStatistikWilayah = (fresh = false) => api<StatistikWilayah>(`/laporan/wilayah${qs({ fresh: fresh ? 1 : undefined })}`);
export const getLaporanBantuan = (tahun: number, program_id: number | '' = '', fresh = false) =>
  api<LaporanBantuan>(`/laporan/bantuan${qs({ tahun, program_id: program_id || undefined, fresh: fresh ? 1 : undefined })}`);
