<script lang="ts">
  import { t } from '$lib/i18n';

  type V = string | number;
  interface Opt {
    value: V;
    label: string;
  }

  // Pengganti <select>: bisa diketik untuk menyaring pilihan (gaya select2: kolom cari di dalam dropdown).
  let {
    options,
    value = $bindable<V>(''),
    placeholder,
    id,
    required = false,
    disabled = false,
    class: cls = '',
    onchange,
    'aria-label': ariaLabel
  }: {
    options: Opt[];
    value?: V;
    placeholder?: string;
    id?: string;
    required?: boolean;
    disabled?: boolean;
    class?: string;
    onchange?: (v: V) => void;
    'aria-label'?: string;
  } = $props();

  let open = $state(false);
  let q = $state('');
  let hi = $state(0);
  let btn: HTMLButtonElement | undefined = $state();
  let search: HTMLInputElement | undefined = $state();

  const ph = $derived(placeholder ?? $t('select.choose'));
  const same = (a: V, b: V) => String(a) === String(b);
  const selected = $derived(value === '' ? undefined : options.find((o) => same(o.value, value)));
  const needle = $derived(q.trim().toLowerCase());
  const list = $derived(needle ? options.filter((o) => o.label.toLowerCase().includes(needle)) : options);
  // Baris pertama (kosongkan) hanya bila isian tidak wajib dan sedang tidak menyaring.
  const canClear = $derived(!required && !needle);
  const items = $derived<Opt[]>(canClear ? [{ value: '', label: ph }, ...list] : list);

  function choose(o: Opt) {
    value = o.value;
    onchange?.(o.value);
    close();
    btn?.focus();
  }
  function close() {
    open = false;
    q = '';
  }
  function openList() {
    if (disabled) return;
    open = true;
    q = '';
    hi = Math.max(
      0,
      items.findIndex((o) => selected && same(o.value, selected.value))
    );
    queueMicrotask(() => search?.focus());
  }
  function toggle() {
    if (open) close();
    else openList();
  }
  function onbtnkey(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      openList();
    }
  }
  function oninput(e: Event) {
    q = (e.currentTarget as HTMLInputElement).value;
    hi = 0;
  }
  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      hi = Math.min(hi + 1, items.length - 1);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      hi = Math.max(hi - 1, 0);
    } else if (e.key === 'Enter') {
      e.preventDefault(); // jangan kirim form
      if (items[hi]) choose(items[hi]);
    } else if (e.key === 'Escape') {
      e.preventDefault();
      close();
      btn?.focus();
    } else if (e.key === 'Tab') {
      close();
    }
  }
  function scrollInto(node: HTMLElement, active: boolean) {
    if (active) node.scrollIntoView({ block: 'nearest' });
    return { update: (a: boolean) => a && node.scrollIntoView({ block: 'nearest' }) };
  }
</script>

<div class="relative">
  <button
    bind:this={btn}
    {id}
    type="button"
    class="input pr-7 text-left {cls}"
    role="combobox"
    aria-haspopup="listbox"
    aria-expanded={open}
    aria-controls="{id ?? 'sel'}-list"
    aria-label={ariaLabel}
    {disabled}
    onclick={toggle}
    onkeydown={onbtnkey}
  >
    {#if selected}
      <span class="block truncate">{selected.label}</span>
    {:else}
      <span class="block truncate text-gray-400">{ph}</span>
    {/if}
  </button>
  <i class="fas fa-chevron-down pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 text-[10px] text-gray-400"></i>
  {#if required}
    <!-- pemicu validasi bawaan browser untuk isian wajib -->
    <input class="pointer-events-none absolute inset-0 -z-10 opacity-0" tabindex="-1" aria-hidden="true" required value={selected ? '1' : ''} oninvalid={() => btn?.focus()} />
  {/if}
  {#if open}
    <div class="absolute z-30 mt-1 min-w-full rounded border border-gray-200 bg-white text-sm shadow-lg">
      <div class="border-b border-gray-200 p-2">
        <input
          bind:this={search}
          class="input w-full"
          type="text"
          autocomplete="off"
          aria-label={$t('select.search')}
          placeholder={$t('select.search')}
          value={q}
          {oninput}
          {onkeydown}
          onblur={close}
        />
      </div>
      <ul id="{id ?? 'sel'}-list" class="max-h-56 overflow-auto py-1" role="listbox">
        {#each items as o, i (i)}
          <li role="option" aria-selected={selected ? same(o.value, selected.value) : false}>
            <button
              type="button"
              tabindex="-1"
              class="block w-full whitespace-nowrap px-3 py-1.5 text-left {i === hi ? 'bg-primary text-white' : 'hover:bg-gray-100'} {o.value === '' && i !== hi ? 'text-gray-400' : ''}"
              onmousedown={(e) => {
                e.preventDefault(); // pertahankan fokus agar blur tidak menutup sebelum klik
                choose(o);
              }}
              onmousemove={() => (hi = i)}
              use:scrollInto={i === hi}
            >
              {o.label}
            </button>
          </li>
        {:else}
          <li class="px-3 py-2 text-gray-500">{$t('select.no_match')}</li>
        {/each}
      </ul>
    </div>
  {/if}
</div>
