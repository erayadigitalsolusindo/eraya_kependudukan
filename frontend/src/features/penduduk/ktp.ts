import { api, apiBlob } from '$lib/api/client';

export type SisiKtp = 'depan' | 'belakang';

/** Status unggahan KTP pada form: berkas baru (sudah dikecilkan), penanda hapus, dan URL berkas tersimpan. */
export interface KtpState {
  depan: Blob | null;
  belakang: Blob | null;
  depanRemoved: boolean;
  belakangRemoved: boolean;
  depanSrc: string;
  belakangSrc: string;
}

export const emptyKtp = (): KtpState => ({ depan: null, belakang: null, depanRemoved: false, belakangRemoved: false, depanSrc: '', belakangSrc: '' });

/**
 * Bubuhkan watermark "DIGITAL" pada pratinjau berkas yang baru dipilih (hanya untuk tampilan).
 * KTP tersimpan sudah diberi watermark oleh server (beriWatermark di backend); jaga keduanya serupa.
 */
export function watermark(src: Blob, teks = 'DIGITAL'): Promise<Blob> {
  return new Promise((ok, bad) => {
    const obj = URL.createObjectURL(src);
    const img = new Image();
    img.onload = () => {
      URL.revokeObjectURL(obj);
      const c = document.createElement('canvas');
      c.width = img.width;
      c.height = img.height;
      const g = c.getContext('2d')!;
      g.drawImage(img, 0, 0);
      const ukuran = Math.max(16, Math.round(Math.min(c.width, c.height) / 9));
      g.font = `600 ${ukuran}px sans-serif`;
      g.textAlign = 'center';
      g.textBaseline = 'middle';
      g.fillStyle = 'rgba(90, 90, 90, 0.20)';
      g.strokeStyle = 'rgba(255, 255, 255, 0.20)';
      g.lineWidth = Math.max(1, ukuran / 24);
      g.translate(c.width / 2, c.height / 2);
      g.rotate(-Math.PI / 6);
      const lebar = g.measureText(teks).width;
      const dx = lebar * 1.9;
      const dy = ukuran * 3.2;
      const r = Math.hypot(c.width, c.height) / 2;
      let baris = 0;
      for (let y = -r; y <= r; y += dy, baris++) {
        for (let x = -r - (baris % 2 ? dx / 2 : 0); x <= r; x += dx) {
          g.strokeText(teks, x, y);
          g.fillText(teks, x, y);
        }
      }
      c.toBlob((b) => (b ? ok(b) : bad(new Error('encode'))), 'image/jpeg', 0.9);
    };
    img.onerror = () => {
      URL.revokeObjectURL(obj);
      bad(new Error('decode'));
    };
    img.src = obj;
  });
}

/** KTP dari server (sudah diberi watermark di server) sebagai object URL (panggil URL.revokeObjectURL bila sudah tidak dipakai). */
export const getKtp = async (id: number | string, sisi: SisiKtp): Promise<string> =>
  URL.createObjectURL(await apiBlob(`/penduduk/${id}/ktp/${sisi}`));
/** Unduh berkas KTP asli (tanpa watermark, hanya level 3; diaudit di server). */
export async function unduhKtp(id: number | string, sisi: SisiKtp): Promise<void> {
  const blob = await apiBlob(`/penduduk/${id}/ktp/${sisi}/asli`);
  const u = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = u;
  a.download = `ktp-${id}-${sisi}.${blob.type === 'image/png' ? 'png' : blob.type === 'image/webp' ? 'webp' : 'jpg'}`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(u), 1000);
}
export const putKtp = (id: number | string, sisi: SisiKtp, berkas: Blob) => api(`/penduduk/${id}/ktp/${sisi}`, { method: 'PUT', raw: berkas });
export const deleteKtp = (id: number | string, sisi: SisiKtp) => api(`/penduduk/${id}/ktp/${sisi}`, { method: 'DELETE' });

/** Terapkan perubahan KTP setelah data penduduk tersimpan. Melempar galat bila ada yang gagal. */
export async function saveKtp(id: number | string, k: KtpState): Promise<void> {
  for (const sisi of ['depan', 'belakang'] as const) {
    const berkas = k[sisi];
    if (berkas) await putKtp(id, sisi, berkas);
    else if (k[`${sisi}Removed`]) await deleteKtp(id, sisi);
  }
}
