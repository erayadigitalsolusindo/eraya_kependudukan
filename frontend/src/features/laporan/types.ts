/** Jumlah per jenis kelamin. */
export interface SexCount {
  L: number;
  P: number;
}

export const total = (c: SexCount): number => c.L + c.P;

export interface Ringkasan {
  penduduk: SexCount;
  keluarga: number;
  tanpa_keluarga: number;
  tahun: number;
  lahir: SexCount;
  mati: SexCount;
  masuk: SexCount;
  keluar: SexCount;
}

export type Kategori = 'agama' | 'pendidikan' | 'pekerjaan' | 'status_kawin' | 'warga_negara' | 'golongan_darah' | 'cacat' | 'sakit_menahun';
export const KATEGORI: Kategori[] = ['agama', 'pendidikan', 'pekerjaan', 'status_kawin', 'warga_negara', 'golongan_darah', 'cacat', 'sakit_menahun'];

export interface KodeRow extends SexCount {
  /** kode referensi; 0 = belum diisi */
  kode: number;
  /** nama pekerjaan tambahan desa (kode >= 100) */
  nama?: string;
  jumlah: number;
}

export interface Statistik {
  kategori: Kategori;
  /** kelompok referensi (label: `ref.<ref>.<kode>`) */
  ref: string;
  baris: KodeRow[];
}

export interface Piramida {
  wilayah_id: number;
  /** 16 kelompok umur 5 tahunan: 0-4, 5-9, …, 70-74, 75+ */
  kelompok: SexCount[];
}

export interface BulanRow {
  bulan: number;
  awal: SexCount;
  /** kunci = kode peristiwa (1 lahir, 2 mati, 3 pindah keluar, 4 hilang, 5 pindah masuk, 6 tidak tetap pergi) */
  kejadian: Record<string, SexCount>;
  akhir: SexCount;
}

export interface MutasiTahunan {
  tahun: number;
  bulan: BulanRow[];
  sekarang: SexCount;
}

export interface WilayahStat {
  id: number;
  parent_id: number | null;
  level: 1 | 2 | 3;
  nama: string;
  penduduk: SexCount;
  jumlah: number;
  keluarga: number;
}

export interface StatistikWilayah {
  wilayah: WilayahStat[];
  tanpa_wilayah: { penduduk: SexCount; jumlah: number; keluarga: number };
}

/** Pertambahan (lahir + pindah masuk) dan pengurangan (mati + pindah keluar + hilang + tidak tetap pergi) pada satu bulan. */
export function pertambahan(b: BulanRow): SexCount {
  const g = (k: number): SexCount => b.kejadian[String(k)] ?? { L: 0, P: 0 };
  return { L: g(1).L + g(5).L, P: g(1).P + g(5).P };
}
export function pengurangan(b: BulanRow): SexCount {
  const g = (k: number): SexCount => b.kejadian[String(k)] ?? { L: 0, P: 0 };
  return { L: g(2).L + g(3).L + g(4).L + g(6).L, P: g(2).P + g(3).P + g(4).P + g(6).P };
}

/** Label kelompok umur ke-i. */
export const ageLabel = (i: number, last = 15): string => (i >= last ? `${i * 5}+` : `${i * 5}-${i * 5 + 4}`);

export interface BantuanProgramStat {
  id: number;
  nama: string;
  sumber: string;
  jenis: string;
  sasaran: string;
  nilai: number;
  /** 0 = tanpa batas */
  kuota: number;
  mulai: string;
  selesai: string;
  aktif: boolean;
  /** terdaftar + diterima (tanpa yang dibatalkan) */
  penerima: number;
  diterima: number;
  batal: number;
  /** total jumlah yang sudah diterima */
  tersalur: number;
}

export interface BantuanWilayahStat {
  id: number;
  parent_id: number | null;
  level: 1 | 2 | 3;
  nama: string;
  penerima: number;
  diterima: number;
  tersalur: number;
}

export interface LaporanBantuan {
  tahun: number;
  /** 0 = semua program */
  program_id: number;
  ringkasan: { program: number; program_aktif: number; penerima: number; diterima: number; batal: number; tersalur: number };
  program: BantuanProgramStat[];
  bulan: { bulan: number; diterima: number; tersalur: number }[];
  wilayah: BantuanWilayahStat[];
  tanpa_wilayah: { penerima: number; diterima: number; tersalur: number };
  /** indeks = jumlah program yang sudah diterima warga (3 = tiga atau lebih) */
  sebaran: number[];
}
