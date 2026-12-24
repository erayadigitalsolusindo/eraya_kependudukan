<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { addAnggota, deleteKeluarga, getKeluarga, removeAnggota, setHubungan } from '$features/keluarga/api';
  import { SHDK_CODES, SHDK_KEPALA, type Anggota, type KeluargaDetail } from '$features/keluarga/types';
  import KartuKeluarga from '$features/keluarga/components/KartuKeluarga.svelte';
  import OperasiKK from '$features/keluarga/components/OperasiKK.svelte';
  import { getRiwayatKeluarga } from '$features/audit/api';
  import Riwayat from '$features/audit/components/Riwayat.svelte';
  import PendudukPicker from '$lib/components/PendudukPicker.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';

  const id = $derived(page.params.id ?? '');
  const shdk = (c: number): MessageKey => `shdk.${c}` as MessageKey;
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  let kk = $state<KeluargaDetail | null>(null);
  let error = $state('');
  let baru = $state({ penduduk_id: 0, hubungan_keluarga: 4 });
  let pickerKey = $state(0);
  let tab = $state<'anggota' | 'kk' | 'riwayat' | 'operasi'>('anggota');

  async function muat() {
    kk = await getKeluarga(id);
  }
  // id berubah (mis. setelah pecah/gabung membuka KK lain di rute yang sama) -> muat ulang
  $effect(() => {
    void id;
    error = '';
    muat().catch((e) => (error = msg(e)));
  });

  async function aksi(fn: () => Promise<unknown>) {
    error = '';
    try {
      await fn();
      await muat();
    } catch (e) {
      error = msg(e);
    }
  }

  function tambah(e: SubmitEvent) {
    e.preventDefault();
    if (!baru.penduduk_id) {
      error = tr('keluarga.pick_member');
      return;
    }
    aksi(async () => {
      await addAnggota(id, baru.penduduk_id, baru.hubungan_keluarga);
      baru = { penduduk_id: 0, hubungan_keluarga: 4 };
      pickerKey++;
    });
  }

  const ubahHubungan = (a: Anggota, v: string) => aksi(() => setHubungan(id, a.id, Number(v)));
  const keluarkan = (a: Anggota) => confirm(tr('keluarga.confirm_remove', { name: a.nama })) && aksi(() => removeAnggota(id, a.id));

  async function hapusKK() {
    if (!confirm(tr('keluarga.confirm_delete'))) return;
    error = '';
    try {
      await deleteKeluarga(id);
      goto('/keluarga');
    } catch (e) {
      error = msg(e);
    }
  }

  const shdkOptions = $derived(SHDK_CODES.map((c) => ({ value: c, label: $t(shdk(c)) })));
</script>

<a href="/keluarga" class="mb-3 inline-block text-sm text-primary hover:underline"><i class="fas fa-arrow-left"></i> {$t('common.back')}</a>
{#if error}<div class="alert-danger">{error}</div>{/if}

{#if kk}
  <div class="card mb-4">
    <div class="card-header">
      <h3 class="text-lg font-medium">{$t('keluarga.card', { no: kk.no_kk })}</h3>
      <button class="btn-default ml-auto text-red-600" onclick={hapusKK}><i class="fas fa-trash"></i> {$t('keluarga.delete')}</button>
    </div>
    <div class="card-body text-sm">
      <div><span class="text-gray-500">{$t('keluarga.area')}:</span> {kk.wilayah}</div>
      <div><span class="text-gray-500">{$t('keluarga.address')}:</span> {kk.alamat || '-'}</div>
    </div>
  </div>

  <div class="card">
    <div class="flex items-center gap-1 border-b border-gray-200 px-2 pt-2" role="tablist">
      {#each [['anggota', 'keluarga.tab_members'], ['kk', 'keluarga.tab_kk'], ['riwayat', 'keluarga.tab_history'], ['operasi', 'keluarga.tab_ops']] as [key, label] (key)}
        <button
          type="button"
          role="tab"
          aria-selected={tab === key}
          class="whitespace-nowrap rounded-t border-b-2 px-3 py-2 text-sm {tab === key ? 'border-primary font-medium text-primary' : 'border-transparent text-gray-600 hover:text-gray-900'}"
          onclick={() => (tab = key as 'anggota' | 'kk' | 'riwayat' | 'operasi')}
        >{$t(label as MessageKey)}</button>
      {/each}
      {#if tab === 'kk'}<button type="button" class="btn-default mb-1 ml-auto" onclick={() => window.print()}><i class="fas fa-print"></i> {$t('kk.print')}</button>{/if}
    </div>
    {#if tab === 'operasi'}
    <div role="tabpanel"><OperasiKK {kk} onubah={muat} /></div>
    {:else if tab === 'riwayat'}
    <div role="tabpanel">{#key kk.id}<Riwayat muat={() => getRiwayatKeluarga(kk!.id)} />{/key}</div>
    {:else if tab === 'kk'}
    <div class="card-body" role="tabpanel">
      <KartuKeluarga {kk} />
      <p class="mt-2 text-xs text-gray-500">{$t('kk.note')}</p>
    </div>
    {:else}
    <div class="card-body" role="tabpanel">
      <form class="mb-4 grid items-end gap-3 rounded border border-gray-200 bg-gray-50 p-4 md:grid-cols-[1fr_12rem_auto]" onsubmit={tambah}>
        <div>
          <span class="label">{$t('keluarga.add_member')}</span>
          {#key pickerKey}<PendudukPicker onpilih={(p) => (baru.penduduk_id = p.id)} />{/key}
        </div>
        <div>
          <label class="label" for="shdk">{$t('keluarga.relationship')}</label>
          <Select id="shdk" required options={shdkOptions.filter((o) => o.value !== SHDK_KEPALA)} bind:value={baru.hubungan_keluarga} />
        </div>
        <button class="btn-primary"><i class="fas fa-plus"></i> {$t('common.add')}</button>
      </form>

      <div class="overflow-x-auto">
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr>
              <th class="border-b p-2">{$t('penduduk.nik')}</th><th class="border-b p-2">{$t('penduduk.name')}</th><th class="border-b p-2">{$t('sex.short')}</th>
              <th class="border-b p-2">{$t('penduduk.dob')}</th><th class="border-b p-2">{$t('keluarga.relationship')}</th><th class="border-b p-2"></th>
            </tr>
          </thead>
          <tbody>
            {#each kk.anggota as a (a.id)}
              <tr class="hover:bg-gray-50">
                <td class="border-b p-2">{a.nik}</td><td class="border-b p-2">{a.nama}</td><td class="border-b p-2">{a.jenis_kelamin}</td><td class="border-b p-2">{a.tanggal_lahir}</td>
                <td class="border-b p-2">
                  <div class="w-44"><Select options={shdkOptions} required value={a.hubungan_keluarga} onchange={(v) => ubahHubungan(a, String(v))} /></div>
                </td>
                <td class="border-b p-2 text-right">
                  {#if a.hubungan_keluarga !== SHDK_KEPALA}
                    <button class="btn-default !py-0.5 text-red-600" onclick={() => keluarkan(a)}><i class="fas fa-user-minus"></i> {$t('keluarga.remove')}</button>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <p class="mt-2 text-xs text-gray-500">{$t('keluarga.head_note')}</p>
    </div>
    {/if}
  </div>
{/if}
