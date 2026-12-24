/** Tanggal hari ini (zona waktu lokal) dalam format YYYY-MM-DD untuk input tanggal. */
export const today = (): string => {
  const d = new Date();
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
};

export interface Umur { y: number; m: number; d: number }

/** Umur lengkap (tahun, bulan, hari) dari 'YYYY-MM-DD' hingga `now`; null bila tanggal tidak valid / di masa depan. */
export function umur(lahir: string | null | undefined, now = new Date()): Umur | null {
  const mt = /^(\d{4})-(\d{2})-(\d{2})/.exec(lahir ?? '');
  if (!mt) return null;
  const [by, bm, bd] = [Number(mt[1]), Number(mt[2]), Number(mt[3])];
  let y = now.getFullYear() - by;
  let m = now.getMonth() + 1 - bm;
  let d = now.getDate() - bd;
  if (d < 0) {
    m -= 1;
    d += new Date(now.getFullYear(), now.getMonth(), 0).getDate(); // jumlah hari bulan sebelumnya
  }
  if (m < 0) {
    y -= 1;
    m += 12;
  }
  return y < 0 ? null : { y, m, d };
}

/** 'YYYY-MM-DD' (+ 'HH:MM') -> 'dd-mm-yyyy' (+ ' hh:ii'). */
export function fmtTanggal(d: string | null | undefined, waktu?: string | null): string {
  const mt = /^(\d{4})-(\d{2})-(\d{2})/.exec(d ?? '');
  if (!mt) return d ?? '';
  return `${mt[3]}-${mt[2]}-${mt[1]}` + (waktu ? ` ${waktu.slice(0, 5)}` : '');
}
