import { api } from '$lib/api/client';
import { qs } from '$lib/api/types';
import type { Silsilah } from './types';

export const getSilsilah = (id: number | string, p: { naik?: number; turun?: number } = {}) =>
  api<Silsilah>(`/silsilah/${id}${qs(p)}`);
