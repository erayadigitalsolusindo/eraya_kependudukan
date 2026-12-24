<script lang="ts">
  import { onMount } from 'svelte';
  import { getRingkasan, getTemuan } from '$features/kualitas/api';
  import { TINGKAT_COLOR, type RingkasanRow, type TemuanPage } from '$features/kualitas/types';
  import Pagination from '$lib/components/Pagination.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';

  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const rule = (k: string) => `kualitas.rule.${k}` as MessageKey;
  const desc = (k: string) => `kualitas.desc.${k}` as MessageKey;

  let rows = $state<RingkasanRow[]>([]);
  let dipilih = $state('');
  let hasil = $state<TemuanPage | null>(null);
  let page = $state(1);
  let error = $state('');
  let memuat = $state(false);

  const urut = { error: 0, warn: 1, info: 2 } as const;
  const kelompok = $derived(
    (['penduduk', 'keluarga'] as const).map((e) => ({
      entitas: e,
      rows: rows.filter((r) => r.entitas === e).sort((a, b) => urut[a.tingkat] - urut[b.tingkat])
    }))
  );
  const totalTemuan = $derived(rows.reduce((s, r) => s + r.jumlah, 0));
  const totalError = $derived(rows.filter((r) => r.tingkat === 'error').reduce((s, r) => s + r.jumlah, 0));

  async function muatRingkasan(fresh = false) {
    memuat = true;
    try {
      rows = (await getRingkasan(fresh)).data;
      error = '';
      if (dipilih) await muatTemuan();
    } catch (e) {
      error = msg(e);
    }
    memuat = false;
  }
  async function muatTemuan() {
    try {
      hasil = await getTemuan(dipilih, page);
    } catch (e) {
      error = msg(e);
    }
  }
  function pilih(k: string) {
    dipilih = k;
    page = 1;
    muatTemuan();
  }
  onMount(() => muatRingkasan());

  const tautan = (id: number, ent: string) => (ent === 'keluarga' ? `/keluarga/${id}` : `/penduduk/${id}/ubah`);
</script>

<div class="card">
  <div class="card-header flex-wrap gap-2">
    <h3 class="text-lg font-medium">{$t('kualitas.title')}</h3>
    <button class="btn-default ml-auto" disabled={memuat} onclick={() => muatRingkasan(true)}><i class="fas fa-sync"></i> {$t('kualitas.refresh')}</button>
  </div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-500">{$t('kualitas.hint')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if rows.length}
      <p class="mb-3 text-sm">
        {#if totalTemuan === 0}<span class="text-green-700"><i class="fas fa-check-circle"></i> {$t('kualitas.clean')}</span>
        {:else}{$t('kualitas.summary', { n: totalTemuan, e: totalError })}{/if}
      </p>
    {/if}

    <div class="grid gap-4 lg:grid-cols-[22rem_1fr]">
      <div class="space-y-4">
        {#each kelompok as g (g.entitas)}
          <div>
            <h4 class="mb-1 text-xs font-semibold uppercase tracking-wide text-gray-500">{$t(`audit.entity.${g.entitas}` as MessageKey)}</h4>
            <ul class="divide-y divide-gray-100 rounded border border-gray-200">
              {#each g.rows as r (r.kode)}
                <li>
                  <button
                    type="button"
                    class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm hover:bg-gray-50 {dipilih === r.kode ? 'bg-gray-100 font-medium' : ''}"
                    onclick={() => pilih(r.kode)}
                  >
                    <span class="min-w-0 flex-1">{$t(rule(r.kode))}</span>
                    <span class="rounded px-2 py-0.5 text-xs {r.jumlah === 0 ? 'bg-green-100 text-green-800' : TINGKAT_COLOR[r.tingkat]}">{r.jumlah}</span>
                  </button>
                </li>
              {/each}
            </ul>
          </div>
        {/each}
      </div>

      <div>
        {#if hasil}
          <div class="mb-3 rounded border border-gray-200 bg-gray-50 p-3 text-sm">
            <div class="mb-1 flex items-center gap-2">
              <span class="font-medium">{$t(rule(hasil.kode))}</span>
              <span class="rounded px-2 py-0.5 text-xs {TINGKAT_COLOR[hasil.tingkat]}">{$t(`kualitas.level.${hasil.tingkat}` as MessageKey)}</span>
            </div>
            <p class="text-gray-600">{$t(desc(hasil.kode))}</p>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full border border-gray-200 text-sm">
              <thead class="bg-gray-50 text-left">
                <tr>
                  {#if hasil.entitas === 'keluarga'}
                    <th class="border-b p-2">{$t('keluarga.no_kk')}</th><th class="border-b p-2">{$t('keluarga.head')}</th>
                  {:else}
                    <th class="border-b p-2">{$t('penduduk.nik')}</th><th class="border-b p-2">{$t('penduduk.name')}</th><th class="border-b p-2">{$t('keluarga.no_kk')}</th>
                  {/if}
                  <th class="border-b p-2">{$t('kualitas.col_info')}</th><th class="border-b p-2"></th>
                </tr>
              </thead>
              <tbody>
                {#each hasil.data as r (r.id)}
                  <tr class="hover:bg-gray-50">
                    {#if hasil.entitas === 'keluarga'}
                      <td class="border-b p-2">{r.no_kk}</td><td class="border-b p-2">{r.kepala || '–'}</td>
                    {:else}
                      <td class="border-b p-2">{r.nik}</td><td class="border-b p-2">{r.nama}</td><td class="border-b p-2">{r.no_kk || '–'}</td>
                    {/if}
                    <td class="border-b p-2 text-gray-600">{r.info}</td>
                    <td class="border-b p-2 text-right"><a class="btn-default !py-0.5" href={tautan(r.id, hasil.entitas)}><i class="fas fa-pen"></i> {$t('kualitas.fix')}</a></td>
                  </tr>
                {:else}
                  <tr><td colspan="5" class="p-4 text-center text-gray-500">{$t('kualitas.none')}</td></tr>
                {/each}
              </tbody>
            </table>
          </div>
          <Pagination page={hasil.page} total={hasil.total} size={hasil.size} onchange={(p) => { page = p; muatTemuan(); }} />
        {:else}
          <p class="p-4 text-sm text-gray-500">{$t('kualitas.pick')}</p>
        {/if}
      </div>
    </div>
  </div>
</div>
