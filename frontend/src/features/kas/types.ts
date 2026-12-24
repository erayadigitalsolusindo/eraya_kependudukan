export type KasJenis = 'masuk' | 'keluar';

export interface Transaksi {
  id: number;
  tanggal: string;
  jenis: KasJenis;
  kategori: string;
  jumlah: number;
  pihak: string;
  keterangan: string;
  status: 'sah' | 'batal';
  alasan_batal: string;
  dari_iuran: boolean;
}

export interface TransaksiInput {
  tanggal: string;
  jenis: KasJenis;
  kategori: string;
  jumlah: number;
  pihak: string;
  keterangan: string;
}

export interface Ringkasan {
  tahun: number;
  total_masuk: number;
  total_keluar: number;
  saldo: number;
  saldo_awal_tahun: number;
  tunggakan: number;
  jumlah_tunggakan: number;
  bulan: { bulan: number; masuk: number; keluar: number }[];
  kategori: { jenis: KasJenis; kategori: string; jumlah: number }[];
  bulan_ini: {
    periode: string; // YYYY-MM
    saldo_awal: number;
    masuk: number;
    keluar: number;
    kategori: { jenis: KasJenis; kategori: string; jumlah: number }[];
  };
}

export interface IuranJenis {
  id: number;
  nama: string;
  nominal: number;
  aktif: boolean;
}

export interface Tagihan {
  id: number;
  periode: string;
  jenis: string;
  nominal: number;
  status: 'belum' | 'lunas';
  tanggal_bayar: string;
  no_kk: string;
  kepala: string;
  alamat: string;
}
