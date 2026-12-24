import { writable } from 'svelte/store';

export interface Session {
  access: string | null;
  refresh: string | null;
}

const read = (k: string): string | null => {
  try {
    return localStorage.getItem(k);
  } catch {
    return null;
  }
};
const write = (k: string, v: string | null) => {
  try {
    if (v == null) localStorage.removeItem(k);
    else localStorage.setItem(k, v);
  } catch {
    /* abaikan */
  }
};

export const session = writable<Session>({ access: read('access'), refresh: read('refresh') });
session.subscribe((s) => {
  write('access', s.access);
  write('refresh', s.refresh);
});
