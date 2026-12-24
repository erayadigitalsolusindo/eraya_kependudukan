<script lang="ts">
  import { untrack } from 'svelte';
  import { t } from '$lib/i18n';
  import { today } from '$lib/utils/date';
  import CalendarPopup from './CalendarPopup.svelte';

  // Isian tanggal-jam berformat dd-mm-yyyy hh:ii. Disimpan sebagai date 'YYYY-MM-DD' dan time 'HH:MM' (jam opsional).
  let {
    date = $bindable(''),
    time = $bindable(''),
    id,
    required = false,
    noFuture = true
  }: { date?: string; time?: string; id?: string; required?: boolean; noFuture?: boolean } = $props();

  const show = (d: string, tm: string) => {
    const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(d);
    return m ? `${m[3]}-${m[2]}-${m[1]}${tm ? ' ' + tm.slice(0, 5) : ''}` : '';
  };

  /** Sisipkan pemisah otomatis: 12-03-2000 08:30 */
  function mask(raw: string): string {
    const d = raw.replace(/\D/g, '').slice(0, 12);
    let out = '';
    for (let i = 0; i < d.length; i++) {
      if (i === 2 || i === 4) out += '-';
      else if (i === 8) out += ' ';
      else if (i === 10) out += ':';
      out += d[i];
    }
    return out;
  }

  /** null = belum lengkap / tidak valid. */
  function parse(s: string): { d: string; t: string } | null {
    const m = /^(\d{2})-(\d{2})-(\d{4})(?: (\d{2}):(\d{2}))?$/.exec(s);
    if (!m) return null;
    const [dd, mm, yy] = [Number(m[1]), Number(m[2]), Number(m[3])];
    const dt = new Date(yy, mm - 1, dd);
    if (yy < 1800 || dt.getFullYear() !== yy || dt.getMonth() !== mm - 1 || dt.getDate() !== dd) return null;
    if (m[4] !== undefined && (Number(m[4]) > 23 || Number(m[5]) > 59)) return null;
    const iso = `${m[3]}-${m[2]}-${m[1]}`;
    if (noFuture && iso > today()) return null;
    return { d: iso, t: m[4] !== undefined ? `${m[4]}:${m[5]}` : '' };
  }

  let txt = $state(show(date, time));
  let el: HTMLInputElement | undefined = $state();
  let open = $state(false);

  // Sinkron bila nilai berubah dari luar (mis. data dimuat); ketikan yang belum lengkap dibiarkan.
  $effect(() => {
    const f = show(date, time);
    const cur = parse(untrack(() => txt));
    if ((cur?.d ?? '') !== date || (cur?.t ?? '') !== time) txt = f;
  });

  const invalid = $derived(txt !== '' && parse(txt) === null);
  $effect(() => el?.setCustomValidity(invalid ? $t('penduduk.dt_invalid') : ''));

  function oninput(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    txt = mask(input.value);
    input.value = txt;
    const p = parse(txt);
    date = p?.d ?? '';
    time = p?.t ?? '';
  }
</script>

<div class="relative" data-calendar>
  <input
    bind:this={el}
    {id}
    class="input pr-9 {invalid ? '!border-red-400' : ''}"
    inputmode="numeric"
    autocomplete="off"
    placeholder="dd-mm-yyyy hh:ii"
    maxlength="16"
    {required}
    value={txt}
    {oninput}
    onkeydown={(e) => { if (e.key === 'ArrowDown') open = true; }}
  />
  <button type="button" tabindex="-1" class="absolute inset-y-0 right-0 px-2.5 text-gray-500 hover:text-primary" aria-label={$t('date.pick')} onclick={() => (open = !open)}>
    <i class="fas fa-calendar-alt"></i>
  </button>
  {#if open}
    <CalendarPopup
      value={date}
      {time}
      showTime
      max={noFuture ? today() : ''}
      onpick={(iso) => {
        date = iso;
        if (!iso) {
          time = '';
          open = false;
        }
      }}
      ontime={(v) => {
        time = v;
        if (!date) date = today();
      }}
      onclose={() => (open = false)}
    />
  {/if}
</div>
