<script lang="ts">
  import { id as kamus } from '$lib/i18n/id';
  import { t, type MessageKey } from '$lib/i18n';
  import type { AuditData } from '../types';

  let { data }: { data: AuditData | null } = $props();

  const label = (k: string) => (`penduduk.f.${k}` in kamus ? $t(`penduduk.f.${k}` as MessageKey) : k);
  const nilai = (v: unknown) => (v === null || v === undefined || v === '' ? '–' : typeof v === 'object' ? JSON.stringify(v) : String(v));
  const TEKNIS = new Set(['id', 'desa_id', 'created_at', 'updated_at', 'created_by', 'kepala_penduduk_id', 'log']);
  const lama = $derived(data?.lama ?? null);
  const baru = $derived(data?.baru ?? {});
</script>

{#if lama}
  <ul class="space-y-0.5">
    {#each Object.keys(lama) as k (k)}
      <li><span class="text-gray-500">{label(k)}:</span> <span class="text-red-700 line-through">{nilai(lama[k])}</span> → <span class="text-green-700">{nilai(baru[k])}</span></li>
    {/each}
  </ul>
{:else if data && Object.keys(data).length}
  <!-- catatan lama / aksi tanpa lama-baru: tampilkan ringkas -->
  <span class="text-gray-500">{Object.entries(data).filter(([k, v]) => !TEKNIS.has(k) && typeof v !== 'object').map(([k, v]) => `${k}: ${nilai(v)}`).slice(0, 6).join(' · ')}</span>
{/if}
