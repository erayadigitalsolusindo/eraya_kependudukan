import { get } from 'svelte/store';
import { locale, tr } from '$lib/i18n';
import { activeDesa } from '$lib/stores/desa';
import { session } from '$lib/stores/session';
import type { ApiErrorBody, TokenResponse } from './types';

const BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public code?: string,
    public params?: Record<string, string> | null
  ) {
    super(message);
  }
}

type Body = Record<string, unknown> | object | null;
interface Options {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  body?: Body;
  /** Badan biner mentah (mis. unggah gambar); menggantikan `body` JSON. */
  raw?: Blob;
  /** Unggah multipart (mis. impor berkas); Content-Type diatur browser beserta boundary. */
  form?: FormData;
}

async function send(path: string, opts: Options, token: string | null): Promise<Response> {
  const headers: Record<string, string> = { 'Accept-Language': get(locale) };
  if (!opts.form) headers['Content-Type'] = opts.raw ? opts.raw.type : 'application/json';
  if (token) headers.Authorization = `Bearer ${token}`;
  const desa = get(activeDesa);
  if (token && desa) headers['X-Desa-ID'] = String(desa); // dipakai admin platform; server mengabaikannya untuk pengguna desa
  try {
    return await fetch(`${BASE}/api/v1${path}`, {
      method: opts.method ?? 'GET',
      headers,
      body: opts.form ?? opts.raw ?? (opts.body == null ? undefined : JSON.stringify(opts.body))
    });
  } catch {
    throw new ApiError(tr('error.network'), 0, 'network');
  }
}

async function refreshTokens(): Promise<boolean> {
  const { refresh } = get(session);
  if (!refresh) return false;
  const r = await send('/auth/refresh', { method: 'POST', body: { refresh_token: refresh } }, null);
  if (!r.ok) {
    session.set({ access: null, refresh: null });
    return false;
  }
  const j: TokenResponse = await r.json();
  session.set({ access: j.access_token, refresh: j.refresh_token });
  return true;
}

async function fail(r: Response): Promise<never> {
  const b: ApiErrorBody | null = await r.json().catch(() => null);
  throw new ApiError(b?.error ?? tr('error.generic'), r.status, b?.code, b?.params);
}

/** Panggilan API bertipe; otomatis menyegarkan token sekali bila 401. */
export async function api<T = void>(path: string, opts: Options = {}): Promise<T> {
  let r = await send(path, opts, get(session).access);
  if (r.status === 401 && (await refreshTokens())) r = await send(path, opts, get(session).access);
  if (!r.ok) return fail(r);
  return (r.status === 204 ? undefined : await r.json()) as T;
}

/** Unduh biner (mis. PDF) dengan otentikasi & refresh token yang sama seperti `api`. */
export async function apiBlob(path: string): Promise<Blob> {
  let r = await send(path, {}, get(session).access);
  if (r.status === 401 && (await refreshTokens())) r = await send(path, {}, get(session).access);
  if (!r.ok) return fail(r);
  return r.blob();
}

export async function login(username: string, password: string): Promise<void> {
  const r = await send('/auth/login', { method: 'POST', body: { username, password } }, null);
  if (!r.ok) return fail(r);
  const j: TokenResponse = await r.json();
  session.set({ access: j.access_token, refresh: j.refresh_token });
}

export async function logout(): Promise<void> {
  const { refresh } = get(session);
  try {
    await send('/auth/logout', { method: 'POST', body: { refresh_token: refresh } }, null);
  } catch {
    /* tetap bersihkan sesi lokal */
  }
  session.set({ access: null, refresh: null });
  activeDesa.set(null);
}
