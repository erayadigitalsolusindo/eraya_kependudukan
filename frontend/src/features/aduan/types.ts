export const ADUAN_STATUS = ['baru', 'diverifikasi', 'diproses', 'dijadwalkan', 'selesai', 'ditolak'] as const;
export type AduanStatus = (typeof ADUAN_STATUS)[number];
export const ADUAN_KATEGORI = ['jalan', 'penerangan', 'kebersihan', 'keamanan', 'air', 'fasilitas', 'lainnya'] as const;
export type AduanKategori = (typeof ADUAN_KATEGORI)[number];

export interface AduanRow {
  id: number;
  nomor: string;
  jenis: 'pengaduan' | 'aspirasi';
  kategori: AduanKategori;
  judul: string;
  status: AduanStatus;
  prioritas: 'normal' | 'mendesak';
  tanggal: string;
  jadwal: string;
  lokasi: string;
  pelapor: string;
  terlambat: boolean;
}

export interface AduanList {
  data: AduanRow[];
  total: number;
  page: number;
  size: number;
  per_status: Partial<Record<AduanStatus, number>>;
  rata_hari_selesai: number | null;
}

export interface AduanInput {
  jenis: 'pengaduan' | 'aspirasi';
  kategori: AduanKategori;
  judul: string;
  deskripsi: string;
  lokasi: string;
  wilayah_id: number;
  prioritas: 'normal' | 'mendesak';
  pelapor_nama: string;
  kontak: string;
  anonim: boolean;
}

export interface Riwayat {
  status: AduanStatus;
  catatan: string;
  oleh: string;
  waktu: string;
}

export interface AduanDetail {
  id: number;
  nomor: string;
  jenis: 'pengaduan' | 'aspirasi';
  kategori: AduanKategori;
  judul: string;
  deskripsi: string;
  lokasi: string;
  prioritas: 'normal' | 'mendesak';
  status: AduanStatus;
  jadwal: string;
  petugas: string;
  pelapor_nama: string;
  kontak: string;
  anonim: boolean;
  wilayah: string;
  dibuat: string;
  selesai: string;
  riwayat: Riwayat[];
  foto: { id: number; tahap: 'laporan' | 'bukti' }[];
}
