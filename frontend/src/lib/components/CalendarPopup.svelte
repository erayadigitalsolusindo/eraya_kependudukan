<script lang="ts">
  import { locale, t } from '$lib/i18n';
  import { today } from '$lib/utils/date';

  // Kalender pop-up. `value` 'YYYY-MM-DD' (atau ''); `onpick` dipanggil dengan tanggal terpilih ('' = hapus).
  let {
    value = '',
    min = '',
    max = '',
    time = '',
    showTime = false,
    onpick,
    ontime,
    onclose
  }: {
    value?: string;
    min?: string;
    max?: string;
    /** Jam 'HH:MM' ('' = belum diisi); hanya dipakai bila showTime. */
    time?: string;
    showTime?: boolean;
    onpick: (iso: string) => void;
    ontime?: (t: string) => void;
    onclose: () => void;
  } = $props();

  const hh = $derived(time.slice(0, 2));
  const mi = $derived(time.slice(3, 5));
  const setTime = (h: string, m: string) => ontime?.(h === '' && m === '' ? '' : `${h || '00'}:${m || '00'}`);
  const nums = (n: number) => Array.from({ length: n }, (_, i) => pad(i));

  const pad = (n: number) => String(n).padStart(2, '0');
  const iso = (y: number, m: number, d: number) => `${y}-${pad(m + 1)}-${pad(d)}`;

  const seed = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value) ?? /^(\d{4})-(\d{2})-(\d{2})$/.exec(today())!;
  let year = $state(Number(seed[1]));
  let month = $state(Number(seed[2]) - 1);

  const monthNames = $derived(Array.from({ length: 12 }, (_, i) => new Intl.DateTimeFormat($locale, { month: 'long' }).format(new Date(2000, i, 1))));
  // Senin sebagai hari pertama; 5 Jan 2004 = Senin.
  const dayNames = $derived(Array.from({ length: 7 }, (_, i) => new Intl.DateTimeFormat($locale, { weekday: 'short' }).format(new Date(2004, 0, 5 + i))));

  const thisYear = new Date().getFullYear();
  const yMin = $derived(min ? Number(min.slice(0, 4)) : 1900);
  const yMax = $derived(max ? Number(max.slice(0, 4)) : thisYear + 20);
  const years = $derived(Array.from({ length: Math.max(yMax - yMin + 1, 1) }, (_, i) => yMax - i));

  const cells = $derived.by(() => {
    const lead = (new Date(year, month, 1).getDay() + 6) % 7;
    const days = new Date(year, month + 1, 0).getDate();
    return [...Array(lead).fill(0), ...Array.from({ length: days }, (_, i) => i + 1)] as number[];
  });

  const disabled = (d: number) => {
    const s = iso(year, month, d);
    return (!!min && s < min) || (!!max && s > max);
  };

  function shift(delta: number) {
    const d = new Date(year, month + delta, 1);
    year = d.getFullYear();
    month = d.getMonth();
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.stopPropagation();
      onclose();
    }
  }
</script>

<svelte:window onmousedown={(e) => { if (!(e.target as HTMLElement).closest('[data-calendar]')) onclose(); }} />

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div data-calendar role="dialog" aria-label={$t('date.pick')} tabindex="-1" {onkeydown}
  class="absolute left-0 top-full z-50 mt-1 w-72 rounded-lg border border-gray-200 bg-white p-3 shadow-lg">
  <div class="mb-2 flex items-center gap-1">
    <button type="button" class="btn-default !px-2 !py-1" onclick={() => shift(-1)} aria-label={$t('date.prev')}><i class="fas fa-chevron-left"></i></button>
    <select class="input !py-1" bind:value={month} aria-label={$t('date.month')}>
      {#each monthNames as m, i (i)}<option value={i}>{m}</option>{/each}
    </select>
    <select class="input !w-24 !py-1" bind:value={year} aria-label={$t('date.year')}>
      {#each years as y (y)}<option value={y}>{y}</option>{/each}
    </select>
    <button type="button" class="btn-default !px-2 !py-1" onclick={() => shift(1)} aria-label={$t('date.next')}><i class="fas fa-chevron-right"></i></button>
  </div>
  <div class="grid grid-cols-7 gap-0.5 text-center text-xs">
    {#each dayNames as d (d)}<div class="py-1 font-medium text-gray-500">{d}</div>{/each}
    {#each cells as d, i (i)}
      {#if d === 0}
        <div></div>
      {:else}
        {@const s = iso(year, month, d)}
        <button type="button" disabled={disabled(d)} onclick={() => onpick(s)}
          class="rounded py-1.5 text-sm disabled:cursor-not-allowed disabled:text-gray-300
            {s === value ? 'bg-primary font-semibold text-white' : s === today() ? 'border border-primary text-primary hover:bg-gray-100' : 'hover:bg-gray-100'}">{d}</button>
      {/if}
    {/each}
  </div>
  {#if showTime}
    <div class="mt-2 flex items-center gap-2 border-t border-gray-100 pt-2 text-sm">
      <i class="far fa-clock text-gray-500"></i>
      <span class="text-gray-600">{$t('date.time')}</span>
      <select class="input !w-16 !py-1" value={hh} onchange={(e) => setTime(e.currentTarget.value, mi)} aria-label={$t('date.hour')}>
        <option value="">--</option>{#each nums(24) as n (n)}<option value={n}>{n}</option>{/each}
      </select>
      :
      <select class="input !w-16 !py-1" value={mi} onchange={(e) => setTime(hh, e.currentTarget.value)} aria-label={$t('date.minute')}>
        <option value="">--</option>{#each nums(60) as n (n)}<option value={n}>{n}</option>{/each}
      </select>
      <button type="button" class="btn-primary ml-auto !py-1" onclick={onclose}>OK</button>
    </div>
  {/if}
  <div class="mt-2 flex justify-between border-t border-gray-100 pt-2 text-sm">
    <button type="button" class="text-gray-500 hover:underline" onclick={() => onpick('')}>{$t('date.clear')}</button>
    <button type="button" class="text-primary hover:underline disabled:opacity-40" disabled={disabled(Number(today().slice(8)))} onclick={() => onpick(today())}>{$t('date.today')}</button>
  </div>
</div>
