import { derived, writable } from 'svelte/store';
import type { Me } from '$lib/api/types';

/** Profil pengguna aktif (diisi oleh layout aplikasi). */
export const me = writable<Me | null>(null);

/** Level hak akses pengguna pada modul (0 bila tidak ada): `$level('surat') >= 2`. */
export const level = derived(me, ($me) => (slug: string): number => $me?.menu.find((m) => m.slug === slug)?.level ?? 0);
