'use client';

import { useEffect, useRef } from 'react';
import type { Property } from '@/types';
import { formatEtb, formatEtbCompact } from '@/lib/format';

/**
 * Leaflet maps (OpenStreetMap tiles), loaded client-side only via dynamic
 * import so SSR/build never touch `window`. Price pins are divIcons, so no
 * marker image assets are needed. Pages using these components must import
 * 'leaflet/dist/leaflet.css' (global CSS is only allowed from app/ files).
 */

export const ADDIS_ABABA: [number, number] = [9.03, 38.74];

type Leaflet = typeof import('leaflet');
type LeafletMap = ReturnType<Leaflet['map']>;

function hasCoordinates(p: Property): p is Property & { latitude: number; longitude: number } {
  return typeof p.latitude === 'number' && typeof p.longitude === 'number';
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function pricePin(L: Leaflet, priceEtb: number) {
  return L.divIcon({
    className: 'delala-pin-wrapper',
    html: `<span class="delala-price-pin">${escapeHtml(formatEtbCompact(priceEtb))}</span>`,
    iconSize: undefined,
    iconAnchor: [0, 0],
  });
}

function dotPin(L: Leaflet) {
  return L.divIcon({
    className: 'delala-pin-wrapper',
    html: '<span class="delala-dot-pin"></span>',
    iconSize: [18, 18],
    iconAnchor: [9, 9],
  });
}

async function createMap(
  container: HTMLDivElement,
  options: { scrollWheelZoom?: boolean } = {},
): Promise<{ L: Leaflet; map: LeafletMap }> {
  const L = (await import('leaflet')).default;
  const map = L.map(container, {
    scrollWheelZoom: options.scrollWheelZoom ?? false,
    attributionControl: true,
  }).setView(ADDIS_ABABA, 12);
  L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution:
      '&copy; <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noreferrer">OpenStreetMap</a> contributors',
  }).addTo(map);
  return { L, map };
}

/** Browse map: price pins for the current filtered results. */
export function PropertiesMap({ properties }: { properties: Property[] }) {
  const containerRef = useRef<HTMLDivElement>(null);
  const withCoords = properties.filter(hasCoordinates);
  const withoutCount = properties.length - withCoords.length;
  // Rebuild markers when the visible set changes.
  const signature = withCoords.map((p) => `${p.id}:${p.latitude},${p.longitude}:${p.priceEtb}`).join('|');

  useEffect(() => {
    let map: LeafletMap | null = null;
    let cancelled = false;
    if (!containerRef.current) return;
    createMap(containerRef.current).then(({ L, map: created }) => {
      if (cancelled) {
        created.remove();
        return;
      }
      map = created;
      const bounds: [number, number][] = [];
      for (const p of withCoords) {
        const latlng: [number, number] = [p.latitude, p.longitude];
        bounds.push(latlng);
        const meta = [
          p.bedrooms > 0 ? `${p.bedrooms} bed` : null,
          p.areaSqm > 0 ? `${p.areaSqm} m²` : null,
          `${p.neighborhood}, ${p.city}`,
        ]
          .filter(Boolean)
          .join(' · ');
        L.marker(latlng, { icon: pricePin(L, p.priceEtb) })
          .addTo(created)
          .bindPopup(
            `<div class="delala-popup">
               <strong>${escapeHtml(p.title)}</strong>
               <span class="delala-popup-price">${escapeHtml(formatEtb(p.priceEtb))}</span>
               <span>${escapeHtml(meta)}</span>
               <a href="/properties/${encodeURIComponent(p.id)}">View property</a>
             </div>`,
          );
      }
      if (bounds.length === 1) created.setView(bounds[0], 14);
      else if (bounds.length > 1) created.fitBounds(bounds, { padding: [40, 40] });
    });
    return () => {
      cancelled = true;
      map?.remove();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [signature]);

  return (
    <div>
      <div
        ref={containerRef}
        className="h-[60vh] min-h-[380px] w-full overflow-hidden rounded-2xl border border-border/60 shadow-sm"
        role="application"
        aria-label="Map of property listings"
      />
      {withoutCount > 0 && (
        <p className="mt-2 text-sm text-muted-foreground">
          {withoutCount} listing{withoutCount === 1 ? '' : 's'} without a map location{' '}
          {withoutCount === 1 ? 'is' : 'are'} not shown — switch to list view to see{' '}
          {withoutCount === 1 ? 'it' : 'them'}.
        </p>
      )}
      {withCoords.length === 0 && (
        <p className="mt-2 text-sm text-muted-foreground">
          None of the current results have a map location yet.
        </p>
      )}
    </div>
  );
}

/** Detail mini-map: single pin. Render only when coordinates exist. */
export function PropertyMiniMap({ property }: { property: Property }) {
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let map: LeafletMap | null = null;
    let cancelled = false;
    if (!containerRef.current || !hasCoordinates(property)) return;
    createMap(containerRef.current).then(({ L, map: created }) => {
      if (cancelled) {
        created.remove();
        return;
      }
      map = created;
      const latlng: [number, number] = [property.latitude!, property.longitude!];
      created.setView(latlng, 15);
      L.marker(latlng, { icon: pricePin(L, property.priceEtb) }).addTo(created);
    });
    return () => {
      cancelled = true;
      map?.remove();
    };
  }, [property]);

  if (!hasCoordinates(property)) return null;
  return (
    <div
      ref={containerRef}
      className="h-72 w-full overflow-hidden rounded-2xl border border-border/60 shadow-sm"
      role="application"
      aria-label={`Map location of ${property.title}`}
    />
  );
}

export interface Coordinates {
  latitude: number;
  longitude: number;
}

/** Broker location picker: click to drop/move the pin. */
export function LocationPicker({
  value,
  onChange,
}: {
  value: Coordinates | null;
  onChange: (value: Coordinates) => void;
}) {
  const containerRef = useRef<HTMLDivElement>(null);
  const markerRef = useRef<ReturnType<Leaflet['marker']> | null>(null);
  const leafletRef = useRef<{ L: Leaflet; map: LeafletMap } | null>(null);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;
  const initialValue = useRef(value);

  useEffect(() => {
    let cancelled = false;
    if (!containerRef.current) return;
    createMap(containerRef.current).then(({ L, map }) => {
      if (cancelled) {
        map.remove();
        return;
      }
      leafletRef.current = { L, map };
      const start = initialValue.current;
      if (start) {
        map.setView([start.latitude, start.longitude], 15);
        markerRef.current = L.marker([start.latitude, start.longitude], {
          icon: dotPin(L),
          draggable: true,
        }).addTo(map);
        markerRef.current.on('dragend', () => {
          const pos = markerRef.current?.getLatLng();
          if (pos) onChangeRef.current({ latitude: pos.lat, longitude: pos.lng });
        });
      }
      map.on('click', (e: { latlng: { lat: number; lng: number } }) => {
        const coords = { latitude: e.latlng.lat, longitude: e.latlng.lng };
        if (markerRef.current) {
          markerRef.current.setLatLng([coords.latitude, coords.longitude]);
        } else {
          markerRef.current = L.marker([coords.latitude, coords.longitude], {
            icon: dotPin(L),
            draggable: true,
          }).addTo(map);
          markerRef.current.on('dragend', () => {
            const pos = markerRef.current?.getLatLng();
            if (pos) onChangeRef.current({ latitude: pos.lat, longitude: pos.lng });
          });
        }
        onChangeRef.current(coords);
      });
      // The picker lives inside a dialog; size settles after open.
      setTimeout(() => map.invalidateSize(), 150);
    });
    return () => {
      cancelled = true;
      leafletRef.current?.map.remove();
      leafletRef.current = null;
      markerRef.current = null;
    };
  }, []);

  // Reflect external changes (numeric fields, clear) on the pin.
  useEffect(() => {
    const ctx = leafletRef.current;
    if (!ctx) return;
    if (!value) {
      markerRef.current?.remove();
      markerRef.current = null;
      return;
    }
    if (markerRef.current) {
      markerRef.current.setLatLng([value.latitude, value.longitude]);
      // A location pick can jump cities — bring the pin back into view.
      const center = ctx.map.getCenter();
      if (Math.abs(center.lat - value.latitude) > 0.05 || Math.abs(center.lng - value.longitude) > 0.05) {
        ctx.map.setView([value.latitude, value.longitude], Math.max(ctx.map.getZoom(), 13));
      }
    } else {
      markerRef.current = ctx.L.marker([value.latitude, value.longitude], {
        icon: dotPin(ctx.L),
        draggable: true,
      }).addTo(ctx.map);
      markerRef.current.on('dragend', () => {
        const pos = markerRef.current?.getLatLng();
        if (pos) onChangeRef.current({ latitude: pos.lat, longitude: pos.lng });
      });
      ctx.map.setView([value.latitude, value.longitude], Math.max(ctx.map.getZoom(), 14));
    }
  }, [value]);

  return (
    <div
      ref={containerRef}
      className="h-56 w-full overflow-hidden rounded-xl border border-border/60"
      role="application"
      aria-label="Click the map to set the property location"
    />
  );
}
