import type { Sex } from '$features/penduduk/types';

export interface RumahRow {
  id: number;
  no_rumah: string;
  nama: string;
  alamat: string;
  wilayah_id: number;
  wilayah: string;
  jumlah_penghuni: number;
  jumlah_foto: number;
  penghuni: string;
}

export interface RumahRingkasan {
  jumlah_rumah: number;
  jumlah_penghuni: number;
  penduduk_tanpa_rumah: number;
}

export interface Penghuni {
  id: number;
  nik: string;
  nama: string;
  jenis_kelamin: Sex;
  tanggal_lahir: string;
  hubungan_keluarga: number;
  no_kk: string;
  keluarga_id: number | null;
}

export interface RumahDetail {
  id: number;
  no_rumah: string;
  nama: string;
  alamat: string;
  patokan: string;
  wilayah_id: number;
  wilayah: string;
  latitude: number | null;
  longitude: number | null;
  penghuni: Penghuni[];
  foto: { id: number }[];
}

export interface RumahInput {
  no_rumah: string;
  nama: string;
  wilayah_id: number;
  alamat: string;
  patokan: string;
  latitude: number | null;
  longitude: number | null;
}
