<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import type * as Lf from 'leaflet';
  import 'leaflet/dist/leaflet.css';
  import iconUrl from 'leaflet/dist/images/marker-icon.png?url';
  import iconRetina from 'leaflet/dist/images/marker-icon-2x.png?url';
  import shadowUrl from 'leaflet/dist/images/marker-shadow.png?url';
  import { t } from '$lib/i18n';

  // Peta OpenStreetMap (Leaflet, gratis & sumber terbuka) untuk memilih / menampilkan koordinat.
  let {
    lat = $bindable<number | ''>(''),
    lng = $bindable<number | ''>(''),
    readonly = false
  }: { lat?: number | ''; lng?: number | ''; readonly?: boolean } = $props();

  // Pusat awal bila belum ada titik: Indonesia tengah.
  const DEFAULT: [number, number] = [-2.5, 118];
  let el: HTMLDivElement | undefined = $state();
  let L: typeof Lf | undefined;
  let map: Lf.Map | undefined;
  let marker: Lf.Marker | undefined;
  let locating = $state(false);

  const has = (a: number | '', b: number | '') => a !== '' && b !== '' && Number.isFinite(a) && Number.isFinite(b);
  const round = (n: number) => Math.round(n * 1e6) / 1e6;

  function setPoint(a: number, b: number, fly = false) {
    lat = round(a);
    lng = round(b);
    if (fly) map?.setView([a, b], Math.max(map.getZoom(), 16));
  }

  function draw() {
    if (!L || !map) return;
    if (has(lat, lng)) {
      const ll: [number, number] = [lat as number, lng as number];
      if (!marker) {
        marker = L.marker(ll, { draggable: !readonly }).addTo(map);
        marker.on('dragend', () => {
          const p = marker!.getLatLng();
          setPoint(p.lat, p.lng);
        });
      } else if (marker.getLatLng().lat !== ll[0] || marker.getLatLng().lng !== ll[1]) marker.setLatLng(ll);
    } else if (marker) {
      marker.remove();
      marker = undefined;
    }
  }

  onMount(async () => {
    if (!el) return;
    L = (await import('leaflet')).default;
    L.Icon.Default.mergeOptions({ iconUrl, iconRetinaUrl: iconRetina, shadowUrl });
    const start = has(lat, lng);
    map = L.map(el!, { scrollWheelZoom: !readonly }).setView(start ? [lat as number, lng as number] : DEFAULT, start ? 16 : 5);
    L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
    }).addTo(map);
    if (!readonly) map.on('click', (e: Lf.LeafletMouseEvent) => setPoint(e.latlng.lat, e.latlng.lng));
    draw();
    setTimeout(() => map?.invalidateSize(), 0); // kontainer bisa baru tampil (tab/kartu)
  });
  onDestroy(() => map?.remove());

  // Sinkron bila koordinat berubah dari luar (ketik manual / data dimuat).
  $effect(() => {
    lat;
    lng;
    draw();
    if (map && has(lat, lng) && !map.getBounds().contains([lat as number, lng as number])) map.setView([lat as number, lng as number], map.getZoom());
  });

  function locate() {
    if (!navigator.geolocation) return;
    locating = true;
    navigator.geolocation.getCurrentPosition(
      (p) => {
        setPoint(p.coords.latitude, p.coords.longitude, true);
        locating = false;
      },
      () => (locating = false),
      { enableHighAccuracy: true, timeout: 10000 }
    );
  }

  function typed(which: 'lat' | 'lng', v: string) {
    const n = v.trim() === '' ? '' : Number(v.replace(',', '.'));
    if (n !== '' && !Number.isFinite(n)) return;
    if (which === 'lat') lat = n === '' ? '' : Math.max(-90, Math.min(90, n));
    else lng = n === '' ? '' : Math.max(-180, Math.min(180, n));
  }
</script>

<div class="space-y-2">
  {#if !readonly}
    <div class="flex flex-wrap items-end gap-2">
      <div class="w-40">
        <label class="label" for="map-lat">{$t('map.lat')}</label>
        <input id="map-lat" class="input" inputmode="decimal" placeholder="-6.200000" value={lat} onchange={(e) => typed('lat', e.currentTarget.value)} />
      </div>
      <div class="w-40">
        <label class="label" for="map-lng">{$t('map.lng')}</label>
        <input id="map-lng" class="input" inputmode="decimal" placeholder="106.816666" value={lng} onchange={(e) => typed('lng', e.currentTarget.value)} />
      </div>
      <button type="button" class="btn-default" onclick={locate} disabled={locating}><i class="fas fa-location-crosshairs"></i> {$t('map.locate')}</button>
      {#if has(lat, lng)}
        <button type="button" class="btn-default text-red-600" onclick={() => ((lat = ''), (lng = ''))}><i class="fas fa-times"></i> {$t('map.clear')}</button>
      {/if}
    </div>
    <p class="text-xs text-gray-500">{$t('map.hint')}</p>
  {:else if has(lat, lng)}
    <p class="text-sm">{lat}, {lng}</p>
  {:else}
    <p class="text-sm text-gray-500">{$t('map.none')}</p>
  {/if}
  {#if !readonly || has(lat, lng)}
    <div bind:this={el} class="z-0 h-72 w-full rounded border border-gray-300"></div>
  {/if}
</div>
