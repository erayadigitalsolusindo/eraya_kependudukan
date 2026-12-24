<script lang="ts">
  import { onMount } from 'svelte';
  import {
    createGrup, createUser, deleteGrup, listGrup, listModul, listUsers, resetPassword, updateGrup, updateUser
  } from '$features/pengguna/api';
  import { LEVELS, type Grup, type GrupForm, type ModulInfo, type UserForm, type UserRow } from '$features/pengguna/types';
  import Pagination from '$lib/components/Pagination.svelte';
  import Select from '$lib/components/Select.svelte';
  import { t, tr, type MessageKey } from '$lib/i18n';

  type Tab = 'users' | 'groups';
  const msg = (e: unknown) => (e instanceof Error ? e.message : tr('error.generic'));
  const lv = (l: number): MessageKey => `level.${l}` as MessageKey;
  const mod = (slug: string): MessageKey => `menu.${slug}` as MessageKey;
  const fmt = (s: string | null) => (s ? new Date(s).toLocaleString() : null);

  let tab = $state<Tab>('users');
  let error = $state('');
  let info = $state('');

  // ---- pengguna
  let users = $state<UserRow[]>([]);
  let total = $state(0);
  let size = $state(20);
  let pageNo = $state(1);
  let cari = $state('');
  let grups = $state<Grup[]>([]);
  let moduls = $state<ModulInfo[]>([]);
  let uf = $state<UserForm | null>(null);
  let pwUser = $state<UserRow | null>(null);
  let newPw = $state('');

  // ---- grup
  let gf = $state<GrupForm | null>(null);
  let gReadonly = $state(false);

  async function muatUsers() {
    const r = await listUsers({ page: pageNo, cari });
    users = r.data;
    total = r.total;
    size = r.size;
  }
  async function muatGrup() {
    grups = await listGrup();
  }
  onMount(async () => {
    try {
      [moduls] = await Promise.all([listModul(), muatGrup(), muatUsers()]);
    } catch (e) {
      error = msg(e);
    }
  });

  async function run(fn: () => Promise<unknown>, done?: () => void) {
    error = '';
    info = '';
    try {
      await fn();
      done?.();
    } catch (e) {
      error = msg(e);
    }
  }

  // ---- aksi pengguna
  const newUser = (): UserForm => ({ username: '', nama: '', email: '', password: '', grup_id: '', aktif: true });
  const editUser = (u: UserRow): UserForm => ({ id: u.id, username: u.username, nama: u.nama, email: u.email, password: '', grup_id: u.grup_id, aktif: u.aktif });

  const saveUser = (e: SubmitEvent) => {
    e.preventDefault();
    if (!uf || uf.grup_id === '') return;
    const f = uf;
    const grup_id = Number(f.grup_id);
    run(async () => {
      if (f.id) await updateUser(f.id, { nama: f.nama, email: f.email, grup_id, aktif: f.aktif });
      else await createUser({ username: f.username, nama: f.nama, email: f.email, password: f.password, grup_id });
      await Promise.all([muatUsers(), muatGrup()]);
    }, () => {
      uf = null;
      info = tr('pengguna.saved');
    });
  };

  const toggleAktif = (u: UserRow) =>
    run(async () => {
      await updateUser(u.id, { nama: u.nama, email: u.email, grup_id: u.grup_id, aktif: !u.aktif });
      await muatUsers();
    });

  const doReset = (e: SubmitEvent) => {
    e.preventDefault();
    if (!pwUser) return;
    const id = pwUser.id;
    run(() => resetPassword(id, newPw), () => {
      pwUser = null;
      newPw = '';
      info = tr('pengguna.password_reset');
    });
  };

  // ---- aksi grup
  function openGrup(g: Grup | null) {
    error = '';
    gReadonly = !!g?.sistem;
    gf = g ? { id: g.id, nama: g.nama, akses: { ...g.akses } } : { nama: '', akses: {} };
  }
  const saveGrup = (e: SubmitEvent) => {
    e.preventDefault();
    if (!gf) return;
    const f = gf;
    run(async () => {
      if (f.id) await updateGrup(f.id, { nama: f.nama, akses: f.akses });
      else await createGrup({ nama: f.nama, akses: f.akses });
      await muatGrup();
    }, () => {
      gf = null;
      info = tr('pengguna.saved');
    });
  };
  const removeGrup = (g: Grup) =>
    confirm(tr('group.confirm_delete', { name: g.nama })) &&
    run(async () => {
      await deleteGrup(g.id);
      await muatGrup();
    });

  const grupOptions = $derived(grups.map((g) => ({ value: g.id, label: g.nama + (g.sistem ? '' : ' •') })));
</script>

<div class="card">
  <div class="card-header">
    <h3 class="text-lg font-medium">{$t('pengguna.title')}</h3>
    <div class="ml-auto flex gap-1">
      <button class="btn-default {tab === 'users' ? '!bg-primary !text-white' : ''}" onclick={() => (tab = 'users')}><i class="fas fa-users"></i> {$t('pengguna.tab_users')}</button>
      <button class="btn-default {tab === 'groups' ? '!bg-primary !text-white' : ''}" onclick={() => (tab = 'groups')}><i class="fas fa-user-shield"></i> {$t('pengguna.tab_groups')}</button>
    </div>
  </div>

  <div class="card-body">
    {#if error}<div class="alert-danger">{error}</div>{/if}
    {#if info}<div class="mb-3 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-700">{info}</div>{/if}

    {#if tab === 'users'}
      <div class="mb-3 flex flex-wrap gap-2">
        <form class="flex gap-2" onsubmit={(e) => { e.preventDefault(); pageNo = 1; muatUsers(); }}>
          <input class="input !w-64" placeholder={$t('pengguna.search_ph')} bind:value={cari} />
          <button class="btn-default">{$t('common.search')}</button>
        </form>
        <button class="btn-primary ml-auto" onclick={() => { error = ''; uf = newUser(); }}><i class="fas fa-plus"></i> {$t('pengguna.add')}</button>
      </div>

      {#if uf}
        <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={saveUser}>
          <h4 class="mb-3 font-medium">{uf.id ? $t('pengguna.edit') : $t('pengguna.add')}</h4>
          <div class="grid gap-3 md:grid-cols-3">
            <div>
              <label class="label" for="u-user">{$t('pengguna.username')}</label>
              <input id="u-user" class="input" pattern={'[a-z0-9._-]{3,50}'} bind:value={uf.username} disabled={!!uf.id} required />
            </div>
            <div><label class="label" for="u-nama">{$t('pengguna.name')}</label><input id="u-nama" class="input" maxlength="50" bind:value={uf.nama} required /></div>
            <div><label class="label" for="u-mail">{$t('pengguna.email')}</label><input id="u-mail" type="email" class="input" bind:value={uf.email} /></div>
            <div>
              <label class="label" for="u-grup">{$t('pengguna.group')}</label>
              <Select id="u-grup" required options={grupOptions} placeholder={$t('pengguna.pick_group')} bind:value={uf.grup_id} />
            </div>
            {#if !uf.id}
              <div><label class="label" for="u-pass">{$t('pengguna.password')}</label><input id="u-pass" type="password" class="input" minlength="8" autocomplete="new-password" bind:value={uf.password} required /></div>
            {:else}
              <label class="mt-6 flex items-center gap-2 text-sm"><input type="checkbox" bind:checked={uf.aktif} /> {$t('pengguna.active')}</label>
            {/if}
          </div>
          <div class="mt-4 flex gap-2">
            <button class="btn-success">{$t('common.save')}</button>
            <button type="button" class="btn-default" onclick={() => (uf = null)}>{$t('common.cancel')}</button>
          </div>
        </form>
      {/if}

      {#if pwUser}
        <form class="mb-4 flex flex-wrap items-end gap-3 rounded border border-yellow-200 bg-yellow-50 p-4" onsubmit={doReset}>
          <div>
            <label class="label" for="r-pass">{$t('pengguna.reset_for', { name: pwUser.nama })}</label>
            <input id="r-pass" type="password" class="input" minlength="8" autocomplete="new-password" placeholder={$t('pengguna.new_password')} bind:value={newPw} required />
          </div>
          <button class="btn-success">{$t('common.save')}</button>
          <button type="button" class="btn-default" onclick={() => { pwUser = null; newPw = ''; }}>{$t('common.cancel')}</button>
          <p class="w-full text-xs text-gray-600">{$t('pengguna.reset_note')}</p>
        </form>
      {/if}

      <div class="overflow-x-auto">
        <table class="w-full border border-gray-200 text-sm">
          <thead class="bg-gray-50 text-left">
            <tr>
              <th class="border-b p-2">{$t('pengguna.username')}</th><th class="border-b p-2">{$t('pengguna.name')}</th><th class="border-b p-2">{$t('pengguna.group')}</th>
              <th class="border-b p-2">{$t('pengguna.status')}</th><th class="border-b p-2">{$t('pengguna.last_login')}</th><th class="border-b p-2"></th>
            </tr>
          </thead>
          <tbody>
            {#each users as u (u.id)}
              <tr class="hover:bg-gray-50">
                <td class="border-b p-2">{u.username}</td>
                <td class="border-b p-2">{u.nama}<div class="text-xs text-gray-500">{u.email}</div></td>
                <td class="border-b p-2">{u.grup}</td>
                <td class="border-b p-2"><span class="rounded px-2 py-0.5 text-xs {u.aktif ? 'bg-green-100 text-green-800' : 'bg-gray-200 text-gray-700'}">{u.aktif ? $t('pengguna.active') : $t('pengguna.inactive')}</span></td>
                <td class="border-b p-2 text-gray-600">{fmt(u.last_login) ?? $t('pengguna.never')}</td>
                <td class="whitespace-nowrap border-b p-2 text-right">
                  <button class="btn-default !py-0.5" onclick={() => { error = ''; uf = editUser(u); }} aria-label={$t('common.edit')}><i class="fas fa-pen"></i></button>
                  <button class="btn-default !py-0.5" onclick={() => { error = ''; pwUser = u; }} aria-label={$t('pengguna.reset_password')} title={$t('pengguna.reset_password')}><i class="fas fa-key"></i></button>
                  <button class="btn-default !py-0.5" onclick={() => toggleAktif(u)}>{u.aktif ? $t('desa.deactivate') : $t('desa.activate')}</button>
                </td>
              </tr>
            {:else}
              <tr><td colspan="6" class="p-4 text-center text-gray-500">{$t('common.no_data')}</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else}
      <div class="mb-3 flex">
        <button class="btn-primary ml-auto" onclick={() => openGrup(null)}><i class="fas fa-plus"></i> {$t('group.add')}</button>
      </div>

      {#if gf}
        <form class="mb-4 rounded border border-gray-200 bg-gray-50 p-4" onsubmit={saveGrup}>
          <div class="mb-3 max-w-sm">
            <label class="label" for="g-nama">{$t('group.name')}</label>
            <input id="g-nama" class="input" maxlength="50" bind:value={gf.nama} disabled={gReadonly} required />
          </div>
          {#if gReadonly}<p class="mb-2 text-xs text-gray-600">{$t('group.readonly_note')}</p>{/if}
          <table class="w-full max-w-2xl border border-gray-200 bg-white text-sm">
            <thead class="bg-gray-50 text-left"><tr><th class="border-b p-2">{$t('group.module')}</th><th class="border-b p-2">{$t('group.permissions')}</th></tr></thead>
            <tbody>
              {#each moduls as m (m.slug)}
                <tr>
                  <td class="border-b p-2"><i class="fas {m.ikon} mr-2 w-4 text-center text-gray-400"></i>{$t(mod(m.slug))}</td>
                  <td class="border-b p-2">
                    <div class="flex gap-3">
                      {#each LEVELS as l}
                        <label class="flex items-center gap-1">
                          <input type="radio" name="lv-{m.slug}" checked={(gf.akses[m.slug] ?? 0) === l} disabled={gReadonly} onchange={() => { if (gf) gf.akses[m.slug] = l; }} />
                          {$t(lv(l))}
                        </label>
                      {/each}
                    </div>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
          <div class="mt-4 flex gap-2">
            {#if !gReadonly}<button class="btn-success">{$t('common.save')}</button>{/if}
            <button type="button" class="btn-default" onclick={() => (gf = null)}>{$t(gReadonly ? 'common.back' : 'common.cancel')}</button>
          </div>
        </form>
      {/if}

      <div class="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
        {#each grups as g (g.id)}
          <div class="rounded border border-gray-200 p-3">
            <div class="flex items-center gap-2">
              <b>{g.nama}</b>
              <span class="rounded px-1.5 text-xs {g.sistem ? 'bg-gray-200 text-gray-700' : 'bg-blue-100 text-blue-800'}">{g.sistem ? $t('group.system') : $t('group.custom')}</span>
              <span class="ml-auto text-xs text-gray-500">{$t('group.users', { n: g.jumlah_pengguna })}</span>
            </div>
            <ul class="mt-2 space-y-0.5 text-xs text-gray-600">
              {#each Object.entries(g.akses) as [slug, l]}<li>{$t(mod(slug))}: <b>{$t(lv(l))}</b></li>{/each}
            </ul>
            <div class="mt-3 flex gap-2">
              <button class="btn-default !py-0.5" onclick={() => openGrup(g)}><i class="fas {g.sistem ? 'fa-eye' : 'fa-pen'}"></i> {g.sistem ? $t('common.detail') : $t('common.edit')}</button>
              {#if !g.sistem}<button class="btn-default !py-0.5 text-red-600" onclick={() => removeGrup(g)} aria-label={$t('common.delete')}><i class="fas fa-trash"></i></button>{/if}
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>
  {#if tab === 'users'}
    <Pagination page={pageNo} {total} {size} onchange={(p) => { pageNo = p; muatUsers(); }} />
  {/if}
</div>
