<script lang="ts">
  import { LOCALES, locale, t, type Locale } from '$lib/i18n';
</script>

<label class="flex items-center gap-1 text-sm text-gray-600">
  <i class="fas fa-globe"></i>
  <span class="sr-only">{$t('lang.label')}</span>
  <select
    class="rounded border border-gray-300 bg-white px-1 py-0.5 text-sm"
    value={$locale}
    onchange={(e) => locale.set(e.currentTarget.value as Locale)}
  >
    {#each LOCALES as l}<option value={l.code}>{l.label}</option>{/each}
  </select>
</label>
