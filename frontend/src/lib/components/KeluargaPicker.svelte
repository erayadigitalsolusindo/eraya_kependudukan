<script lang="ts">
  import { listKeluarga } from '$features/keluarga/api';
  import type { KeluargaRow } from '$features/keluarga/types';
  import { t } from '$lib/i18n';

  let { onpilih, onhapus }: { onpilih: (k: KeluargaRow) => void; onhapus?: () => void } = $props();

  let cari = $state('');
  let hasil = $state<KeluargaRow[]>([]);

  async function ketik() {
    onhapus?.();
    if (cari.trim().length < 2) {
      hasil = [];
      return;
    }
    hasil = (await listKeluarga({ cari: cari.trim() })).data;
  }

  function pilih(k: KeluargaRow) {
    cari = `${k.no_kk} — ${k.kepala}`;
    hasil = [];
    onpilih(k);
  }
</script>

<div class="relative">
  <input class="input" placeholder={$t('mutasi.family_search_ph')} bind:value={cari} oninput={ketik} autocomplete="off" />
  {#if hasil.length}
    <ul class="absolute z-10 mt-1 max-h-48 w-full overflow-auto rounded border border-gray-200 bg-white shadow">
      {#each hasil as k (k.id)}
        <li>
          <button type="button" class="block w-full px-3 py-2 text-left text-sm hover:bg-gray-100" onclick={() => pilih(k)}>
            {k.no_kk} — {k.kepala} <span class="text-gray-500">({k.wilayah})</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>
