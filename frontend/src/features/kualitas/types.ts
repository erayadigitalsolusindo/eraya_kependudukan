export type Tingkat = 'error' | 'warn' | 'info';
export type Entitas = 'penduduk' | 'keluarga';

export interface RingkasanRow {
  kode: string;
  tingkat: Tingkat;
  entitas: Entitas;
  jumlah: number;
}

export interface Ringkasan {
  data: RingkasanRow[];
  dihitung: string;
}

export interface TemuanRow {
  id: number;
  info: string;
  /** penduduk */
  nik?: string;
  nama?: string;
  /** keluarga */
  kepala?: string;
  no_kk: string;
}

export interface TemuanPage {
  kode: string;
  tingkat: Tingkat;
  entitas: Entitas;
  data: TemuanRow[];
  total: number;
  page: number;
  size: number;
}

export const TINGKAT_COLOR: Record<Tingkat, string> = {
  error: 'bg-red-100 text-red-800',
  warn: 'bg-yellow-100 text-yellow-800',
  info: 'bg-blue-100 text-blue-800'
};
