import type { Sex, StatusDasar } from '$features/penduduk/types';

/** Simpul pohon (sinkron dengan backend/internal/module/silsilah). `terdaftar=false`: orang tua hanya dikenal dari isian anak. */
export interface Orang {
  id?: number;
  nik?: string;
  nama: string;
  jk?: Sex;
  tanggal_lahir?: string;
  status_dasar?: StatusDasar;
  no_kk?: string;
  terdaftar: boolean;
  ada_foto?: boolean;
  ayah?: Orang;
  ibu?: Orang;
  pasangan?: Orang[];
  anak?: Orang[];
}

export interface Silsilah {
  orang: Orang;
  saudara: Orang[];
  terpotong: boolean;
}
