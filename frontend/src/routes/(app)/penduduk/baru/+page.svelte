<script lang="ts">
  import { goto } from '$app/navigation';
  import { createPenduduk, putFoto } from '$features/penduduk/api';
  import { emptyKtp, saveKtp } from '$features/penduduk/ktp';
  import PendudukForm from '$features/penduduk/components/PendudukForm.svelte';
  import { fieldErrorMessage } from '$features/penduduk/errors';
  import { EMPTY_PENDUDUK, type PendudukInput } from '$features/penduduk/types';
  import { t, tr } from '$lib/i18n';

  let form = $state<PendudukInput>({ ...EMPTY_PENDUDUK });
  let foto = $state<Blob | null>(null);
  let fotoRemoved = $state(false);
  let ktp = $state(emptyKtp());
  let error = $state('');
  let saving = $state(false);

  async function simpan() {
    saving = true;
    error = '';
    try {
      const { id } = await createPenduduk(form);
      if (foto) await putFoto(id, foto).catch(() => alert(tr('penduduk.photo_fail')));
      await saveKtp(id, ktp).catch(() => alert(tr('ktp.fail')));
      goto(`/penduduk/${id}`);
    } catch (e) {
      error = fieldErrorMessage(e);
    } finally {
      saving = false;
    }
  }
</script>

<a href="/penduduk" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>
<h1 class="mb-1 text-xl font-semibold">{$t('penduduk.new_title')}</h1>
<p class="mb-4 text-sm text-gray-500">{$t('penduduk.initial_note')}</p>

<PendudukForm bind:value={form} bind:foto bind:fotoRemoved bind:ktp onsubmit={simpan} {saving} {error}>
  {#snippet actions()}<a href="/penduduk" class="btn-default">{$t('common.cancel')}</a>{/snippet}
</PendudukForm>
