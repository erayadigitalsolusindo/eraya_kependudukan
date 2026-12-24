import { api, apiBlob } from '$lib/api/client';
import { qs } from '$lib/api/types';
import type { FormatBerkas, HasilImpor, ImporOpsi, ImporRow, Pratinjau } from './types';

function form(file: File, o: ImporOpsi): FormData {
  const f = new FormData();
  f.append('file', file);
  if (o.lewati_error) f.append('lewati_error', '1');
  if (o.buat_wilayah) f.append('buat_wilayah', '1');
  return f;
}

/** Validasi berkas tanpa menyimpan apa pun. */
export const pratinjauImpor = (file: File, o: ImporOpsi) => api<Pratinjau>('/penduduk/impor/pratinjau', { method: 'POST', form: form(file, o) });
/** Simpan; server memvalidasi ulang dan menolak seluruh berkas bila ada masalah (kecuali `lewati_error`). */
export const jalankanImpor = (file: File, o: ImporOpsi) => api<HasilImpor>('/penduduk/impor', { method: 'POST', form: form(file, o) });
export const listImpor = () => api<{ data: ImporRow[] }>('/penduduk/impor');
export const batalkanImpor = (id: number) => api(`/penduduk/impor/${id}`, { method: 'DELETE' });

export const unduhTemplate = (format: FormatBerkas, pemisah = ';') => apiBlob(`/penduduk/impor/template${qs({ format, pemisah })}`);
export const unduhEkspor = (format: FormatBerkas, semua: boolean, pemisah = ';') =>
  apiBlob(`/penduduk/ekspor${qs({ format, pemisah, status: semua ? 'semua' : undefined })}`);

/** Simpan blob sebagai berkas unduhan. */
export function simpanBerkas(blob: Blob, nama: string) {
  const u = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = u;
  a.download = nama;
  a.click();
  setTimeout(() => URL.revokeObjectURL(u), 10_000);
}
