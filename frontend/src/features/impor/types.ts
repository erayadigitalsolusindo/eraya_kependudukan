export interface ImporOpsi {
  /** impor baris yang sehat saja; KK yang memuat baris bermasalah dilewati utuh */
  lewati_error: boolean;
  /** buat dusun/RW/RT yang belum ada */
  buat_wilayah: boolean;
}

export interface ImporMasalah {
  baris: number;
  kolom: string;
  /** kode masalah; label di kamus `impor.err.<kode>` */
  kode: string;
  nilai?: string;
}

export interface ImporContoh {
  baris: number;
  data: Record<string, string>;
  ok: boolean;
}

export interface Pratinjau {
  total: number;
  akan_diimpor: number;
  dilewati: number;
  keluarga: number;
  /** [dusun, RW, RT] yang akan dibuat */
  wilayah_baru: [number, number, number];
  /** NIK ayah/ibu berbeda yang tidak ada di desa ini maupun di berkas */
  ortu_luar_desa: number;
  masalah_total: number;
  masalah: ImporMasalah[];
  contoh: ImporContoh[];
  kolom_dikenal: string[];
  kolom_diabaikan: string[] | null;
}

export interface HasilImpor {
  id: number;
  penduduk: number;
  keluarga: number;
  wilayah: number;
  dilewati: number;
}

export interface ImporRow {
  id: number;
  nama_file: string;
  penduduk: number;
  keluarga: number;
  wilayah: number;
  dilewati: number;
  status: 'selesai' | 'dibatalkan';
  waktu: string;
  oleh: string;
  dibatalkan_at: string | null;
  dibatalkan_oleh: string;
}

export type FormatBerkas = 'xlsx' | 'csv';

/** Kolom berkas impor (sama dengan template server) beserta apakah wajib. */
export const IMPOR_KOLOM: { nama: string; wajib: boolean }[] = [
  { nama: 'nik', wajib: true },
  { nama: 'nama', wajib: true },
  { nama: 'jenis_kelamin', wajib: true },
  { nama: 'tempat_lahir', wajib: false },
  { nama: 'tanggal_lahir', wajib: true },
  { nama: 'agama', wajib: false },
  { nama: 'pendidikan', wajib: false },
  { nama: 'pekerjaan', wajib: false },
  { nama: 'status_kawin', wajib: false },
  { nama: 'golongan_darah', wajib: false },
  { nama: 'warga_negara', wajib: false },
  { nama: 'status_tinggal', wajib: false },
  { nama: 'nama_ayah', wajib: false },
  { nama: 'nama_ibu', wajib: false },
  { nama: 'telepon', wajib: false },
  { nama: 'alamat', wajib: false },
  { nama: 'dusun', wajib: false },
  { nama: 'rw', wajib: false },
  { nama: 'rt', wajib: false },
  { nama: 'no_kk', wajib: false },
  { nama: 'hubungan_keluarga', wajib: false }
];

/** Kelompok kode referensi yang dipakai kolom impor (label di kamus `ref.<kelompok>.<kode>`). */
export const IMPOR_REF = ['agama', 'pendidikan', 'pekerjaan', 'status_kawin', 'golongan_darah', 'warga_negara'] as const;

export const IMPOR_ERR_KODE = [
  'wajib', 'tidak_valid', 'tanggal_tak_valid', 'format_angka', 'nik_dobel_file', 'nik_terdaftar', 'kk_terdaftar', 'kk_tanpa_kepala',
  'kk_kepala_ganda', 'kk_beda_wilayah', 'kk_butuh_rt', 'wilayah_tak_ada', 'wilayah_tak_lengkap', 'kk_dilewati'
] as const;
