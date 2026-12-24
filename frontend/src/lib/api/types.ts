/** Bentuk respons umum API. Tipe khusus fitur ada di src/features/<fitur>/types.ts. */
export interface Page<T> {
  data: T[];
  total: number;
  page: number;
  size: number;
}

export interface TokenResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
}

export interface ApiErrorBody {
  code: string;
  error: string;
  params?: Record<string, string> | null;
}

export interface MenuItem {
  slug: string;
  nama: string;
  url: string;
  ikon: string;
  level: number;
}

export interface DesaRef {
  id: number;
  nama: string;
}

export interface Me {
  id: number;
  username: string;
  nama: string;
  menu: MenuItem[];
  /** admin platform: boleh memilih desa mana pun */
  is_super: boolean;
  /** desa aktif pada sesi ini */
  desa: DesaRef | null;
  /** hanya untuk admin platform */
  desas?: DesaRef[];
}

/** Query string dari objek; nilai kosong dilewati. */
export function qs(params: Record<string, string | number | undefined | null>): string {
  const u = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== null && v !== '') u.set(k, String(v));
  const s = u.toString();
  return s ? `?${s}` : '';
}
