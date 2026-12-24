<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import {
    addPenghuni, addRumahFoto, deleteRumah, deleteRumahFoto, getRumah, getRumahFoto, removePenghuni, updateRumah
  } from '$features/rumahtangga/api';
  import type { Penghuni, RumahDetail } from '$features/rumahtangga/types';
  import { loadRtOptions, type RtOption } from '$features/wilayah/rt';
  import Lightbox from '$lib/components/Lightbox.svelte';
  import KeluargaPicker from '$lib/components/KeluargaPicker.svelte';
  import MapPicker from '$lib/components/MapPicker.svelte';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { fmtTanggal } from '$lib/utils/date';

  const id = page.params.id ?? '';
  const shdk = (c: number): MessageKey => `shdk.${c}` as MessageKey;
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const MAX_FOTO = 8;
  const SISI = 1280; // sisi terpanjang foto setelah dikecilkan

  let rumah = $state<RumahDetail | null>(null);
  let fotos = $state<{ id: number; url: string }[]>([]);
  let error = $state('');
  let uploading = $state(false);
  let zoom = $state<number | null>(null);
  let editing = $state(false);
  let rts = $state<RtOption[]>([]);
  let form = $state({ no_rumah: '', nama: '', wilayah_id: '' as number | '', alamat: '', patokan: '', lat: '' as number | '', lng: '' as number | '' });
  let mode = $state<'penduduk' | 'kk'>('penduduk');
  let pickedPenduduk = $state(0);
  let pickedKK = $state(0);
  let pickerKey = $state(0);

  async function muat() {
    rumah = await getRumah(id);
    // muat thumbnail foto yang belum ada; buang yang sudah dihapus
    const keep = new Set(rumah.foto.map((f) => f.id));
    for (const f of fotos) if (!keep.has(f.id)) URL.revokeObjectURL(f.url);
    const have = new Map(fotos.filter((f) => keep.has(f.id)).map((f) => [f.id, f]));
    const next: { id: number; url: string }[] = [];
    for (const f of rumah.foto) {
      const ada = have.get(f.id);
      if (ada) next.push(ada);
      else {
        const url = await getRumahFoto(id, f.id).catch(() => '');
        if (url) next.push({ id: f.id, url });
      }
    }
    fotos = next;
  }
  onMount(() => {
    muat().catch((e) => (error = msg(e)));
    loadRtOptions().then((r) => (rts = r));
  });
  onDestroy(() => fotos.forEach((f) => URL.revokeObjectURL(f.url)));

  async function aksi(fn: () => Promise<unknown>) {
    error = '';
    try {
      await fn();
      await muat();
    } catch (e) {
      error = msg(e);
    }
  }

  function mulaiUbah() {
    if (!rumah) return;
    form = {
      no_rumah: rumah.no_rumah, nama: rumah.nama, wilayah_id: rumah.wilayah_id, alamat: rumah.alamat, patokan: rumah.patokan,
      lat: rumah.latitude ?? '', lng: rumah.longitude ?? ''
    };
    editing = true;
  }

  function simpan(e: SubmitEvent) {
    e.preventDefault();
    if (form.wilayah_id === '') {
      error = tr('rumah.pick_area');
      return;
    }
    const has = form.lat !== '' && form.lng !== '';
    aksi(async () => {
      await updateRumah(id, {
        no_rumah: form.no_rumah, nama: form.nama, wilayah_id: Number(form.wilayah_id), alamat: form.alamat, patokan: form.patokan,
        latitude: has ? Number(form.lat) : null, longitude: has ? Number(form.lng) : null
      });
      editing = false;
    });
  }

  async function hapusRumah() {
    if (!confirm(tr('rumah.confirm_delete'))) return;
    error = '';
    try {
      await deleteRumah(id);
      goto('/rumah-tangga');
    } catch (e) {
      error = msg(e);
    }
  }

  function tambah(e: SubmitEvent) {
    e.preventDefault();
    const pid = mode === 'penduduk' ? pickedPenduduk : 0;
    const kid = mode === 'kk' ? pickedKK : 0;
    if (!pid && !kid) {
      error = tr(mode === 'penduduk' ? 'rumah.pick_resident' : 'rumah.pick_family');
      return;
    }
    aksi(async () => {
      await addPenghuni(id, pid ? { penduduk_id: pid } : { keluarga_id: kid });
      pickedPenduduk = pickedKK = 0;
      pickerKey++;
    });
  }
  const keluarkan = (p: Penghuni) => confirm(tr('rumah.confirm_remove', { name: p.nama })) && aksi(() => removePenghuni(id, p.id));

  // Foto: dikecilkan di browser (sisi terpanjang 1280 px, JPEG) lalu diunggah satu per satu.
  function kecilkan(file: File): Promise<Blob> {
    return new Promise((ok, bad) => {
      const obj = URL.createObjectURL(file);
      const img = new Image();
      img.onload = () => {
        const k = Math.min(1, SISI / Math.max(img.width, img.height));
        const c = document.createElement('canvas');
        c.width = Math.round(img.width * k);
        c.height = Math.round(img.height * k);
        c.getContext('2d')!.drawImage(img, 0, 0, c.width, c.height);
        URL.revokeObjectURL(obj);
        c.toBlob((b) => (b ? ok(b) : bad(new Error('encode'))), 'image/jpeg', 0.85);
      };
      img.onerror = () => {
        URL.revokeObjectURL(obj);
        bad(new Error('decode'));
      };
      img.src = obj;
    });
  }

  async function pilihFoto(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const files = Array.from(input.files ?? []);
    input.value = '';
    if (!files.length) return;
    error = '';
    uploading = true;
    try {
      for (const f of files.slice(0, Math.max(0, MAX_FOTO - fotos.length))) {
        let blob: Blob;
        try {
          blob = await kecilkan(f);
        } catch {
          error = tr('rumah.photo_fail');
          continue;
        }
        await addRumahFoto(id, blob);
      }
      await muat();
    } catch (err) {
      error = msg(err);
    } finally {
      uploading = false;
    }
  }
  const hapusFoto = (fid: number) => confirm(tr('rumah.photo_delete')) && aksi(() => deleteRumahFoto(id, fid));

  const rtOptions = $derived(rts.map((r) => ({ value: r.id, label: r.label })));
  const adaKoordinat = $derived(rumah?.latitude != null && rumah?.longitude != null);
</script>

<a href="/rumah-tangga" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if rumah}
  <div class="card mb-4">
    <div class="card-header">
      <h3 class="text-lg font-medium">{$t('rumah.detail_title', { no: rumah.no_rumah || $t('rumah.no_label') })}{#if rumah.nama} — {rumah.nama}{/if}</h3>
      <div class="ml-auto flex gap-2">
        {#if !editing}<button class="btn-default" onclick={mulaiUbah}><i class="fas fa-pen"></i> {$t('common.edit')}</button>{/if}
        <button class="btn-default text-red-600" onclick={hapusRumah}><i class="fas fa-trash"></i> {$t('rumah.delete')}</button>
      </div>
    </div>
    <div class="card-body">
      {#if editing}
        <form onsubmit={simpan}>
          <div class="grid gap-3 md:grid-cols-2">
            <div><label class="label" for="no">{$t('rumah.number')}</label><input id="no" class="input" bind:value={form.no_rumah} /></div>
            <div><label class="label" for="nm">{$t('rumah.name')}</label><input id="nm" class="input" placeholder={$t('rumah.name_ph')} bind:value={form.nama} /></div>
            <div>
              <label class="label" for="wil">{$t('rumah.area')}</label>
              <Select id="wil" required options={rtOptions} placeholder={$t('rumah.pick_area')} bind:value={form.wilayah_id} />
            </div>
            <div><label class="label" for="al">{$t('rumah.address')}</label><input id="al" class="input" bind:value={form.alamat} /></div>
            <div class="md:col-span-2"><label class="label" for="pt">{$t('rumah.landmark')}</label><input id="pt" class="input" placeholder={$t('rumah.landmark_ph')} bind:value={form.patokan} /></div>
            <div class="md:col-span-2"><span class="label">{$t('rumah.location')}</span><MapPicker bind:lat={form.lat} bind:lng={form.lng} /></div>
          </div>
          <div class="mt-4 flex gap-2">
            <button class="btn-success">{$t('common.save')}</button>
            <button type="button" class="btn-default" onclick={() => (editing = false)}>{$t('common.cancel')}</button>
          </div>
        </form>
      {:else}
        <dl class="grid gap-x-6 gap-y-3 text-sm md:grid-cols-2">
          <div><dt class="text-gray-500">{$t('keluarga.area')}</dt><dd>{rumah.wilayah}</dd></div>
          <div><dt class="text-gray-500">{$t('rumah.address')}</dt><dd>{rumah.alamat || '-'}</dd></div>
          <div class="md:col-span-2"><dt class="text-gray-500">{$t('rumah.landmark')}</dt><dd>{rumah.patokan || '-'}</dd></div>
        </dl>
        {#if adaKoordinat}
          <div class="mt-4"><MapPicker lat={rumah.latitude as number} lng={rumah.longitude as number} readonly /></div>
        {/if}
      {/if}
    </div>
  </div>

  <div class="card mb-4">
    <div class="card-header">
      <h3 class="text-lg font-medium">{$t('rumah.photos')} <span class="text-sm font-normal text-gray-500">({fotos.length}/{MAX_FOTO})</span></h3>
      {#if fotos.length < MAX_FOTO}
        <label class="btn-default ml-auto cursor-pointer {uploading ? 'pointer-events-none opacity-60' : ''}">
          <i class="fas {uploading ? 'fa-spinner fa-spin' : 'fa-camera'}"></i> {$t('rumah.photo_add')}
          <input type="file" accept="image/jpeg,image/png,image/webp" multiple class="sr-only" onchange={pilihFoto} />
        </label>
      {/if}
    </div>
    <div class="card-body">
      {#if fotos.length}
        <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
          {#each fotos as f (f.id)}
            <div class="group relative overflow-hidden rounded border border-gray-200 bg-gray-50">
              <button type="button" class="block w-full cursor-zoom-in" onclick={() => (zoom = fotos.findIndex((x) => x.id === f.id))}>
                <img src={f.url} alt={$t('rumah.photos')} class="aspect-[4/3] w-full object-cover" />
              </button>
              <button type="button" class="absolute right-1 top-1 rounded bg-white/90 px-2 py-1 text-xs text-red-600 shadow hover:bg-white" onclick={() => hapusFoto(f.id)} aria-label={$t('common.delete')}>
                <i class="fas fa-trash"></i>
              </button>
            </div>
          {/each}
        </div>
      {:else}
        <p class="text-sm text-gray-500"><i class="fas fa-image"></i> {$t('rumah.photo_none')}</p>
      {/if}
      <p class="mt-3 text-xs text-gray-500">{$t('rumah.photos_hint')}</p>
    </div>
  </div>

  <div class="card">
    <div class="card-header"><h3 class="text-lg font-medium">{$t('rumah.residents')} <span class="text-sm font-normal text-gray-500">({rumah.penghuni.length})</span></h3></div>
    <div class="card-body">
      <form class="mb-4 grid items-end gap-3 rounded border border-gray-200 bg-gray-50 p-4 md:grid-cols-[12rem_1fr_auto]" onsubmit={tambah}>
        <div>
          <label class="label" for="mode">{$t('rumah.add_resident')}</label>
          <select id="mode" class="input" bind:value={mode} onchange={() => { pickedPenduduk = pickedKK = 0; pickerKey++; }}>
            <option value="penduduk">{$t('rumah.add_resident')}</option>
            <option value="kk">{$t('rumah.add_family')}</option>
          </select>
        </div>
        <div>
          {#key pickerKey}
            {#if mode === 'penduduk'}<PendudukPicker onpilih={(p) => (pickedPenduduk = p.id)} />{:else}<KeluargaPicker onpilih={(k) => (pickedKK = k.id)} onhapus={() => (pickedKK = 0)} />{/if}
          {/key}
        </div>
        <button class="btn-primary"><i class="fas fa-plus"></i> {$t('common.add')}</button>
      </form>

      <div class="overflow-x-auto">
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr>
              <th class="border-b p-2">{$t('penduduk.nik')}</th><th class="border-b p-2">{$t('penduduk.name')}</th><th class="border-b p-2">{$t('sex.short')}</th>
              <th class="border-b p-2">{$t('penduduk.dob')}</th><th class="border-b p-2">{$t('rumah.family_card')}</th><th class="border-b p-2">{$t('keluarga.relationship')}</th><th class="border-b p-2"></th>
            </tr>
          </thead>
          <tbody>
            {#each rumah.penghuni as p (p.id)}
              <tr class="hover:bg-gray-50">
                <td class="border-b p-2">{p.nik}</td>
                <td class="border-b p-2"><a class="text-primary hover:underline" href="/penduduk/{p.id}">{p.nama}</a></td>
                <td class="border-b p-2">{p.jenis_kelamin}</td><td class="border-b p-2">{fmtTanggal(p.tanggal_lahir)}</td>
                <td class="border-b p-2">{#if p.keluarga_id}<a class="text-primary hover:underline" href="/keluarga/{p.keluarga_id}">{p.no_kk}</a>{:else}-{/if}</td>
                <td class="border-b p-2">{p.hubungan_keluarga ? $t(shdk(p.hubungan_keluarga)) : '-'}</td>
                <td class="border-b p-2 text-right"><button class="btn-default !py-0.5 text-red-600" onclick={() => keluarkan(p)}><i class="fas fa-user-minus"></i> {$t('rumah.remove')}</button></td>
              </tr>
            {:else}
              <tr><td colspan="7" class="p-4 text-center text-gray-500">{$t('rumah.no_residents')}</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  </div>
{/if}
<Lightbox images={fotos.map((f) => ({ src: f.url, alt: $t('rumah.photos') }))} bind:index={zoom} />
