<script lang="ts">
  import { onMount } from 'svelte';
  import { listPenduduk } from '$features/penduduk/api';
  import type { Penduduk, StatusDasar } from '$features/penduduk/types';
  import { t, type MessageKey } from '$lib/i18n';

  // lepas=true: hanya penduduk hidup yang belum punya keluarga.
  // status='semua' + lepas=false: seluruh penduduk (hidup maupun meninggal), mis. untuk memilih orang tua.
  let {
    onpilih,
    onhapus,
    lepas = true,
    status,
    jk = '',
    excludeId,
    initial = '',
    placeholder
  }: {
    onpilih: (p: Penduduk) => void;
    onhapus?: () => void;
    lepas?: boolean;
    status?: StatusDasar | 'semua';
    jk?: 'L' | 'P' | '';
    excludeId?: number;
    initial?: string;
    placeholder?: string;
  } = $props();

  let cari = $state('');
  let hasil = $state<Penduduk[]>([]);
  let terpilih = $state<Penduduk | null>(null);
  let timer: ReturnType<typeof setTimeout>;
  onMount(() => {
    if (initial) cari = initial; // nilai awal (mode ubah): tampil sebagai terpilih
  });

  function ketik() {
    terpilih = null;
    onhapus?.();
    clearTimeout(timer);
    if (cari.trim().length < 2) {
      hasil = [];
      return;
    }
    timer = setTimeout(async () => {
      hasil = (await listPenduduk({ cari: cari.trim(), lepas, status, jk })).data.filter((p) => p.id !== excludeId);
    }, 250);
  }

  function pilih(p: Penduduk) {
    terpilih = p;
    cari = `${p.nama} (${p.nik})`;
    hasil = [];
    onpilih(p);
  }

  function kosongkan() {
    cari = '';
    hasil = [];
    terpilih = null;
    onhapus?.();
  }
</script>

<div class="relative">
  <input class="input pr-8" placeholder={placeholder ?? $t('picker.placeholder')} bind:value={cari} oninput={ketik} autocomplete="off" />
  {#if cari}
    <button type="button" class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600" onclick={kosongkan} aria-label={$t('penduduk.parent_clear')}>
      <i class="fas fa-times"></i>
    </button>
  {/if}
  {#if hasil.length}
    <ul class="absolute z-30 mt-1 max-h-56 w-full overflow-auto rounded border border-gray-200 bg-white shadow">
      {#each hasil as p (p.id)}
        <li>
          <button type="button" class="block w-full px-3 py-2 text-left text-sm hover:bg-gray-100" onclick={() => pilih(p)}>
            {p.nama} <span class="text-gray-500">— {p.nik}</span>
            {#if p.status_dasar !== 'hidup'}<span class="ml-1 rounded bg-gray-200 px-1.5 text-xs text-gray-700">{$t(`status.${p.status_dasar}` as MessageKey)}</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
  {:else if cari.trim().length >= 2 && !terpilih && cari !== initial}
    <div class="absolute z-30 mt-1 w-full rounded border border-gray-200 bg-white px-3 py-2 text-sm text-gray-500 shadow">{$t('picker.none')}</div>
  {/if}
</div>
