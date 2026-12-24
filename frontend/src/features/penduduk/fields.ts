import type { PendudukInput } from './types';

export type RefGroup =
  | 'agama' | 'warga_negara' | 'pendidikan' | 'pekerjaan' | 'status_kawin' | 'golongan_darah' | 'cacat' | 'sakit_menahun'
  | 'cara_kb' | 'ktp_el' | 'asuransi' | 'tempat_dilahirkan' | 'jenis_kelahiran' | 'penolong_kelahiran';

export type FieldType = 'text' | 'date' | 'time' | 'number' | 'bool' | 'ref' | 'enum' | 'email' | 'tel' | 'textarea' | 'rt' | 'datetime' | 'currency' | 'parent' | 'map' | 'password';

export interface FieldDef {
  name: keyof PendudukInput;
  type: FieldType;
  ref?: RefGroup; // type 'ref'
  options?: { value: string; label: string }[]; // type 'enum'; label = kunci i18n
  required?: boolean;
  maxlength?: number;
  min?: number;
  max?: number;
  span?: 1 | 2 | 3;
  /** type 'parent': dipilih dari penduduk yang ada; `name` = NIK, `nama` = kolom nama yang ikut terisi, `jk` = jenis kelamin yang dicari. */
  parent?: { nama: keyof PendudukInput; jk: 'L' | 'P' };
  /** Isian hanya tampil (dan wajib) bila isian lain bernilai tertentu. */
  when?: { name: keyof PendudukInput; equals: number };
}

export type SectionId = 'identity' | 'education_work' | 'parents' | 'contact' | 'health' | 'documents' | 'birth' | 'other';
export interface Section {
  id: SectionId;
  /** Jumlah kolom grid form (default 3). */
  cols?: 2 | 3;
  fields: FieldDef[];
}

/**
 * Konfigurasi form. Menambah isian: (1) kolom + aturan di backend spec.go, (2) tipe di types.ts,
 * (3) satu baris di sini, (4) label `penduduk.f.<nama>` di kamus.
 */
export const SECTIONS: Section[] = [
  {
    id: 'identity',
    fields: [
      { name: 'nik', type: 'text', required: true, maxlength: 16 },
      { name: 'nama', type: 'text', required: true, maxlength: 100 },
      { name: 'jenis_kelamin', type: 'enum', required: true, options: [{ value: 'L', label: 'sex.L' }, { value: 'P', label: 'sex.P' }] },
      { name: 'tempat_lahir', type: 'text', maxlength: 100 },
      { name: 'tanggal_lahir', type: 'datetime', required: true },
      { name: 'agama', type: 'ref', ref: 'agama' },
      { name: 'warga_negara', type: 'ref', ref: 'warga_negara' },
      { name: 'status_kawin', type: 'ref', ref: 'status_kawin' },
      { name: 'golongan_darah', type: 'ref', ref: 'golongan_darah' },
      { name: 'suku', type: 'text', maxlength: 50 },
      { name: 'bahasa', type: 'text', maxlength: 50 },
      { name: 'kata_sandi', type: 'password', maxlength: 72 }
    ]
  },
  {
    id: 'education_work',
    fields: [
      { name: 'pendidikan', type: 'ref', ref: 'pendidikan' },
      { name: 'pendidikan_sedang', type: 'ref', ref: 'pendidikan' },
      { name: 'pekerjaan', type: 'ref', ref: 'pekerjaan' },
      { name: 'pekerjaan_lain', type: 'text', required: true, maxlength: 100, when: { name: 'pekerjaan', equals: 29 } },
      { name: 'penghasilan', type: 'currency' }
    ]
  },
  {
    id: 'parents',
    cols: 2,
    fields: [
      { name: 'nik_ayah', type: 'parent', parent: { nama: 'nama_ayah', jk: 'L' }, span: 1 },
      { name: 'nik_ibu', type: 'parent', parent: { nama: 'nama_ibu', jk: 'P' }, span: 1 }
    ]
  },
  {
    id: 'contact',
    fields: [
      { name: 'telepon', type: 'tel', maxlength: 20 },
      { name: 'email', type: 'email', maxlength: 100 },
      { name: 'status_tinggal', type: 'enum', required: true, options: [{ value: 'tetap', label: 'penduduk.status_tinggal.tetap' }, { value: 'sementara', label: 'penduduk.status_tinggal.sementara' }] },
      { name: 'alamat', type: 'text', maxlength: 200, span: 2 },
      { name: 'alamat_sebelumnya', type: 'text', maxlength: 200, span: 2 },
      { name: 'wilayah_id', type: 'rt' },
      { name: 'latitude', type: 'map', span: 3 }
    ]
  },
  {
    id: 'health',
    fields: [
      { name: 'cacat', type: 'ref', ref: 'cacat' },
      { name: 'sakit_menahun', type: 'ref', ref: 'sakit_menahun' },
      { name: 'cara_kb', type: 'ref', ref: 'cara_kb' },
      { name: 'hamil', type: 'bool' },
      { name: 'asuransi', type: 'ref', ref: 'asuransi' },
      { name: 'no_asuransi', type: 'text', maxlength: 50 },
      { name: 'bpjs_ketenagakerjaan', type: 'text', maxlength: 50 }
    ]
  },
  {
    id: 'documents',
    fields: [
      { name: 'ktp_el', type: 'ref', ref: 'ktp_el' },
      { name: 'akta_lahir', type: 'text', maxlength: 50 },
      { name: 'akta_perkawinan', type: 'text', maxlength: 50 },
      { name: 'tanggal_perkawinan', type: 'date' },
      { name: 'akta_perceraian', type: 'text', maxlength: 50 },
      { name: 'tanggal_perceraian', type: 'date' },
      { name: 'dokumen_paspor', type: 'text', maxlength: 50 },
      { name: 'tanggal_akhir_paspor', type: 'date' },
      { name: 'dokumen_kitas', type: 'text', maxlength: 50 },
      { name: 'pekerja_migran', type: 'bool' }
    ]
  },
  {
    id: 'birth',
    fields: [
      { name: 'tempat_dilahirkan', type: 'ref', ref: 'tempat_dilahirkan' },
      { name: 'jenis_kelahiran', type: 'ref', ref: 'jenis_kelahiran' },
      { name: 'kelahiran_anak_ke', type: 'number', min: 1, max: 30 },
      { name: 'penolong_kelahiran', type: 'ref', ref: 'penolong_kelahiran' },
      { name: 'berat_lahir', type: 'number', min: 100, max: 10000 },
      { name: 'panjang_lahir', type: 'number', min: 10, max: 100 }
    ]
  },
  { id: 'other', fields: [{ name: 'keterangan', type: 'textarea', maxlength: 500, span: 3 }] }
];
