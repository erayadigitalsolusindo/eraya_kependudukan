<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { createProgram, listProgram } from '$features/bantuan/api';
  import { BANTUAN_JENIS, BANTUAN_SASARAN, BANTUAN_SUMBER, type Program, type ProgramInput } from '$features/bantuan/types';
  import CurrencyInput from '$lib/components/CurrencyInput.svelte';
  import DatePicker from '$lib/components/DatePicker.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';
  import { level } from '$lib/stores/me';
  import { fmtTanggal, today } from '$lib/utils/date';
  import { rupiah } from '$lib/utils/rupiah';

  const kosong = () => ({ nama: '', sumber: 'pusat', jenis: 'uang', sasaran: 'keluarga', nilai: '' as number | '', bentuk: '', kuota: '' as number | '', mulai: today(), selesai: '', keterangan: '' });

  let rows = $state<Program[]>([]);
  let loaded = $state(false);
  let error = $state('');
  let showForm = $state(false);
  let form = $state(kosong());
  const key = (p: string, v: string) => `${p}.${v}` as MessageKey;
  const bisaUbah = $derived($level('bantuan') >= 2);

  const totalPenerima = $derived(rows.reduce((a, p) => a + p.penerima, 0));
  const totalDiterima = $derived(rows.reduce((a, p) => a + p.diterima, 0));
  const totalTersalur = $derived(rows.reduce((a, p) => a + p.tersalur, 0));

  async function muat() {
    try {
      rows = (await listProgram()).data;
    } catch (e) {
      error = e instanceof Error ? e.message : tr('error.generic');
    }
    loaded = true;
  }
  onMount(muat);

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    try {
      const body = { ...form, nilai: form.nilai === '' ? 0 : form.nilai, kuota: form.kuota === '' ? 0 : form.kuota } as ProgramInput;
      const r = await createProgram(body);
      goto(`/bantuan/${r.id}`); // lanjut mendaftarkan penerima
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }
</script>

<div class="mb-4 grid gap-3 md:grid-cols-4">
  <div class="card p-3"><div class="text-2xl font-semibold">{rows.length}</div><div class="text-sm text-gray-500">{$t('bantuan.programs')}</div></div>
  <div class="card p-3"><div class="text-2xl font-semibold">{totalPenerima}</div><div class="text-sm text-gray-500">{$t('bantuan.recipients')}</div></div>
  <div class="card p-3"><div class="text-2xl font-semibold">{totalDiterima}</div><div class="text-sm text-gray-500">{$t('bantuan.delivered')}</div></div>
  <div class="card p-3"><div class="text-2xl font-semibold">{rupiah(totalTersalur)}</div><div class="text-sm text-gray-500">{$t('bantuan.total_delivered')}</div></div>
</div>

<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('bantuan.title')}</h3>
    {#if bisaUbah}<button class="btn-primary ml-auto" onclick={() => (showForm = !showForm)}><i class="fas fa-plus"></i> {$t('bantuan.add_program')}</button>{/if}
  </div>
  <div class="card-body">
    <p class="mb-3 text-sm text-gray-500">{$t('bantuan.hint')}</p>
    {#if error}<div class="alert-danger">{error}</div>{/if}

    {#if showForm}
      <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={simpan}>
        <div class="grid gap-3 md:grid-cols-3">
          <div class="md:col-span-3"><label class="label" for="b-nama">{$t('bantuan.name')}</label><input id="b-nama" class="input" required maxlength="120" placeholder={$t('bantuan.name_ph')} bind:value={form.nama} /></div>
          <div>
            <label class="label" for="b-sumber">{$t('bantuan.source')}</label>
            <select id="b-sumber" class="input" bind:value={form.sumber}>{#each BANTUAN_SUMBER as s (s)}<option value={s}>{$t(key('bantuan.src', s))}</option>{/each}</select>
          </div>
          <div>
            <label class="label" for="b-jenis">{$t('bantuan.kind')}</label>
            <select id="b-jenis" class="input" bind:value={form.jenis}>{#each BANTUAN_JENIS as s (s)}<option value={s}>{$t(key('bantuan.kind', s))}</option>{/each}</select>
          </div>
          <div>
            <label class="label" for="b-sasaran">{$t('bantuan.target')}</label>
            <select id="b-sasaran" class="input" bind:value={form.sasaran}>{#each BANTUAN_SASARAN as s (s)}<option value={s}>{$t(key('bantuan.target', s))}</option>{/each}</select>
          </div>
          <div>
            <label class="label" for="b-nilai">{form.jenis === 'uang' ? $t('bantuan.value_per_recipient') : $t('bantuan.value_est')}</label>
            <CurrencyInput id="b-nilai" bind:value={form.nilai} />
          </div>
          <div><label class="label" for="b-bentuk">{$t('bantuan.form_of_aid')}</label><input id="b-bentuk" class="input" maxlength="120" placeholder={$t('bantuan.form_ph')} bind:value={form.bentuk} /></div>
          <div><label class="label" for="b-kuota">{$t('bantuan.quota')}</label><input id="b-kuota" class="input" type="number" min="1" placeholder={$t('bantuan.quota_ph')} bind:value={form.kuota} /></div>
          <div><label class="label" for="b-mulai">{$t('bantuan.start')}</label><DatePicker id="b-mulai" required bind:value={form.mulai} /></div>
          <div><label class="label" for="b-selesai">{$t('bantuan.end')}</label><DatePicker id="b-selesai" bind:value={form.selesai} /></div>
          <div class="md:col-span-3"><label class="label" for="b-ket">{$t('bantuan.desc')}</label><textarea id="b-ket" class="input" rows="2" maxlength="1000" bind:value={form.keterangan}></textarea></div>
        </div>
        <button class="btn-success mt-4">{$t('common.save')}</button>
      </form>
    {/if}

    <div class="overflow-x-auto">
      <table class="w-full border border-gray-200 text-sm">
        <thead class="bg-gray-50 text-left">
          <tr>
            <th class="border-b p-2">{$t('bantuan.name')}</th><th class="border-b p-2">{$t('bantuan.source')}</th><th class="border-b p-2">{$t('bantuan.period')}</th>
            <th class="border-b p-2 text-right">{$t('bantuan.recipients')}</th><th class="border-b p-2 text-right">{$t('bantuan.delivered')}</th>
            <th class="border-b p-2 text-right">{$t('bantuan.total_delivered')}</th><th class="border-b p-2"></th>
          </tr>
        </thead>
        <tbody>
          {#each rows as p (p.id)}
            <tr class="hover:bg-gray-50 {p.aktif ? '' : 'text-gray-400'}">
              <td class="border-b p-2">
                {p.nama}
                {#if !p.aktif}<span class="ml-1 rounded bg-gray-200 px-1.5 text-xs text-gray-700">{$t('bantuan.closed')}</span>{/if}
                <div class="text-xs text-gray-500">{$t(key('bantuan.kind', p.jenis))} · {$t(key('bantuan.target', p.sasaran))}{#if p.bentuk} · {p.bentuk}{/if}</div>
              </td>
              <td class="border-b p-2">{$t(key('bantuan.src', p.sumber))}</td>
              <td class="whitespace-nowrap border-b p-2">{fmtTanggal(p.mulai)}{#if p.selesai} – {fmtTanggal(p.selesai)}{/if}</td>
              <td class="border-b p-2 text-right">{p.penerima}{#if p.kuota}<span class="text-gray-500"> / {p.kuota}</span>{/if}</td>
              <td class="border-b p-2 text-right">{p.diterima}</td>
              <td class="border-b p-2 text-right">{p.jenis === 'uang' || p.tersalur ? rupiah(p.tersalur) : '–'}</td>
              <td class="border-b p-2 text-right"><a class="btn-default !py-0.5" href="/bantuan/{p.id}"><i class="fas fa-eye"></i> {$t('common.detail')}</a></td>
            </tr>
          {:else}
            {#if loaded}<tr><td colspan="7" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>{/if}
          {/each}
        </tbody>
      </table>
    </div>
  </div>
</div>
