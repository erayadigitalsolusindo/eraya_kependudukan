export interface AuditRow {
  id: number;
  waktu: string;
  user_id: number;
  user: string;
  aksi: string;
  entitas: string;
  entitas_id: string;
  /** nama penduduk / No. KK, bila entitasnya masih ada */
  label: string | null;
  data: AuditData | null;
}

/** Perubahan baru memakai lama/baru (hanya kolom yang berubah); catatan lama berupa snapshot baris utuh. */
export type AuditData = { lama?: Record<string, unknown>; baru?: Record<string, unknown> } & Record<string, unknown>;

export interface AuditFilter {
  page: number;
  entitas: string;
  aksi: string;
  dari: string;
  sampai: string;
}

export interface RiwayatItem {
  sumber: 'peristiwa' | 'keluarga' | 'audit';
  waktu: string;
  kode?: number;
  aksi?: string;
  user: string;
  tgl_peristiwa?: string;
  keluarga_id?: number;
  penduduk_id?: number;
  detail: Record<string, unknown>;
}

export const AUDIT_ENTITIES = ['penduduk', 'keluarga', 'surat', 'impor', 'bantuan_program', 'bantuan_penerima'] as const;
export const AUDIT_ACTIONS = ['create', 'update', 'hapus', 'batal_peristiwa', 'batal_surat', 'unduh_ktp', 'impor', 'impor_batal', 'ekspor', 'salurkan', 'batal_bantuan', 'foto_tambah', 'foto_hapus'] as const;
/** Kode peristiwa keluarga (log_keluarga); label di kamus `kevent.<kode>`. */
export const KEVENT_CODES = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12] as const;
