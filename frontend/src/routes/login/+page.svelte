<script lang="ts">
  import { goto } from '$app/navigation';
  import { login } from '$lib/api/client';
  import { t } from '$lib/i18n';
  import LangSwitch from '$lib/components/LangSwitch.svelte';

  let username = $state('');
  let password = $state('');
  let error = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await login(username, password);
      goto('/');
    } catch (err) {
      error = err instanceof Error ? err.message : $t('error.generic');
    } finally {
      busy = false;
    }
  }
</script>

<div class="flex min-h-screen flex-col items-center justify-center px-4">
  <div class="card w-full max-w-sm border-t-4 border-t-primary">
    <div class="border-b border-gray-200 py-4 text-center text-3xl"><b>Era</b>Kependudukan</div>
    <div class="card-body">
      <p class="mb-4 text-center text-gray-600">{$t('login.subtitle')}</p>
      {#if error}<div class="alert-danger">{error}</div>{/if}
      <form onsubmit={submit} class="space-y-3">
        <div class="relative">
          <input class="input pr-9" placeholder={$t('login.username')} bind:value={username} required />
          <i class="fas fa-user absolute right-3 top-2.5 text-gray-400"></i>
        </div>
        <div class="relative">
          <input class="input pr-9" type="password" placeholder={$t('login.password')} bind:value={password} required />
          <i class="fas fa-lock absolute right-3 top-2.5 text-gray-400"></i>
        </div>
        <button class="btn-primary w-full justify-center" disabled={busy}>{busy ? $t('common.processing') : $t('login.submit')}</button>
      </form>
    </div>
  </div>
  <div class="mt-4"><LangSwitch /></div>
</div>
