export type SuratStatus = 'konsep' | 'terbit' | 'batal';
export type Bahasa = 'id' | 'en';
export type Ukuran = 'A4' | 'F4' | 'Legal' | 'Letter';
export type Orientasi = 'portrait' | 'landscape';
export type IsianTipe = 'text' | 'textarea' | 'date' | 'number';

export const UKURAN: Ukuran[] = ['A4', 'F4', 'Legal', 'Letter'];
export const ISIAN_TIPE: IsianTipe[] = ['text', 'textarea', 'date', 'number'];

export interface IsianDef {
  kode: string;
  label: string;
  tipe: IsianTipe;
  wajib: boolean;
}

export interface TemplateRow {
  id: number;
  /** template bawaan sistem (asli, tidak diubah) */
  bawaan: boolean;
  /** versi desa dari template bawaan (bisa dikembalikan ke bawaan) */
  diubah: boolean;
  kode: string;
  nama: string;
  bahasa: Bahasa;
  aktif: boolean;
  ukuran: Ukuran;
  orientasi: Orientasi;
  jumlah_isian: number;
  /** hanya pada daftar `?aktif=1` dan detail */
  isian?: IsianDef[];
}

export interface TemplateDetail extends TemplateRow {
  html: string;
  isian: IsianDef[];
  margin_atas: number;
  margin_kanan: number;
  margin_bawah: number;
  margin_kiri: number;
  format_nomor: string;
  nomor_per_jenis: boolean;
}

export interface TemplateInput {
  kode: string;
  nama: string;
  bahasa: Bahasa;
  html: string;
  isian: IsianDef[];
  orientasi: Orientasi;
  ukuran: Ukuran;
  margin_atas: number;
  margin_kanan: number;
  margin_bawah: number;
  margin_kiri: number;
  format_nomor: string;
  nomor_per_jenis: boolean;
  aktif?: boolean;
}

export const EMPTY_TEMPLATE: TemplateInput = {
  kode: '', nama: '', bahasa: 'id', html: '', isian: [], orientasi: 'portrait', ukuran: 'A4',
  margin_atas: 20, margin_kanan: 20, margin_bawah: 20, margin_kiri: 20,
  format_nomor: '{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}', nomor_per_jenis: false, aktif: true
};

export interface KodeGroup {
  group: 'penduduk' | 'surat' | 'desa' | 'penandatangan';
  kode: string[];
}

export interface ArsipRow {
  id: number;
  tanggal: string;
  status: SuratStatus;
  nomor_surat: string;
  template: string;
  pemohon_nama: string;
  pemohon_nik: string;
  penandatangan: string;
}

export interface ArsipDetail {
  id: number;
  status: SuratStatus;
  tanggal: string;
  template_id: number | null;
  template_kode: string;
  template_nama: string;
  penduduk_id: number;
  pemohon_nama: string;
  pemohon_nik: string;
  pamong_id: number | null;
  penandatangan_nama: string;
  penandatangan_jabatan: string;
  isian: Record<string, string>;
  nomor_surat: string;
  alasan_batal: string;
  diterbitkan_at: string | null;
  /** dokumen HTML lengkap (siap ditampilkan di iframe / dicetak) */
  dokumen: string;
}

export interface SuratInput {
  template_id: number;
  penduduk_id: number;
  pamong_id: number;
  tanggal: string;
  isian: Record<string, string>;
}

export interface Pamong {
  id: number;
  nama: string;
  jabatan: string;
  nip: string;
  aktif: boolean;
  urut: number;
}

export interface PamongInput {
  nama: string;
  jabatan: string;
  nip: string;
  urut: number;
  aktif?: boolean;
}

export interface Profil {
  nama_desa: string;
  kode_desa: string;
  kecamatan: string;
  kabupaten: string;
  provinsi: string;
  alamat_kantor: string;
  telepon: string;
  email: string;
}
