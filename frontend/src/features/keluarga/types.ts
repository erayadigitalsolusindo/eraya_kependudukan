import type { Sex } from '$features/penduduk/types';

/** Kode SHDK (status hubungan dalam keluarga); label ada di kamus `shdk.<kode>`. */
export const SHDK_KEPALA = 1;
export const SHDK_CODES = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11] as const;
export type ShdkCode = (typeof SHDK_CODES)[number];

export interface KeluargaRow {
  id: number;
  no_kk: string;
  kepala: string;
  nik_kepala: string;
  alamat: string;
  wilayah_id: number;
  wilayah: string;
  jumlah_anggota: number;
}

export interface Anggota {
  id: number;
  nik: string;
  nama: string;
  jenis_kelamin: Sex;
  tanggal_lahir: string;
  hubungan_keluarga: number;
  status_dasar: string;
  tempat_lahir: string;
  agama: number;
  pendidikan: number;
  pekerjaan: number;
  status_kawin: number;
  golongan_darah: number;
  warga_negara: number;
  nama_ayah: string;
  nama_ibu: string;
  no_paspor: string;
  no_kitas: string;
  tanggal_perkawinan: string;
  tanggal_perceraian: string;
}

/** Kop Kartu Keluarga: identitas desa & RT/RW kartu. */
export interface KopKK {
  desa: string;
  kecamatan: string;
  kabupaten: string;
  provinsi: string;
  rt: string;
  rw: string;
  dusun: string;
}

export interface KeluargaDetail {
  id: number;
  no_kk: string;
  alamat: string;
  wilayah_id: number;
  wilayah: string;
  kepala_penduduk_id: number | null;
  tgl_cetak_kk: string;
  kop: KopKK;
  anggota: Anggota[];
}

export interface KeluargaInput {
  no_kk: string;
  wilayah_id: number;
  alamat: string;
  kepala_penduduk_id: number;
}
