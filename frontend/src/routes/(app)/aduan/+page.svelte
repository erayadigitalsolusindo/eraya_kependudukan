<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { createAduan, listAduan } from '$features/aduan/api';
  import { statusWarna } from '$features/aduan/status';
  import { ADUAN_KATEGORI, ADUAN_STATUS, type AduanInput, type AduanList, type AduanRow } from '$features/aduan/types';
  import { loadRtOptions, type RtOption } from '$features/wilayah/rt';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { fmtTanggal } from '$lib/utils/date';

  const kosong = (): Omit<AduanInput, 'wilayah_id'> & { wilayah_id: number | '' } => ({
    jenis: 'pengaduan', kategori: 'jalan', judul: '', deskripsi: '', lokasi: '', wilayah_id: '', prioritas: 'normal', pelapor_nama: '', kontak: '', anonim: false
  });

  let rows = $state<AduanRow[]>([]);
  let perStatus = $state<AduanList['per_status']>({});
  let rata = $state<number | null>(null);
  let total = $state(0);
  let size = $state(20);
  let pageNo = $state(1);
  let cari = $state('');
  let fStatus = $state('');
  let fKat = $state('');
  let error = $state('');
  let info = $state('');
  let showForm = $state(false);
  let rts = $state<RtOption[]>([]);
  let form = $state(kosong());
  const rtOptions = $derived(rts.map((r) => ({ value: r.id, label: r.label })));
  const key = (p: string, v: string) => `${p}.${v}` as MessageKey;

  async function muat() {
    try {
      const r = await listAduan({ page: pageNo, status: fStatus, kategori: fKat, cari });
      rows = r.data;
      total = r.total;
      size = r.size;
      perStatus = r.per_status;
      rata = r.rata_hari_selesai;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
  }

  onMount(() => {
    muat();
    loadRtOptions().then((r) => (rts = r));
  });

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    error = info = '';
    try {
      const r = await createAduan({ ...form, wilayah_id: form.wilayah_id === '' ? 0 : Number(form.wilayah_id) });
      goto(`/aduan/${r.id}`); // lanjut ke detail: tambah foto, atur status
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }
</script>

<div class="mb-4 grid gap-3 md:grid-cols-3 lg:grid-cols-6">
  {#each ADUAN_STATUS as s (s)}
    <button class="card p-3 text-left hover:bg-gray-50 {fStatus === s ? 'ring-2 ring-primary' : ''}" onclick={() => { fStatus = fStatus === s ? '' : s; pageNo = 1; muat(); }}>
      <div class="text-2xl font-semibold">{perStatus[s] ?? 0}</div>
      <div class="text-sm text-gray-500">{$t(key('aduan.status', s))}</div>
    </button>
  {/each}
</div>

<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('aduan.title')}</h3>
    {#if rata !== null}<span class="ml-4 text-sm text-gray-500">{$t('aduan.avg_days', { n: rata.toFixed(1) })}</span>{/if}
    <button class="btn-primary ml-auto" onclick={() => (showForm = !showForm)}><i class="fas fa-plus"></i> {$t('aduan.add')}</button>
  </div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-500">{$t('aduan.hint')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 p-3 text-sm text-green-800">{info}</div>{/if}

    {#if showForm}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpan}>
        <div class="grid gap-3 md:grid-cols-3">
          <div>
            <label class="label" for="a-jenis">{$t('aduan.kind')}</label>
            <select id="a-jenis" class="input" bind:value={form.jenis}>
              <option value="pengaduan">{$t('aduan.kind.pengaduan')}</option><option value="aspirasi">{$t('aduan.kind.aspirasi')}</option>
            </select>
          </div>
          <div>
            <label class="label" for="a-kat">{$t('aduan.category')}</label>
            <select id="a-kat" class="input" bind:value={form.kategori}>
              {#each ADUAN_KATEGORI as k (k)}<option value={k}>{$t(key('aduan.cat', k))}</option>{/each}
            </select>
          </div>
          <div>
            <label class="label" for="a-pri">{$t('aduan.priority')}</label>
            <select id="a-pri" class="input" bind:value={form.prioritas}>
              <option value="normal">{$t('aduan.priority.normal')}</option><option value="mendesak">{$t('aduan.priority.mendesak')}</option>
            </select>
          </div>
          <div class="md:col-span-3"><label class="label" for="a-judul">{$t('aduan.subject')}</label><input id="a-judul" class="input" required maxlength="150" bind:value={form.judul} /></div>
          <div class="md:col-span-3"><label class="label" for="a-desk">{$t('aduan.desc')}</label><textarea id="a-desk" class="input" rows="3" required maxlength="3000" bind:value={form.deskripsi}></textarea></div>
          <div class="md:col-span-2"><label class="label" for="a-lok">{$t('aduan.location')}</label><input id="a-lok" class="input" maxlength="200" placeholder={$t('aduan.location_ph')} bind:value={form.lokasi} /></div>
          <div><label class="label" for="a-wil">{$t('aduan.area')}</label><Select id="a-wil"options={rtOptions} placeholder="—" bind:value={form.wilayah_id} /></div>
          <div><label class="label" for="a-pel">{$t('aduan.reporter')}</label><input id="a-pel" class="input" maxlength="120" bind:value={form.pelapor_nama} /></div>
          <div><label class="label" for="a-kon">{$t('aduan.contact')}</label><input id="a-kon" class="input" maxlength="40" inputmode="tel" bind:value={form.kontak} /></div>
          <label class="flex items-end gap-2 pb-1.5 text-sm"><input type="checkbox" bind:checked={form.anonim} /> {$t('aduan.anonymous')}</label>
        </div>
        <button class="btn-success mt-4">{$t('common.save')}</button>
      </form>
    {/if}

    <form class="mb-4 flex flex-wrap gap-2" onsubmit={(e) => { e.preventDefault(); pageNo = 1; muat(); }}>
      <select class="input !w-48" aria-label={$t('aduan.category')} bind:value={fKat} onchange={() => { pageNo = 1; muat(); }}>
        <option value="">{$t('aduan.all_category')}</option>
        {#each ADUAN_KATEGORI as k (k)}<option value={k}>{$t(key('aduan.cat', k))}</option>{/each}
      </select>
      <select class="input !w-44" aria-label={$t('aduan.new_status')} bind:value={fStatus} onchange={() => { pageNo = 1; muat(); }}>
        <option value="">{$t('aduan.all_status')}</option>
        {#each ADUAN_STATUS as s (s)}<option value={s}>{$t(key('aduan.status', s))}</option>{/each}
      </select>
      <input class="input max-w-sm" placeholder={$t('aduan.search_ph')} bind:value={cari} />
      <button class="btn-default">{$t('common.search')}</button>
    </form>

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('aduan.number')}</th><th class="border-b p-2">{$t('aduan.subject')}</th><th class="border-b p-2">{$t('aduan.category')}</th>
            <th class="border-b p-2">{$t('aduan.reporter')}</th><th class="border-b p-2">{$t('aduan.sent_at')}</th><th class="border-b p-2">{$t('kas.status')}</th><th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as r (r.id)}
            <tr class="hover:bg-gray-50">
              <td class="whitespace-nowrap border-b p-2">{r.nomor}</td>
              <td class="border-b p-2">
                {#if r.prioritas === 'mendesak'}<span class="mr-1 rounded bg-red-100 px-1.5 text-xs text-red-700">{$t('aduan.priority.mendesak')}</span>{/if}{r.judul}
                {#if r.lokasi}<div class="text-xs text-gray-500">{r.lokasi}</div>{/if}
              </td>
              <td class="border-b p-2">{$t(key('aduan.cat', r.kategori))}</td>
              <td class="border-b p-2">{r.pelapor || $t('aduan.anon_label')}</td>
              <td class="whitespace-nowrap border-b p-2">{fmtTanggal(r.tanggal)}{#if r.terlambat}<div class="text-xs text-red-600">{$t('aduan.overdue')}</div>{/if}</td>
              <td class="border-b p-2">
                <span class="rounded px-2 py-0.5 text-xs {statusWarna[r.status]}">{$t(key('aduan.status', r.status))}</span>
                {#if r.status === 'dijadwalkan' && r.jadwal}<div class="text-xs text-gray-500">{fmtTanggal(r.jadwal)}</div>{/if}
              </td>
              <td class="border-b p-2 text-right"><a class="btn-default !py-0.5" href="/aduan/{r.id}"><i class="fas fa-eye"></i> {$t('common.detail')}</a></td>
            </tr>
          {:else}
            <tr><td colspan="7" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  <Pagination page={pageNo} {total} {size} onchange={(p) => { pageNo = p; muat(); }} />
</div>
