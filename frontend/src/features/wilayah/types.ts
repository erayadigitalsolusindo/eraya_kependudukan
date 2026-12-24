export type WilayahLevel = 1 | 2 | 3; // dusun, RW, RT

export interface Wilayah {
  id: number;
  parent_id: number | null;
  level: WilayahLevel;
  nama: string;
  jumlah_anak: number;
  jumlah_penduduk: number;
  jumlah_keluarga: number;
}

export interface WilayahNode extends Wilayah {
  anak: WilayahNode[];
}

/** Susun pohon dusun > RW > RT dari daftar datar. */
export function buildTree(list: Wilayah[]): WilayahNode[] {
  const byParent = new Map<number, Wilayah[]>();
  for (const w of list) {
    const k = w.parent_id ?? 0;
    byParent.set(k, [...(byParent.get(k) ?? []), w]);
  }
  const build = (pid: number): WilayahNode[] => (byParent.get(pid) ?? []).map((w) => ({ ...w, anak: build(w.id) }));
  return build(0);
}
