<script lang="ts">
  import { t } from '$lib/i18n';

  let { page, total, size, onchange }: { page: number; total: number; size: number; onchange: (page: number) => void } = $props();
  const maxPage = $derived(Math.max(1, Math.ceil(total / size)));
</script>

<div class="flex items-center border-t border-gray-200 px-4 py-3 text-sm">
  <span class="text-gray-500">{$t('common.total', { n: total })}</span>
  <div class="ml-auto flex items-center gap-2">
    <button class="btn-default" disabled={page <= 1} onclick={() => onchange(page - 1)}>&laquo;</button>
    <span>{page} / {maxPage}</span>
    <button class="btn-default" disabled={page >= maxPage} onclick={() => onchange(page + 1)}>&raquo;</button>
  </div>
</div>
