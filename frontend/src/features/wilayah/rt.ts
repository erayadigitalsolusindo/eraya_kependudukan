import { listWilayah } from './api';

export interface RtOption {
  id: number;
  label: string; // "Dusun / RW / RT"
}

/** Daftar RT dengan jalur lengkapnya, untuk pilihan wilayah. */
export async function loadRtOptions(): Promise<RtOption[]> {
  const w = await listWilayah();
  const by = new Map(w.map((x) => [x.id, x]));
  return w
    .filter((x) => x.level === 3)
    .map((x) => {
      const rw = x.parent_id ? by.get(x.parent_id) : undefined;
      const dusun = rw?.parent_id ? by.get(rw.parent_id) : undefined;
      return { id: x.id, label: [dusun?.nama, rw?.nama, x.nama].filter(Boolean).join(' / ') };
    });
}
