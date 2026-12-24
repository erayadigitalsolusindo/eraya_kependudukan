import { writable } from 'svelte/store';

/** Desa yang sedang dipilih admin platform (dikirim sebagai header X-Desa-ID). Pengguna desa tidak memakainya. */
const KEY = 'desa';

function read(): number | null {
  try {
    const v = Number(localStorage.getItem(KEY));
    return Number.isInteger(v) && v > 0 ? v : null;
  } catch {
    return null;
  }
}

export const activeDesa = writable<number | null>(read());
activeDesa.subscribe((v) => {
  try {
    if (v == null) localStorage.removeItem(KEY);
    else localStorage.setItem(KEY, String(v));
  } catch {
    /* abaikan */
  }
});
