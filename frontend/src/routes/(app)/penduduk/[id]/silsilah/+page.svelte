<script lang="ts">
  import { page } from '$app/state';
  import { getSilsilah } from '$features/silsilah/api';
  import FotoOrang from '$features/silsilah/components/FotoOrang.svelte';
  import type { Orang, Silsilah } from '$features/silsilah/types';
  import { t, tr, type MessageKey } from '$lib/i18n';

  const id = $derived(page.params.id ?? '');
  let data = $state<Silsilah | null>(null);
  let error = $state('');
  let naik = $state(3);
  let turun = $state(3);

  $effect(() => {
    const [i, n, u] = [id, naik, turun];
    error = '';
    getSilsilah(i, { naik: n, turun: u })
      .then((d) => (data = d))
      .catch((e) => (error = e instanceof Error ? e.message : tr('error.generic')));
  });

  const tahun = (o: Orang) => (o.tanggal_lahir ? o.tanggal_lahir.slice(0, 4) : '');
  const warna = (o: Orang) => (!o.terdaftar ? 'border-dashed border-gray-400 bg-gray-50' : o.jk === 'P' ? 'border-pink-300 bg-pink-50' : 'border-blue-300 bg-blue-50');
</script>

{#snippet kartu(o: Orang, aktif = false)}
  <div class="kartu flex w-36 flex-col items-center gap-1 rounded-lg border px-2 py-2 text-center shadow-sm {warna(o)} {aktif ? 'ring-2 ring-primary' : ''} {o.status_dasar && o.status_dasar !== 'hidup' ? 'opacity-70' : ''}">
    <FotoOrang id={o.id} ada={o.ada_foto} jk={o.jk} />
    {#if o.terdaftar && o.id}
      <a class="text-sm font-semibold leading-tight text-primary hover:underline" href="/penduduk/{o.id}/silsilah">{o.nama}</a>
    {:else}
      <span class="text-sm font-semibold leading-tight">{o.nama}</span>
      <span class="text-[10px] text-gray-500">({$t('silsilah.unregistered')})</span>
    {/if}
    <span class="text-[11px] text-gray-600">
      {#if o.jk}{o.jk}{/if}{#if tahun(o)} · {tahun(o)}{/if}{#if o.status_dasar && o.status_dasar !== 'hidup'} · {$t(`status.${o.status_dasar}` as MessageKey)}{/if}
    </span>
  </div>
{/snippet}

{#snippet grup(o: Orang, aktif = false)}
  <div class="grup">
    {@render kartu(o, aktif)}
    {#each o.pasangan ?? [] as p}
      <span class="sambung" title={$t('silsilah.spouse')}><i class="fas fa-heart"></i></span>
      {@render kartu(p)}
    {/each}
  </div>
{/snippet}

{#snippet naikNode(o: Orang, akar = false)}
  <li>
    {#if akar}{@render grup(o, true)}{:else}{@render kartu(o)}{/if}
    {#if o.ayah || o.ibu}
      <ul>
        {#if o.ayah}{@render naikNode(o.ayah)}{/if}
        {#if o.ibu}{@render naikNode(o.ibu)}{/if}
      </ul>
    {/if}
  </li>
{/snippet}

{#snippet turunNode(o: Orang)}
  <li>
    {@render grup(o)}
    {#if o.anak?.length}
      <ul>{#each o.anak as a}{@render turunNode(a)}{/each}</ul>
    {/if}
  </li>
{/snippet}

<a href="/penduduk/{id}" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>
<h1 class="mb-3 text-xl font-semibold">{$t('silsilah.title')}</h1>

{#if error}<div class="alert-error mb-3">{error}</div>{/if}

{#if data}
  <div class="card mb-3 flex flex-wrap items-center gap-4 p-3 text-sm">
    <label class="flex items-center gap-2">{$t('silsilah.up')}
      <select class="input !w-auto" bind:value={naik}>{#each [0, 1, 2, 3, 4, 5, 6] as n}<option value={n}>{n}</option>{/each}</select>
    </label>
    <label class="flex items-center gap-2">{$t('silsilah.down')}
      <select class="input !w-auto" bind:value={turun}>{#each [0, 1, 2, 3, 4, 5, 6] as n}<option value={n}>{n}</option>{/each}</select>
    </label>
    <span class="flex items-center gap-3 text-xs text-gray-600">
      <span><span class="mr-1 inline-block h-3 w-3 rounded border border-blue-300 bg-blue-50 align-middle"></span>{$t('silsilah.legend_m')}</span>
      <span><span class="mr-1 inline-block h-3 w-3 rounded border border-pink-300 bg-pink-50 align-middle"></span>{$t('silsilah.legend_f')}</span>
      <span><span class="mr-1 inline-block h-3 w-3 rounded border border-dashed border-gray-400 bg-gray-50 align-middle"></span>{$t('silsilah.unregistered')}</span>
    </span>
    {#if data.terpotong}<span class="text-amber-700"><i class="fas fa-triangle-exclamation"></i> {$t('silsilah.truncated')}</span>{/if}
  </div>

  <div class="card overflow-x-auto p-4">
    <div class="chart">
      <div class="tree up"><ul>{@render naikNode(data.orang, true)}</ul></div>
      {#if data.orang.anak?.length}
        <div class="tree">
          <ul>
            <li class="akar"><ul>{#each data.orang.anak as a}{@render turunNode(a)}{/each}</ul></li>
          </ul>
        </div>
      {/if}
    </div>
    {#if !data.orang.ayah && !data.orang.ibu && !data.orang.anak?.length}
      <p class="mt-3 text-center text-sm text-gray-500">{$t('silsilah.no_relatives')}</p>
    {/if}
  </div>

  {#if data.saudara.length}
    <div class="card mt-3 p-4">
      <h2 class="mb-2 font-semibold">{$t('silsilah.siblings')}</h2>
      <div class="flex flex-wrap gap-3">{#each data.saudara as s}{@render kartu(s)}{/each}</div>
    </div>
  {/if}
{/if}

<style>
  .chart { display: flex; flex-direction: column; align-items: center; width: max-content; min-width: 100%; }
  .grup { display: flex; align-items: center; justify-content: center; gap: 0.35rem; }
  .sambung { color: #f43f5e; font-size: 0.8rem; }

  /* pohon dengan garis penghubung (CSS murni); .up dibalik vertikal agar leluhur berada di atas */
  .tree ul { display: flex; justify-content: center; position: relative; padding-top: 28px; margin: 0; padding-left: 0; }
  .tree li { list-style: none; position: relative; padding: 28px 8px 0; display: flex; flex-direction: column; align-items: center; }
  .tree ul ul::before { content: ''; position: absolute; top: 0; left: 50%; height: 28px; border-left: 1px solid #9ca3af; }
  .tree li::before, .tree li::after { content: ''; position: absolute; top: 0; right: 50%; width: 50%; height: 28px; border-top: 1px solid #9ca3af; }
  .tree li::after { right: auto; left: 50%; border-left: 1px solid #9ca3af; }
  .tree li:only-child::before, .tree li:only-child::after { display: none; }
  .tree li:only-child { padding-top: 0; }
  .tree li:first-child::before, .tree li:last-child::after { border: 0 none; }
  .tree li:last-child::before { border-right: 1px solid #9ca3af; border-radius: 0 8px 0 0; }
  .tree li:first-child::after { border-radius: 8px 0 0 0; }
  /* simpul teratas tanpa garis masuk */
  .tree > ul { padding-top: 0; }
  .tree > ul > li { padding-top: 0; }
  .tree > ul > li::before, .tree > ul > li::after { display: none; }
  .tree > ul > li.akar { padding: 0; }

  .tree.up { transform: scaleY(-1); }
  .tree.up .kartu, .tree.up .sambung { transform: scaleY(-1); }
</style>
