import { derived, get, writable } from 'svelte/store';
import { id, type MessageKey } from './id';
import { en } from './en';

export type { MessageKey };

/** Tambah bahasa baru: buat berkas kamus bertipe Record<MessageKey,string> lalu daftarkan di sini. */
const dictionaries = { id, en } as const;
export type Locale = keyof typeof dictionaries;
export const LOCALES: { code: Locale; label: string }[] = [
  { code: 'id', label: 'Indonesia' },
  { code: 'en', label: 'English' }
];
const DEFAULT: Locale = 'id';
const STORAGE_KEY = 'locale';

function initial(): Locale {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved && saved in dictionaries) return saved as Locale;
  } catch {
    /* penyimpanan tidak tersedia */
  }
  const nav = typeof navigator !== 'undefined' ? navigator.language.slice(0, 2) : '';
  return nav in dictionaries ? (nav as Locale) : DEFAULT;
}

export const locale = writable<Locale>(initial());

locale.subscribe((l) => {
  try {
    localStorage.setItem(STORAGE_KEY, l);
  } catch {
    /* abaikan */
  }
  if (typeof document !== 'undefined') document.documentElement.lang = l;
});

type Params = Record<string, string | number>;

function translate(l: Locale, key: MessageKey, params?: Params): string {
  let msg: string = (dictionaries[l] as Record<string, string>)[key] ?? id[key] ?? key;
  if (params) for (const [k, v] of Object.entries(params)) msg = msg.replaceAll(`{${k}}`, String(v));
  return msg;
}

/** Pemakaian di komponen: `$t('common.save')`, `$t('common.total', { n: 5 })`. */
export const t = derived(locale, ($l) => (key: MessageKey, params?: Params) => translate($l, key, params));

/** Untuk kode non-reaktif (mis. confirm()): `tr('key')` memakai bahasa aktif saat ini. */
export const tr = (key: MessageKey, params?: Params) => translate(get(locale), key, params);
