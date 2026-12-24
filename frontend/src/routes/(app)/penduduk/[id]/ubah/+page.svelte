<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { deleteFoto, getFoto, getPenduduk, putFoto, updatePenduduk } from '$features/penduduk/api';
  import { emptyKtp, getKtp, saveKtp } from '$features/penduduk/ktp';
  import PendudukForm from '$features/penduduk/components/PendudukForm.svelte';
  import { fieldErrorMessage } from '$features/penduduk/errors';
  import { toForm, type PendudukDetail, type PendudukInput } from '$features/penduduk/types';
  import { t, tr } from '$lib/i18n';

  const id = page.params.id ?? '';

  let detail = $state<PendudukDetail | null>(null);
  let form = $state<PendudukInput | null>(null);
  let foto = $state<Blob | null>(null);
  let fotoRemoved = $state(false);
  let fotoSrc = $state('');
  let ktp = $state(emptyKtp());
  let error = $state('');
  let saving = $state(false);

  async function muat() {
    detail = await getPenduduk(id);
    form = toForm(detail);
    if (detail.ada_foto) fotoSrc = await getFoto(id).catch(() => '');
    if (detail.ada_ktp_depan) ktp.depanSrc = await getKtp(id, 'depan').catch(() => '');
    if (detail.ada_ktp_belakang) ktp.belakangSrc = await getKtp(id, 'belakang').catch(() => '');
  }
  onMount(() => muat().catch((e) => (error = fieldErrorMessage(e))));
  onDestroy(() => {
    if (fotoSrc) URL.revokeObjectURL(fotoSrc);
    if (ktp.depanSrc) URL.revokeObjectURL(ktp.depanSrc);
    if (ktp.belakangSrc) URL.revokeObjectURL(ktp.belakangSrc);
  });

  async function simpan() {
    if (!form) return;
    saving = true;
    error = '';
    try {
      await updatePenduduk(id, form);
      try {
        if (foto) await putFoto(id, foto);
        else if (fotoRemoved) await deleteFoto(id);
        await saveKtp(id, ktp);
      } catch {
        error = tr('penduduk.photo_fail');
        return;
      }
      goto(`/penduduk/${id}`);
    } catch (e) {
      error = fieldErrorMessage(e);
    } finally {
      saving = false;
    }
  }
</script>

<a href="/penduduk/{id}" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>

{#if detail && form}
  <h1 class="mb-4 text-xl font-semibold">{$t('penduduk.edit_form_title')}: {detail.nama}</h1>
  <PendudukForm
    bind:value={form}
    bind:foto
    bind:fotoRemoved
    bind:ktp
    {fotoSrc}
    selfId={detail.id}
    adaPassword={detail.ada_password}
    onsubmit={simpan}
    {saving}
    {error}
    areaLocked={!!detail.keluarga_id}
    areaText={detail.wilayah ?? ''}
  >
    {#snippet actions()}<a href="/penduduk/{id}" class="btn-default">{$t('common.cancel')}</a>{/snippet}
  </PendudukForm>
{:else if error}
  <div class="alert-danger">{error}</div>
{/if}
