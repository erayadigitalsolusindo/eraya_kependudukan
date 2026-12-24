import { ApiError } from '$lib/api/client';
import { tr, type MessageKey } from '$lib/i18n';

/** Pesan galat; untuk `validation_failed` sebutkan label isian yang bermasalah (dalam bahasa aktif). */
export function fieldErrorMessage(e: unknown): string {
  if (e instanceof ApiError && e.code === 'validation_failed' && e.params?.field) {
    return tr('penduduk.invalid_field', { field: tr(`penduduk.f.${e.params.field}` as MessageKey) });
  }
  return e instanceof Error ? e.message : tr('error.generic');
}
