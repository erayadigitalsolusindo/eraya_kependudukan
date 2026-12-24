export type Sex = 'L' | 'P';
export type StatusDasar = 'hidup' | 'mati' | 'pindah' | 'hilang' | 'pergi' | 'tidak_valid';
export type StatusTinggal = 'tetap' | 'sementara';

/** Nilai kelompok referensi: kode angka, atau '' bila belum diisi. */
export type RefValue = number | '';

/** Baris pada daftar penduduk. */
export interface Penduduk {
  id: number;
  nik: string;
  nama: string;
  jenis_kelamin: Sex;
  tanggal_lahir: string;
  alamat: string;
  status_dasar: StatusDasar;
  no_kk: string;
}

/** Semua isian yang bisa diubah pengguna (sinkron dengan `fields` di backend/internal/module/penduduk/spec.go). */
export interface PendudukInput {
  nik: string;
  nama: string;
  jenis_kelamin: Sex;
  tempat_lahir: string;
  tanggal_lahir: string;
  waktu_lahir: string;
  agama: RefValue;
  warga_negara: RefValue;
  suku: string;
  bahasa: string;

  pendidikan: RefValue;
  pendidikan_sedang: RefValue;
  pekerjaan: RefValue;
  pekerjaan_lain: string;
  status_kawin: RefValue;
  golongan_darah: RefValue;

  nik_ayah: string;
  nama_ayah: string;
  nik_ibu: string;
  nama_ibu: string;

  telepon: string;
  email: string;
  alamat: string;
  alamat_sebelumnya: string;
  status_tinggal: StatusTinggal;
  wilayah_id: RefValue;

  cacat: RefValue;
  sakit_menahun: RefValue;
  cara_kb: RefValue;
  hamil: boolean;
  asuransi: RefValue;
  no_asuransi: string;
  bpjs_ketenagakerjaan: string;

  ktp_el: RefValue;
  akta_lahir: string;
  akta_perkawinan: string;
  tanggal_perkawinan: string;
  akta_perceraian: string;
  tanggal_perceraian: string;
  dokumen_paspor: string;
  tanggal_akhir_paspor: string;
  dokumen_kitas: string;
  penghasilan: RefValue;
  latitude: number | '';
  longitude: number | '';
  pekerja_migran: boolean;

  tempat_dilahirkan: RefValue;
  jenis_kelahiran: RefValue;
  kelahiran_anak_ke: RefValue;
  penolong_kelahiran: RefValue;
  berat_lahir: RefValue;
  panjang_lahir: RefValue;

  keterangan: string;
  /** Kata sandi layanan mandiri; hanya dikirim bila diisi (kosong = tidak diubah). Tidak pernah dikembalikan server. */
  kata_sandi: string;
}

/** Detail dari server: isian + status & relasi (hanya baca). */
export interface PendudukDetail extends Record<string, unknown> {
  id: number;
  status_dasar: StatusDasar;
  keluarga_id: number | null;
  no_kk: string | null;
  wilayah: string | null;
  ada_foto: boolean;
  ada_ktp_depan: boolean;
  ada_ktp_belakang: boolean;
  ada_password: boolean;
}

export const EMPTY_PENDUDUK: PendudukInput = {
  nik: '', nama: '', jenis_kelamin: 'L', tempat_lahir: '', tanggal_lahir: '', waktu_lahir: '', agama: '', warga_negara: 1, suku: '', bahasa: '',
  pendidikan: '', pendidikan_sedang: '', pekerjaan: '', pekerjaan_lain: '', status_kawin: '', golongan_darah: '',
  nik_ayah: '', nama_ayah: '', nik_ibu: '', nama_ibu: '',
  telepon: '', email: '', alamat: '', alamat_sebelumnya: '', status_tinggal: 'tetap', wilayah_id: '',
  cacat: '', sakit_menahun: '', cara_kb: '', hamil: false, asuransi: '', no_asuransi: '', bpjs_ketenagakerjaan: '',
  ktp_el: '', akta_lahir: '', akta_perkawinan: '', tanggal_perkawinan: '', akta_perceraian: '', tanggal_perceraian: '',
  dokumen_paspor: '', tanggal_akhir_paspor: '', dokumen_kitas: '', penghasilan: '', latitude: '', longitude: '', pekerja_migran: false,
  tempat_dilahirkan: '', jenis_kelahiran: '', kelahiran_anak_ke: '', penolong_kelahiran: '', berat_lahir: '', panjang_lahir: '',
  keterangan: '', kata_sandi: ''
};

/** Ubah respons server (null untuk kosong) menjadi nilai form. */
export function toForm(d: Record<string, unknown>): PendudukInput {
  const out: Record<string, unknown> = { ...EMPTY_PENDUDUK };
  for (const k of Object.keys(EMPTY_PENDUDUK)) if (d[k] !== null && d[k] !== undefined) out[k] = d[k];
  return out as unknown as PendudukInput;
}
