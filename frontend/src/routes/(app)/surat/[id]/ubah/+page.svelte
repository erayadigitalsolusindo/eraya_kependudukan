<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { getSurat } from '$features/surat/api';
  import SuratForm from '$features/surat/components/SuratForm.svelte';
  import SuratTabs from '$features/surat/components/SuratTabs.svelte';
  import type { ArsipDetail } from '$features/surat/types';
  import { t, tr } from '$lib/i18n';

  let detail = $state<ArsipDetail | null>(null);
  let error = $state('');
  onMount(async () => {
    try {
      detail = await getSurat(page.params.id ?? '');
      if (detail.status !== 'konsep') error = tr('surat.err_not_draft');
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  });
</script>

<SuratTabs />
<h1 class="mb-4 text-xl font-semibold">{$t('surat.form.title_edit')}</h1>
{#if error}<div class="alert-danger">{error}</div>{/if}
{#if detail && detail.status === 'konsep'}<SuratForm edit={detail} />{/if}
