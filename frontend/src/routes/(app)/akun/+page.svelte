<script lang="ts">
  import { goto } from '$app/navigation';
  import { changeOwnPassword } from '$features/pengguna/api';
  import { t, tr } from '$lib/i18n';

  let oldPw = $state('');
  let newPw = $state('');
  let error = $state('');
  let done = $state(false);

  async function simpan(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    try {
      await changeOwnPassword(oldPw, newPw);
      done = true;
      setTimeout(() => goto('/login'), 1500); // semua sesi dicabut: masuk kembali dengan password baru
    } catch (err) {
      error = err instanceof Error ? err.message : tr('error.generic');
    }
  }
</script>

<div class="card max-w-md">
  <div class="card-header"><h3 class="text-lg font-medium">{$t('akun.title')}</h3></div>
  <div class="card-body">
    {#if done}
      <div class="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-700">{$t('akun.changed')}</div>
    {:else}
      {#if error}<div class="alert-danger">{error}</div>{/if}
      <form class="space-y-3" onsubmit={simpan}>
        <div><label class="label" for="o">{$t('akun.old_password')}</label><input id="o" type="password" class="input" autocomplete="current-password" bind:value={oldPw} required /></div>
        <div><label class="label" for="n">{$t('akun.new_password')}</label><input id="n" type="password" class="input" minlength="8" autocomplete="new-password" bind:value={newPw} required /></div>
        <button class="btn-success">{$t('akun.change')}</button>
      </form>
    {/if}
  </div>
</div>
