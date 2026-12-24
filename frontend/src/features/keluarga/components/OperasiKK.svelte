<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { gabungKeluarga, gantiKepala, pecahKeluarga, pindahKeluarga } from '../api';
  import { SHDK_CODES, SHDK_KEPALA, type KeluargaDetail, type KeluargaRow } from '../types';
  import { loadRtOptions, type RtOption } from '$features/wilayah/rt';
  import KeluargaPicker from '$lib/components/KeluargaPicker.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';

  // Operasi KK: ganti kepala, pindah wilayah, pecah, gabung. Aturan "satu kepala per KK" dijaga server (satu transaksi);
  // form ini hanya mencegah isian yang pasti ditolak.
  let { kk, onubah }: { kk: KeluargaDetail; onubah: () => Promise<void> | void } = $props();

  const LAINNYA = 11;
  const shdkLabel = (c: number) => $t(`shdk.${c}` as MessageKey);
  const bukanKepala = SHDK_CODES.filter((c) => c !== SHDK_KEPALA);
  const shdkOptions = $derived(bukanKepala.map((c) => ({ value: c, label: shdkLabel(c) })));
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));

  let error = $state('');
  let info = $state('');
  let rtOptions = $state<RtOption[]>([]);
  onMount(() => loadRtOptions().then((o) => (rtOptions = o)).catch(() => {}));
  const rtSelect = $derived(rtOptions.map((o) => ({ value: o.id, label: o.label })));

  const anggotaLain = $derived(kk.anggota.filter((a) => a.hubungan_keluarga !== SHDK_KEPALA));
  const anggotaHidup = $derived(anggotaLain.filter((a) => a.status_dasar === 'hidup'));
  const kepalaLama = $derived(kk.anggota.find((a) => a.hubungan_keluarga === SHDK_KEPALA));

  // fn mengembalikan true bila KK ini sudah tidak ada / halaman berpindah (tidak perlu muat ulang).
  async function jalankan(konfirmasi: string | null, fn: () => Promise<unknown>) {
    error = '';
    info = '';
    if (konfirmasi && !confirm(konfirmasi)) return;
    try {
      if ((await fn()) === true) return;
      info = tr('op.done');
      await onubah();
    } catch (e) {
      error = msg(e);
    }
  }

  // --- ganti kepala
  let kepalaBaru = $state<string | number>('');
  let shdkKepalaLama = $state<string | number>(LAINNYA);
  const headOptions = $derived(anggotaHidup.map((a) => ({ value: a.id, label: `${a.nama} (${a.nik})` })));
  const submitKepala = (e: SubmitEvent) => {
    e.preventDefault();
    if (kepalaBaru === '') return (error = tr('op.pick_member'));
    jalankan(null, async () => {
      await gantiKepala(kk.id, Number(kepalaBaru), Number(shdkKepalaLama));
      kepalaBaru = '';
      shdkKepalaLama = LAINNYA;
    });
  };

  // --- pindah
  let rtTujuan = $state<string | number>('');
  let alamatBaru = $state('');
  $effect(() => {
    alamatBaru = kk.alamat;
  });
  const submitPindah = (e: SubmitEvent) => {
    e.preventDefault();
    if (rtTujuan === '') return (error = tr('keluarga.pick_rt'));
    jalankan(tr('op.confirm_move'), async () => {
      await pindahKeluarga(kk.id, Number(rtTujuan), alamatBaru);
      rtTujuan = '';
    });
  };

  // --- pecah
  let noKKBaru = $state('');
  let rtBaru = $state<string | number>('');
  let ikut = $state<Record<number, boolean>>({});
  let hubPecah = $state<Record<number, number>>({});
  let kepalaPecah = $state<number>(0);
  const hubDi = (id: number) => hubPecah[id] ?? LAINNYA;
  const terpilih = $derived(anggotaHidup.filter((a) => ikut[a.id]));
  $effect(() => {
    if (kepalaPecah && !ikut[kepalaPecah]) kepalaPecah = 0;
  });
  const submitPecah = (e: SubmitEvent) => {
    e.preventDefault();
    if (!kepalaPecah) return (error = tr('op.need_head'));
    jalankan(tr('op.confirm_split'), async () => {
      const r = await pecahKeluarga(kk.id, {
        no_kk: noKKBaru,
        wilayah_id: rtBaru === '' ? undefined : Number(rtBaru),
        kepala_penduduk_id: kepalaPecah,
        anggota: terpilih.filter((a) => a.id !== kepalaPecah).map((a) => ({ penduduk_id: a.id, hubungan_keluarga: hubDi(a.id) }))
      });
      await goto(`/keluarga/${r.id}`);
      return true;
    });
  };

  // --- gabung
  let tujuan = $state<KeluargaRow | null>(null);
  let hubGabung = $state<Record<number, number>>({});
  const hubGb = (id: number, awal: number) => hubGabung[id] ?? (awal === SHDK_KEPALA ? LAINNYA : awal);
  const submitGabung = (e: SubmitEvent) => {
    e.preventDefault();
    if (!tujuan) return (error = tr('op.need_target'));
    const tgt = tujuan;
    jalankan(tr('op.confirm_merge'), async () => {
      await gabungKeluarga(kk.id, tgt.id, kk.anggota.map((a) => ({ penduduk_id: a.id, hubungan_keluarga: hubGb(a.id, a.hubungan_keluarga) })));
      await goto(`/keluarga/${tgt.id}`);
      return true;
    });
  };
</script>

{#if error}<div class="alert-danger mx-4 mt-4">{error}</div>{/if}
{#if info}<div class="mx-4 mt-4 rounded border border-green-200 bg-green-50 p-2 text-sm text-green-800">{info}</div>{/if}

<div class="grid gap-4 p-4 lg:grid-cols-2">
  <section class="rounded border border-gray-200 p-4">
    <h4 class="mb-1 font-medium"><i class="fas fa-user-tie"></i> {$t('op.change_head')}</h4>
    <p class="mb-3 text-xs text-gray-500">{$t('op.change_head_hint')}</p>
    <form class="grid gap-3" onsubmit={submitKepala}>
      <div>
        <span class="label">{$t('op.new_head')}</span>
        <Select required options={headOptions} placeholder={$t('op.pick_member')} bind:value={kepalaBaru} />
      </div>
      <div>
        <span class="label">{$t('op.old_head_becomes')}{kepalaLama ? ` (${kepalaLama.nama})` : ''}</span>
        <Select required options={shdkOptions} bind:value={shdkKepalaLama} />
      </div>
      <button class="btn-primary justify-self-start" disabled={!headOptions.length}>{$t('op.apply')}</button>
    </form>
  </section>

  <section class="rounded border border-gray-200 p-4">
    <h4 class="mb-1 font-medium"><i class="fas fa-truck-moving"></i> {$t('op.move')}</h4>
    <p class="mb-3 text-xs text-gray-500">{$t('op.move_hint')}</p>
    <p class="mb-2 text-xs text-gray-500">{$t('keluarga.area')}: {kk.wilayah}</p>
    <form class="grid gap-3" onsubmit={submitPindah}>
      <div>
        <span class="label">{$t('keluarga.area_rt')}</span>
        <Select required options={rtSelect.filter((o) => o.value !== kk.wilayah_id)} placeholder={$t('keluarga.pick_rt')} bind:value={rtTujuan} />
      </div>
      <div>
        <label class="label" for="op-alamat">{$t('keluarga.address')}</label>
        <input id="op-alamat" class="input" bind:value={alamatBaru} />
      </div>
      <button class="btn-primary justify-self-start">{$t('op.apply')}</button>
    </form>
  </section>

  <section class="rounded border border-gray-200 p-4">
    <h4 class="mb-1 font-medium"><i class="fas fa-code-branch"></i> {$t('op.split')}</h4>
    <p class="mb-3 text-xs text-gray-500">{$t('op.split_hint')}</p>
    <form class="grid gap-3" onsubmit={submitPecah}>
      <div>
        <label class="label" for="op-nokk">{$t('op.new_no_kk')}</label>
        <input id="op-nokk" class="input" required inputmode="numeric" pattern={'[0-9]{16}'} maxlength="16" bind:value={noKKBaru} />
      </div>
      <div>
        <span class="label">{$t('op.split_wilayah')}</span>
        <Select options={rtSelect} placeholder="—" bind:value={rtBaru} />
      </div>
      {#if anggotaHidup.length}
        <table class="w-full text-sm">
          <thead class="text-left text-xs text-gray-500">
            <tr><th class="p-1">{$t('op.split_take')}</th><th class="p-1">{$t('penduduk.name')}</th><th class="p-1">{$t('op.split_head')}</th><th class="p-1">{$t('keluarga.relationship')}</th></tr>
          </thead>
          <tbody>
            {#each anggotaHidup as a (a.id)}
              <tr class="border-t">
                <td class="p-1"><input type="checkbox" bind:checked={ikut[a.id]} aria-label={a.nama} /></td>
                <td class="p-1">{a.nama}</td>
                <td class="p-1"><input type="radio" name="op-kepala-pecah" disabled={!ikut[a.id]} checked={kepalaPecah === a.id} onchange={() => (kepalaPecah = a.id)} aria-label={$t('op.split_head')} /></td>
                <td class="p-1">
                  {#if ikut[a.id] && kepalaPecah !== a.id}
                    <div class="w-40"><Select options={shdkOptions} value={hubDi(a.id)} onchange={(v) => (hubPecah[a.id] = Number(v))} /></div>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
      <button class="btn-primary justify-self-start" disabled={!terpilih.length}>{$t('op.apply')}</button>
    </form>
  </section>

  <section class="rounded border border-gray-200 p-4">
    <h4 class="mb-1 font-medium"><i class="fas fa-object-group"></i> {$t('op.merge')}</h4>
    <p class="mb-3 text-xs text-gray-500">{$t('op.merge_hint')}</p>
    <form class="grid gap-3" onsubmit={submitGabung}>
      <div>
        <span class="label">{$t('op.target_kk')}</span>
        <KeluargaPicker onpilih={(k) => (tujuan = k.id === kk.id ? null : k)} onhapus={() => (tujuan = null)} />
      </div>
      {#if tujuan}
        <span class="label">{$t('op.merge_roles')}</span>
        <table class="w-full text-sm">
          <tbody>
            {#each kk.anggota as a (a.id)}
              <tr class="border-t">
                <td class="p-1">{a.nama}{a.hubungan_keluarga === SHDK_KEPALA ? ` — ${$t('keluarga.head')}` : ''}</td>
                <td class="p-1"><div class="w-40"><Select options={shdkOptions} value={hubGb(a.id, a.hubungan_keluarga)} onchange={(v) => (hubGabung[a.id] = Number(v))} /></div></td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
      <button class="btn-primary justify-self-start" disabled={!tujuan}>{$t('op.apply')}</button>
    </form>
  </section>
</div>
