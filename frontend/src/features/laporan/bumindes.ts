import { api } from '$lib/api/client';
import { qs, type Page } from '$lib/api/types';
import type { SexCount } from './types';

/** Buku Administrasi Desa bidang kependudukan (Permendagri 12/2015, Lampiran A). */

export type BukuKey = 'induk' | 'mutasi' | 'rekap' | 'sementara' | 'ktp';
export const BUKU: BukuKey[] = ['induk', 'mutasi', 'rekap', 'sementara', 'ktp'];

export interface AlamatWilayah {
  dusun: string;
  rw: string;
  rt: string;
}

export interface IndukRow extends AlamatWilayah {
  no: number;
  nik: string;
  nama: string;
  jenis_kelamin: 'L' | 'P';
  tempat_lahir: string;
  tanggal_lahir: string;
  agama: number | null;
  pendidikan: number | null;
  pekerjaan: number | null;
  status_kawin: number | null;
  warga_negara: number | null;
  no_kk: string;
  hubungan_keluarga: number | null;
  alamat: string;
  status_dasar: string;
  tgl_status: string | null;
  keterangan: string;
}

export interface MutasiRow {
  id: number;
  tgl_peristiwa: string;
  tgl_lapor: string;
  kode_peristiwa: number;
  nik: string;
  nama: string;
  jenis_kelamin: 'L' | 'P';
  tempat_lahir: string;
  tanggal_lahir: string;
  warga_negara: number | null;
  no_kk: string;
  detail: Record<string, string | number>;
  catatan: string;
}

/** Jumlah menurut kewarganegaraan (WNA = kode 2; selain itu WNI) dan jenis kelamin. */
export interface Warga {
  wni: SexCount;
  wna: SexCount;
}
export const wargaTotal = (w: Warga): number => w.wni.L + w.wni.P + w.wna.L + w.wna.P;

export interface MutasiPage extends Page<MutasiRow> {
  dari: string;
  sampai: string;
  /** kunci = kode peristiwa */
  ringkasan: Record<string, Warga>;
}

export interface RekapBulan {
  bulan: number;
  awal: Warga;
  kejadian: Record<string, Warga>;
  akhir: Warga;
}
export interface Rekap {
  tahun: number;
  bulan: RekapBulan[];
  sekarang: Warga;
  keluarga_sekarang: number;
}

export interface SementaraRow extends AlamatWilayah {
  id: number;
  nik: string;
  nama: string;
  jenis_kelamin: 'L' | 'P';
  tempat_lahir: string;
  tanggal_lahir: string;
  pekerjaan: number | null;
  warga_negara: number | null;
  datang_dari: string;
  maksud: string;
  tgl_datang: string | null;
  tgl_pergi: string | null;
  /** alamat yang didatangi */
  alamat: string;
  status_dasar: string;
  keterangan: string;
}

export interface KtpRow extends AlamatWilayah {
  id: number;
  nik: string;
  nama: string;
  jenis_kelamin: 'L' | 'P';
  tanggal_lahir: string;
  status_kawin: number | null;
  /** kode ref ktp_el; 0 = belum diisi */
  ktp_el: number;
  no_kk: string;
  kepala_keluarga: string;
  tgl_cetak_kk: string | null;
  ada_scan: boolean;
}
export interface KtpPage extends Page<KtpRow> {
  /** kunci = kode ktp_el (0 = belum diisi), nilai = jumlah penduduk wajib KTP */
  rekap: Record<string, number>;
}

export interface KkRow extends AlamatWilayah {
  id: number;
  no_kk: string;
  kepala_keluarga: string;
  nik_kepala: string;
  alamat: string;
  tgl_cetak_kk: string | null;
  anggota: number;
}
export interface KkPage extends Page<KkRow> {
  rekap: { sudah: number; belum: number };
}

type Q = Record<string, string | number | undefined | null>;

export const getBukuInduk = (q: Q) => api<Page<IndukRow>>(`/laporan/bumindes/induk${qs(q)}`);
export const getBukuMutasi = (q: Q) => api<MutasiPage>(`/laporan/bumindes/mutasi${qs(q)}`);
export const getBukuRekap = (tahun: number) => api<Rekap>(`/laporan/bumindes/rekap${qs({ tahun })}`);
export const getBukuSementara = (q: Q) => api<Page<SementaraRow>>(`/laporan/bumindes/sementara${qs(q)}`);
export const getBukuKtp = (q: Q) => api<KtpPage>(`/laporan/bumindes/ktp${qs(q)}`);
export const getBukuKk = (q: Q) => api<KkPage>(`/laporan/bumindes/kk${qs(q)}`);

/** Ambil semua halaman (per 1000 baris) untuk ekspor CSV. */
export async function fetchAll<T>(load: (page: number, size: number) => Promise<Page<T>>): Promise<T[]> {
  const size = 1000;
  const out: T[] = [];
  for (let page = 1; ; page++) {
    const r = await load(page, size);
    out.push(...r.data);
    if (r.data.length === 0 || out.length >= r.total) return out;
  }
}
