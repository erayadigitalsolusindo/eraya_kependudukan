<script lang="ts">
  import SuratForm from '$features/surat/components/SuratForm.svelte';
  import SuratTabs from '$features/surat/components/SuratTabs.svelte';
  import { t } from '$lib/i18n';
</script>

<SuratTabs />
<h1 class="mb-4 text-xl font-semibold">{$t('surat.form.title_new')}</h1>
<SuratForm />
