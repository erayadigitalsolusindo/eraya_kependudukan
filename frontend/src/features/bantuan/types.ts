export const BANTUAN_SUMBER = ['pusat', 'provinsi', 'kabupaten', 'desa', 'swasta', 'lainnya'] as const;
export const BANTUAN_JENIS = ['uang', 'barang', 'jasa'] as const;
export const BANTUAN_SASARAN = ['penduduk', 'keluarga'] as const;
export const PENERIMA_STATUS = ['terdaftar', 'diterima', 'batal'] as const;

export type BantuanSumber = (typeof BANTUAN_SUMBER)[number];
export type BantuanJenis = (typeof BANTUAN_JENIS)[number];
export type BantuanSasaran = (typeof BANTUAN_SASARAN)[number];
export type PenerimaStatus = (typeof PENERIMA_STATUS)[number];

export interface Program {
  id: number;
  nama: string;
  sumber: BantuanSumber;
  jenis: BantuanJenis;
  sasaran: BantuanSasaran;
  nilai: number;
  bentuk: string;
  /** 0 = tanpa batas */
  kuota: number;
  mulai: string;
  selesai: string;
  keterangan: string;
  aktif: boolean;
  /** penerima yang tidak dibatalkan */
  penerima: number;
  diterima: number;
  tersalur: number;
  batal: number;
}

export interface ProgramInput {
  nama: string;
  sumber: BantuanSumber;
  jenis: BantuanJenis;
  sasaran: BantuanSasaran;
  nilai: number;
  bentuk: string;
  kuota: number;
  mulai: string;
  selesai: string;
  keterangan: string;
}

export interface Penerima {
  id: number;
  program_id: number;
  program: string;
  jenis: BantuanJenis;
  status: PenerimaStatus;
  penduduk_id: number;
  keluarga_id: number;
  nama: string;
  /** NIK (penduduk) atau No. KK (keluarga) */
  ident: string;
  wilayah: string;
  tanggal_terima: string;
  jumlah: number | null;
  catatan: string;
  alasan_batal: string;
  didaftar_oleh: string;
  didaftar_pada: string;
  disalurkan_oleh: string;
  diperbarui: string;
  /** jumlah foto bukti */
  foto: number;
}

export interface JejakItem {
  waktu: string;
  aksi: string;
  oleh: string;
  data: Record<string, unknown>;
}
