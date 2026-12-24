<script lang="ts">
  import { onMount } from 'svelte';
  import { listUsulan, setujuiUsulan, tolakUsulan, type Usulan, type UsulanStatus } from '$features/pekerjaan/api';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { muatRef } from '$lib/pekerjaan';

  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const TABS: UsulanStatus[] = ['menunggu', 'disetujui', 'ditolak'];

  let tab = $state<UsulanStatus>('menunggu');
  let rows = $state<Usulan[]>([]);
  let nama = $state<Record<number, string>>({}); // nama yang boleh dirapikan sebelum disetujui
  let error = $state('');
  let info = $state('');
  let busy = $state(false);

  async function muat() {
    try {
      rows = await listUsulan(tab);
      nama = Object.fromEntries(rows.map((r) => [r.id, r.nama]));
      error = '';
    } catch (e) {
      error = msg(e);
    }
  }
  function pilih(s: UsulanStatus) {
    tab = s;
    info = '';
    muat();
  }
  async function setujui(u: Usulan) {
    busy = true;
    try {
      const r = await setujuiUsulan(u.id, (nama[u.id] ?? u.nama).trim());
      info = tr('pekerjaan.approved', { n: r.penduduk });
      await Promise.all([muat(), muatRef()]);
    } catch (e) {
      error = msg(e);
    }
    busy = false;
  }
  async function tolak(u: Usulan) {
    const alasan = prompt(tr('pekerjaan.reject_reason'), '');
    if (alasan === null) return;
    busy = true;
    try {
      await tolakUsulan(u.id, alasan);
      info = tr('pekerjaan.rejected');
      await muat();
    } catch (e) {
      error = msg(e);
    }
    busy = false;
  }
  onMount(muat);
</script>

<div class="card">
  <div class="card-header"><h3 class="text-lg font-medium">{$t('pekerjaan.title')}</h3></div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-500">{$t('pekerjaan.hint')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-800">{info}</div>{/if}

    <div class="mb-3 flex gap-1 border-b border-gray-200">
      {#each TABS as s (s)}
        <button class="-mb-px border-b-2 px-3 py-1.5 text-sm {tab === s ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-500 hover:text-gray-700'}" onclick={() => pilih(s)}>
          {$t(`pekerjaan.status.${s}` as MessageKey)}
        </button>
      {/each}
    </div>

    <div class="overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="text-left text-xs uppercase text-gray-500">
          <tr>
            <th class="py-2 pr-3">{$t('pekerjaan.name')}</th>
            <th class="py-2 pr-3">{$t('pekerjaan.count')}</th>
            <th class="py-2 pr-3">{$t('pekerjaan.by')}</th>
            <th class="py-2 pr-3">{$t('pekerjaan.date')}</th>
            <th class="py-2"></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          {#each rows as u (u.id)}
            <tr>
              <td class="py-2 pr-3">
                {#if tab === 'menunggu'}
                  <input class="input" maxlength="100" aria-label={$t('pekerjaan.name')} bind:value={nama[u.id]} />
                {:else}
                  {u.nama}
                  {#if u.alasan}<div class="text-xs text-gray-500">{u.alasan}</div>{/if}
                {/if}
              </td>
              <td class="py-2 pr-3">{u.jumlah}</td>
              <td class="py-2 pr-3">{u.pengaju || '—'}</td>
              <td class="py-2 pr-3 whitespace-nowrap">{u.tanggal}</td>
              <td class="py-2 text-right whitespace-nowrap">
                {#if tab === 'menunggu'}
                  <button class="btn-success" disabled={busy || (nama[u.id] ?? '').trim().length < 2} onclick={() => setujui(u)}><i class="fas fa-check"></i> {$t('pekerjaan.approve')}</button>
                  <button class="btn-default" disabled={busy} onclick={() => tolak(u)}><i class="fas fa-times"></i> {$t('pekerjaan.reject')}</button>
                {/if}
              </td>
            </tr>
          {:else}
            <tr><td colspan="5" class="py-6 text-center text-gray-500">{$t('pekerjaan.empty')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
</div>
