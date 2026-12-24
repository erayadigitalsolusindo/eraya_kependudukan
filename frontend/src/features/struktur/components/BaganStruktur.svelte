<script lang="ts">
  import FotoOrang from '$features/silsilah/components/FotoOrang.svelte';
  import type { Anggota, Unit } from '../api';

  let {
    akar,
    anak,
    anggotaDi
  }: { akar: Unit[]; anak: Map<number, Unit[]>; anggotaDi: Map<number, Anggota[]> } = $props();

  let zoom = $state(1);
  const ubahZoom = (d: number) => (zoom = Math.min(1.4, Math.max(0.5, Math.round((zoom + d) * 10) / 10)));
</script>

{#snippet orang(a: Anggota)}
  {@const tile = 'flex w-28 flex-col items-center gap-1 rounded-lg px-1 py-2 text-center transition hover:bg-gray-50 ' + (a.selesai ? 'opacity-50 grayscale' : '')}
  {#snippet isi()}
    <FotoOrang id={a.penduduk_id} ada={a.ada_foto} jk={a.jk} />
    <span class="line-clamp-2 text-xs font-semibold leading-tight text-gray-800">{a.nama}</span>
    <span class="rounded-full bg-primary/10 px-2 py-0.5 text-[10px] font-medium leading-tight text-primary">{a.jabatan}</span>
    {#if a.selesai}<span class="text-[10px] text-gray-500">s.d. {a.selesai}</span>{/if}
  {/snippet}
  {#if a.penduduk_id}
    <a href="/penduduk/{a.penduduk_id}" class={tile}>{@render isi()}</a>
  {:else}
    <div class={tile}>{@render isi()}</div>
  {/if}
{/snippet}

{#snippet node(u: Unit)}
  <li>
    <div class="card-unit {u.aktif ? '' : 'opacity-60'}">
      <div class="head"><span class="jenis">{u.jenis}</span><span class="nama">{u.nama}</span></div>
      {#if u.keterangan}<div class="px-2 pt-1 text-[11px] text-gray-500">{u.keterangan}</div>{/if}
      {#if anggotaDi.get(u.id)?.length}
        <div class="flex flex-wrap justify-center gap-1 p-2">
          {#each anggotaDi.get(u.id) ?? [] as a (a.id)}{@render orang(a)}{/each}
        </div>
      {:else}
        <div class="px-3 py-3 text-xs text-gray-400">—</div>
      {/if}
    </div>
    {#if anak.get(u.id)?.length}
      <ul>{#each anak.get(u.id) ?? [] as c (c.id)}{@render node(c)}{/each}</ul>
    {/if}
  </li>
{/snippet}

<div class="mb-2 flex items-center justify-end gap-1 text-sm text-gray-600">
  <button type="button" class="btn-default" aria-label="Perkecil" onclick={() => ubahZoom(-0.1)}><i class="fas fa-search-minus"></i></button>
  <span class="w-12 text-center">{Math.round(zoom * 100)}%</span>
  <button type="button" class="btn-default" aria-label="Perbesar" onclick={() => ubahZoom(0.1)}><i class="fas fa-search-plus"></i></button>
</div>

<div class="overflow-auto rounded-lg border border-gray-200 bg-gradient-to-b from-gray-50 to-white p-4">
  <div class="flex flex-col items-center gap-10" style="zoom: {zoom}">
    {#each akar as u (u.id)}
      <ul class="tree">{@render node(u)}</ul>
    {/each}
  </div>
</div>

<style>
  .tree,
  .tree ul {
    display: flex;
    justify-content: center;
    margin: 0;
    padding: 24px 0 0;
    position: relative;
    list-style: none;
  }
  .tree {
    padding-top: 0;
  }
  .tree li {
    position: relative;
    padding: 24px 8px 0;
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  .tree > li {
    padding-top: 0;
  }
  /* garis penghubung antar saudara */
  .tree ul > li::before,
  .tree ul > li::after {
    content: '';
    position: absolute;
    top: 0;
    right: 50%;
    width: 50%;
    height: 24px;
    border-top: 2px solid #cbd5e1;
  }
  .tree ul > li::after {
    right: auto;
    left: 50%;
    border-left: 2px solid #cbd5e1;
  }
  .tree ul > li:only-child::before,
  .tree ul > li:only-child::after {
    display: none;
  }
  .tree ul > li:only-child {
    padding-top: 24px;
  }
  .tree ul > li:first-child::before,
  .tree ul > li:last-child::after {
    border: 0 none;
  }
  .tree ul > li:last-child::before {
    border-right: 2px solid #cbd5e1;
    border-radius: 0 8px 0 0;
  }
  .tree ul > li:first-child::after {
    border-radius: 8px 0 0 0;
  }
  /* garis turun dari induk ke deretan anak */
  .tree ul::before {
    content: '';
    position: absolute;
    top: 0;
    left: 50%;
    height: 24px;
    border-left: 2px solid #cbd5e1;
  }
  .card-unit {
    min-width: 9rem;
    max-width: 30rem;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    background: white;
    box-shadow: 0 1px 3px rgb(0 0 0 / 0.08);
    overflow: hidden;
  }
  .head {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 8px 12px;
    color: white;
    background: linear-gradient(135deg, #1f4e79, #2f7fb8);
  }
  .jenis {
    font-size: 10px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    opacity: 0.8;
  }
  .nama {
    font-size: 13px;
    font-weight: 600;
    line-height: 1.2;
  }
</style>
