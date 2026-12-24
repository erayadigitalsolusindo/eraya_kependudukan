<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import { loadRtOptions, type RtOption } from '$features/wilayah/rt';
  import CurrencyInput from '$lib/components/CurrencyInput.svelte';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import DateTimeInput from '$lib/components/DateTimeInput.svelte';
  import MapPicker from '$lib/components/MapPicker.svelte';
  import OrangTuaManual from './OrangTuaManual.svelte';
  import FotoInput from '$lib/components/FotoInput.svelte';
  import KtpInput from '$lib/components/KtpInput.svelte';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import RefSelect from '$lib/components/RefSelect.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { umur } from '$lib/utils/date';
  import { SECTIONS } from '../fields';
  import { emptyKtp, type KtpState } from '../ktp';
  import type { PendudukInput } from '../types';

  let {
    value = $bindable(),
    onsubmit,
    saving = false,
    error = '',
    areaLocked = false,
    areaText = '',
    sections = SECTIONS,
    foto = $bindable<Blob | null>(null),
    fotoRemoved = $bindable(false),
    fotoSrc = '',
    ktp = $bindable(emptyKtp()),
    selfId,
    adaPassword = false,
    actions
  }: {
    value: PendudukInput;
    onsubmit: () => void | Promise<void>;
    saving?: boolean;
    error?: string;
    /** true bila penduduk sudah dalam keluarga: wilayah mengikuti KK dan tidak bisa diubah di sini. */
    areaLocked?: boolean;
    areaText?: string;
    sections?: typeof SECTIONS;
    /** Pas foto baru (sudah dipotong); diunggah oleh halaman setelah data tersimpan. */
    foto?: Blob | null;
    fotoRemoved?: boolean;
    fotoSrc?: string;
    /** Berkas KTP depan/belakang (disimpan terenkripsi); diunggah oleh halaman setelah data tersimpan. */
    ktp?: KtpState;
    /** Penduduk yang sedang diubah (tidak boleh dipilih sebagai orang tuanya sendiri). */
    selfId?: number;
    /** Penduduk sudah punya kata sandi (kosongkan isian untuk mempertahankannya). */
    adaPassword?: boolean;
    actions?: Snippet;
  } = $props();

  // Akses terindeks lewat nama field (konfigurasi form bersifat data-driven).
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const rec = $derived(value as unknown as Record<string, any>);
  const label = (name: string) => `penduduk.f.${name}` as MessageKey;
  const span: Record<number, string> = { 1: '', 2: 'md:col-span-2', 3: 'md:col-span-3' };

  let rts = $state<RtOption[]>([]);
  onMount(async () => {
    rts = await loadRtOptions();
  });
  const rtOptions = $derived(rts.map((r) => ({ value: r.id, label: r.label })));

  const usia = $derived(umur(value.tanggal_lahir));

  let manual = $state<Record<string, boolean>>({}); // isian orang tua di luar desa (NIK + nama)
  const parentText = (nik: string, nama: string) => (nama && nik ? `${nama} (${nik})` : nama || nik);

  function submit(e: SubmitEvent) {
    e.preventDefault();
    onsubmit();
  }
</script>

<form class="space-y-4" onsubmit={submit}>
  {#if error}<div class="alert-danger">{error}</div>{/if}

  <section class="card">
    <div class="card-header"><h3 class="font-medium">{$t('penduduk.sec.photo')}</h3></div>
    <div class="card-body"><FotoInput bind:file={foto} bind:removed={fotoRemoved} src={fotoSrc} /></div>
  </section>

  {#each sections as sec (sec.id)}
    <section class="card">
      <div class="card-header"><h3 class="font-medium">{$t(`penduduk.sec.${sec.id}` as MessageKey)}</h3></div>
      <div class="card-body grid gap-3 {sec.cols === 2 ? 'md:grid-cols-2' : 'md:grid-cols-3'}">
        {#each sec.fields.filter((f) => !f.when || Number(rec[f.when.name]) === f.when.equals) as f (f.name)}
          <div class={span[f.span ?? 1]}>
            {#if f.type === 'bool'}
              <label class="mt-6 flex items-center gap-2 text-sm"><input type="checkbox" bind:checked={rec[f.name]} /> {$t(label(f.name))}</label>
            {:else}
              <label class="label" for="f-{f.name}">{$t(label(f.name))}{#if f.required} <span class="text-red-500">*</span>{/if}</label>
              {#if f.type === 'ref' && f.ref}
                <RefSelect id="f-{f.name}" group={f.ref} bind:value={rec[f.name]} />
              {:else if f.type === 'enum'}
                <Select id="f-{f.name}" required={f.required} options={(f.options ?? []).map((o) => ({ value: o.value, label: tr(o.label as MessageKey) }))} bind:value={rec[f.name]} />
              {:else if f.type === 'rt'}
                {#if areaLocked}
                  <div class="input bg-gray-100 text-gray-600">{areaText || tr('penduduk.area_from_family')}</div>
                {:else}
                  <Select id="f-{f.name}" options={rtOptions} placeholder={$t('penduduk.pick_rt')} bind:value={rec[f.name]} />
                {/if}
              {:else if f.type === 'datetime'}
                <div class="flex items-center gap-3">
                  <div class="w-48"><DateTimeInput id="f-{f.name}" required={f.required} bind:date={rec[f.name]} bind:time={rec.waktu_lahir} /></div>
                  {#if usia}
                    <span class="text-sm text-gray-600"><i class="fas fa-hourglass-half"></i> {$t('penduduk.age')}: <b>{$t('age.ymd', { y: usia.y, m: usia.m, d: usia.d })}</b></span>
                  {/if}
                </div>
              {:else if f.type === 'currency'}
                <CurrencyInput id="f-{f.name}" bind:value={rec[f.name]} />
                <p class="mt-1 text-xs text-gray-500">{$t('penduduk.income_note')}</p>
              {:else if f.type === 'parent' && f.parent}
                {#if manual[f.name]}
                  <OrangTuaManual bind:nik={rec[f.name]} bind:nama={rec[f.parent.nama]} />
                {:else}
                  <PendudukPicker
                    lepas={false}
                    status="semua"
                    jk={f.parent.jk}
                    excludeId={selfId}
                    initial={parentText(rec[f.name], rec[f.parent.nama])}
                    placeholder={$t('penduduk.parent_ph')}
                    onpilih={(p) => {
                      const nama = f.parent!.nama;
                      rec[f.name] = p.nik;
                      rec[nama] = p.nama;
                    }}
                    onhapus={() => {
                      rec[f.name] = '';
                      rec[f.parent!.nama] = '';
                    }}
                  />
                {/if}
                <button type="button" class="mt-1 text-xs text-primary hover:underline" onclick={() => (manual[f.name] = !manual[f.name])}>
                  {manual[f.name] ? $t('penduduk.parent_manual_back') : $t('penduduk.parent_manual_toggle')}
                </button>
              {:else if f.type === 'map'}
                <MapPicker bind:lat={rec.latitude} bind:lng={rec.longitude} />
              {:else if f.type === 'textarea'}
                <textarea id="f-{f.name}" class="input" rows="4" maxlength={f.maxlength} bind:value={rec[f.name]}></textarea>
                {#if f.name === 'keterangan'}
                  <p class="mt-1 text-xs text-gray-500"><i class="fab fa-markdown"></i> {$t('penduduk.md_hint')}</p>
                {/if}
              {:else if f.type === 'number'}
                <input id="f-{f.name}" type="number" class="input" min={f.min} max={f.max} bind:value={rec[f.name]} />
              {:else}
                {#if f.type === 'date'}
                  <DatePicker id="f-{f.name}" required={f.required} bind:value={rec[f.name]} />
                {:else if f.type === 'password'}
                  <input
                    id="f-{f.name}"
                    class="input"
                    type="password"
                    autocomplete="new-password"
                    minlength="8"
                    maxlength="72"
                    placeholder={adaPassword ? $t('penduduk.pw_keep') : ''}
                    bind:value={rec[f.name]}
                  />
                  <p class="mt-1 text-xs text-gray-500"><i class="fas fa-key"></i> {$t('penduduk.pw_hint')}</p>
                {:else}
                  <input
                    id="f-{f.name}"
                    class="input"
                    type={f.type === 'time' ? 'time' : f.type === 'email' ? 'email' : f.type === 'tel' ? 'tel' : 'text'}
                    maxlength={f.maxlength}
                    required={f.required}
                    bind:value={rec[f.name]}
                  />
                {/if}
              {/if}
            {/if}
          </div>
        {/each}
        {#if sec.id === 'identity'}
          <div class="grid gap-4 md:col-span-3 md:grid-cols-2">
            <KtpInput label={$t('ktp.front')} bind:file={ktp.depan} bind:removed={ktp.depanRemoved} src={ktp.depanSrc} />
            <KtpInput label={$t('ktp.back')} bind:file={ktp.belakang} bind:removed={ktp.belakangRemoved} src={ktp.belakangSrc} />
            <p class="text-xs text-gray-500 md:col-span-2"><i class="fas fa-lock"></i> {$t('ktp.hint')}</p>
          </div>
        {/if}
      </div>
    </section>
  {/each}

  <div class="sticky bottom-0 -mx-4 flex gap-2 border-t border-gray-200 bg-white/95 px-4 py-3">
    <button class="btn-success" disabled={saving}>{saving ? $t('common.processing') : $t('common.save')}</button>
    {@render actions?.()}
  </div>
</form>
