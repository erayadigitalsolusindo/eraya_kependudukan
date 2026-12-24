export interface UserRow {
  id: number;
  username: string;
  nama: string;
  email: string;
  grup_id: number;
  grup: string;
  aktif: boolean;
  last_login: string | null;
}

export interface UserForm {
  id?: number; // ada = ubah
  username: string;
  nama: string;
  email: string;
  password: string; // hanya saat membuat
  grup_id: number | '';
  aktif: boolean;
}

/** Level hak akses per modul: 0 tidak ada, 1 lihat, 2 ubah, 3 hapus. */
export const LEVELS = [0, 1, 2, 3] as const;
export type Level = (typeof LEVELS)[number];

export interface Grup {
  id: number;
  nama: string;
  /** true = grup bawaan sistem (hanya-baca) */
  sistem: boolean;
  jumlah_pengguna: number;
  /** slug modul -> level (>0) */
  akses: Record<string, number>;
}

export interface ModulInfo {
  id: number;
  slug: string;
  nama: string;
  ikon: string;
}

export interface GrupForm {
  id?: number;
  nama: string;
  akses: Record<string, number>;
}
