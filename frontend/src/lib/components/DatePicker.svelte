<script lang="ts">
  import { untrack } from 'svelte';
  import { t } from '$lib/i18n';
  import { fmtTanggal, today } from '$lib/utils/date';
  import CalendarPopup from './CalendarPopup.svelte';

  // Isian tanggal berformat dd-mm-yyyy dengan kalender pop-up. Nilai terikat berupa 'YYYY-MM-DD' ('' bila kosong/belum valid).
  let {
    value = $bindable(''),
    id,
    required = false,
    min = '',
    max = '',
    class: cls = '',
    'aria-label': ariaLabel
  }: { value?: string; id?: string; required?: boolean; min?: string; max?: string; class?: string; 'aria-label'?: string } = $props();

  function mask(raw: string): string {
    const d = raw.replace(/\D/g, '').slice(0, 8);
    return d.length > 4 ? `${d.slice(0, 2)}-${d.slice(2, 4)}-${d.slice(4)}` : d.length > 2 ? `${d.slice(0, 2)}-${d.slice(2)}` : d;
  }

  /** null = belum lengkap / tidak valid / di luar batas. */
  function parse(s: string): string | null {
    const m = /^(\d{2})-(\d{2})-(\d{4})$/.exec(s);
    if (!m) return null;
    const [dd, mm, yy] = [Number(m[1]), Number(m[2]), Number(m[3])];
    const dt = new Date(yy, mm - 1, dd);
    if (yy < 1800 || dt.getFullYear() !== yy || dt.getMonth() !== mm - 1 || dt.getDate() !== dd) return null;
    const iso = `${m[3]}-${m[2]}-${m[1]}`;
    if ((min && iso < min) || (max && iso > max)) return null;
    return iso;
  }

  let txt = $state(fmtTanggal(value));
  let open = $state(false);
  let el: HTMLInputElement | undefined = $state();

  // Sinkron bila nilai berubah dari luar; ketikan yang belum lengkap dibiarkan.
  $effect(() => {
    const v = value;
    if ((parse(untrack(() => txt)) ?? '') !== v) txt = fmtTanggal(v);
  });

  const invalid = $derived(txt !== '' && parse(txt) === null);
  $effect(() => el?.setCustomValidity(invalid ? $t('date.invalid') : ''));

  function oninput(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    txt = mask(input.value);
    input.value = txt;
    value = parse(txt) ?? '';
  }

  function pick(iso: string) {
    value = iso;
    txt = fmtTanggal(iso);
    open = false;
    el?.focus();
  }
</script>

<div class="relative {cls}" data-calendar>
  <input
    bind:this={el}
    {id}
    class="input pr-9 {invalid ? '!border-red-400' : ''}"
    inputmode="numeric"
    autocomplete="off"
    placeholder="dd-mm-yyyy"
    maxlength="10"
    aria-label={ariaLabel}
    {required}
    value={txt}
    {oninput}
    onkeydown={(e) => { if (e.key === 'ArrowDown') open = true; }}
  />
  <button type="button" tabindex="-1" class="absolute inset-y-0 right-0 px-2.5 text-gray-500 hover:text-primary" aria-label={$t('date.pick')} onclick={() => (open = !open)}>
    <i class="fas fa-calendar-alt"></i>
  </button>
  {#if open}
    <CalendarPopup {value} {min} max={max} onpick={pick} onclose={() => (open = false)} />
  {/if}
</div>
