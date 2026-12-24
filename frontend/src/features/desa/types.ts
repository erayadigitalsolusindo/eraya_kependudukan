/** Zona waktu desa (IANA): menentukan tanggal "hari ini" untuk peristiwa, surat, dan laporan. */
export const ZONA_WAKTU = ['Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura'] as const;
export type ZonaWaktu = (typeof ZONA_WAKTU)[number];

export interface Desa {
  id: number;
  nama_desa: string;
  kode_desa: string;
  kecamatan: string;
  kabupaten: string;
  provinsi: string;
  aktif: boolean;
  zona_waktu: ZonaWaktu;
}

export interface DesaInput {
  nama_desa: string;
  kode_desa: string;
  kecamatan: string;
  kabupaten: string;
  provinsi: string;
  aktif?: boolean;
  /** kosong/tidak diisi saat memperbarui = tidak diubah */
  zona_waktu?: ZonaWaktu;
}

/** Saat membuat desa sekaligus membuat akun administrator desa. */
export interface DesaCreateInput extends DesaInput {
  admin_username: string;
  admin_nama: string;
  admin_password: string;
}
