'use client';

import 'leaflet/dist/leaflet.css';

import { Suspense, useEffect, useMemo, useRef, useState, useCallback } from 'react';
import { useSearchParams } from 'next/navigation';
import { Search, SlidersHorizontal, X, Building2, LayoutGrid, Map as MapIcon } from 'lucide-react';
import { propertiesApi } from '@/lib/api';
import { ALL_LOCATIONS } from '@/lib/locations';
import { LocationCombobox } from '@/components/location/location-combobox';
import { PriceInput } from '@/components/ui/price-input';
import type { Property, PropertyFilters, PropertyType } from '@/types';
import { PropertyCard } from '@/components/property/property-card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { Skeleton } from '@/components/ui/skeleton';
import { propertyTypeLabel } from '@/lib/format';
import { PropertiesMap } from '@/components/map/property-map';

const CATEGORIES = [
  { value: 'ALL', label: 'All' },
  { value: 'HOUSE', label: 'Houses' },
  { value: 'APARTMENT', label: 'Apartments' },
  { value: 'VILLA', label: 'Villas' },
  { value: 'CONDOMINIUM', label: 'Condominiums' },
  { value: 'LAND', label: 'Land' },
] as const;

const PAGE_SIZE = 6;

function BrowseInner() {
  const searchParams = useSearchParams();
  const [filters, setFilters] = useState<PropertyFilters>({
    q: searchParams.get('q') ?? '',
    propertyType: (searchParams.get('propertyType') as PropertyType) ?? 'ALL',
    neighborhood: searchParams.get('neighborhood') ?? '',
    city: searchParams.get('city') ?? '',
    sort: 'newest',
    status: 'ALL',
  });
  const [items, setItems] = useState<Property[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [view, setView] = useState<'list' | 'map'>('list');
  const [mapItems, setMapItems] = useState<Property[]>([]);
  const [mapLoading, setMapLoading] = useState(false);
  const sentinelRef = useRef<HTMLDivElement>(null);

  const loadPage = useCallback(
    async (page: number, replace: boolean) => {
      const data = await propertiesApi.list(filters, page, PAGE_SIZE).catch((e) => {
        setError(e instanceof Error ? e.message : 'Could not load properties');
        return { items: [], total: 0, page, pageSize: PAGE_SIZE };
      });
      setError((prev) => (data.items.length || data.total ? null : prev));
      setTotal(data.total);
      setItems((prev) => (replace ? data.items : [...prev, ...data.items]));
    },
    [filters],
  );

  useEffect(() => {
    setLoading(true);
    setPage(1);
    loadPage(1, true).finally(() => setLoading(false));
  }, [loadPage]);

  useEffect(() => {
    if (loading || loadingMore) return;
    if (items.length >= total) return;
    const el = sentinelRef.current;
    if (!el) return;
    const obs = new IntersectionObserver(
      (entries) => {
        if (entries[0].isIntersecting) {
          setLoadingMore(true);
          const next = page + 1;
          setPage(next);
          loadPage(next, false).finally(() => setLoadingMore(false));
        }
      },
      { rootMargin: '400px' },
    );
    obs.observe(el);
    return () => obs.disconnect();
  }, [loading, loadingMore, items.length, total, page, loadPage]);

  useEffect(() => {
    if (view !== 'map') return;
    let cancelled = false;
    setMapLoading(true);
    propertiesApi
      .list(filters, 1, 100)
      .then((data) => {
        if (!cancelled) setMapItems(data.items);
      })
      .catch(() => {
        if (!cancelled) setMapItems([]);
      })
      .finally(() => {
        if (!cancelled) setMapLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [view, filters]);

  function setFilter(patch: Partial<PropertyFilters>) {
    setFilters((f) => ({ ...f, ...patch }));
  }

  const activeFilterCount =
    (filters.propertyType && filters.propertyType !== 'ALL' ? 1 : 0) +
    (filters.minPrice ? 1 : 0) +
    (filters.maxPrice ? 1 : 0) +
    (filters.bedrooms !== undefined ? 1 : 0) +
    (filters.bathrooms !== undefined ? 1 : 0) +
    (filters.neighborhood || filters.city ? 1 : 0);

  return (
    <div className="mx-auto max-w-6xl px-4 py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-bold sm:text-3xl">Browse Properties</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {loading ? 'Loading listings…' : error ? error : `${total} propert${total === 1 ? 'y' : 'ies'} found`}
        </p>
      </div>

      {/* Category chips */}
      <div className="flex gap-2 overflow-x-auto pb-1 [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
        {CATEGORIES.map((c) => (
          <button
            key={c.value}
            onClick={() => setFilter({ propertyType: c.value as PropertyFilters['propertyType'] })}
            className={`whitespace-nowrap rounded-full border px-4 py-2 text-sm font-medium transition ${
              filters.propertyType === c.value
                ? 'border-primary bg-primary text-primary-foreground'
                : 'border-border bg-card text-muted-foreground hover:border-primary/40 hover:text-foreground'
            }`}
          >
            {c.label}
          </button>
        ))}
      </div>

      {/* Search + sort row */}
      <div className="mt-4 flex gap-2">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={filters.q}
            onChange={(e) => setFilter({ q: e.target.value })}
            placeholder="Search title, neighborhood…"
            className="h-11 bg-card pl-9"
          />
        </div>
        <Select value={filters.sort} onValueChange={(v) => setFilter({ sort: v as PropertyFilters['sort'] })}>
          <SelectTrigger className="h-11 w-40 bg-card">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="newest">Newest</SelectItem>
            <SelectItem value="price_asc">Price: low to high</SelectItem>
            <SelectItem value="price_desc">Price: high to low</SelectItem>
          </SelectContent>
        </Select>

        <Sheet>
          <SheetTrigger asChild>
            <Button variant="outline" className="relative h-11 gap-2 bg-card">
              <SlidersHorizontal className="h-4 w-4" />
              <span className="hidden sm:inline">Filters</span>
              {activeFilterCount > 0 && (
                <span className="absolute -right-1.5 -top-1.5 flex h-5 w-5 items-center justify-center rounded-full bg-primary text-[11px] font-bold text-primary-foreground">
                  {activeFilterCount}
                </span>
              )}
            </Button>
          </SheetTrigger>
          <SheetContent side="bottom" className="scroll-touch max-h-[85dvh] rounded-t-3xl px-6 pb-10 pt-4">
            <SheetHeader className="px-0 pb-2 text-left">
              <SheetTitle className="text-xl">Filters</SheetTitle>
            </SheetHeader>
            <div className="space-y-5">
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label>Min price (ETB)</Label>
                  <PriceInput
                    placeholder="0"
                    value={filters.minPrice ?? null}
                    onChange={(v) => setFilter({ minPrice: v ?? undefined })}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label>Max price (ETB)</Label>
                  <PriceInput
                    placeholder="Any"
                    value={filters.maxPrice ?? null}
                    onChange={(v) => setFilter({ maxPrice: v ?? undefined })}
                  />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label>Bedrooms (min)</Label>
                  <Select
                    value={filters.bedrooms?.toString() ?? 'any'}
                    onValueChange={(v) => setFilter({ bedrooms: v === 'any' ? undefined : Number(v) })}
                  >
                    <SelectTrigger><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="any">Any</SelectItem>
                      {[1, 2, 3, 4, 5].map((n) => <SelectItem key={n} value={String(n)}>{n}+</SelectItem>)}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-1.5">
                  <Label>Bathrooms (min)</Label>
                  <Select
                    value={filters.bathrooms?.toString() ?? 'any'}
                    onValueChange={(v) => setFilter({ bathrooms: v === 'any' ? undefined : Number(v) })}
                  >
                    <SelectTrigger><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="any">Any</SelectItem>
                      {[1, 2, 3, 4].map((n) => <SelectItem key={n} value={String(n)}>{n}+</SelectItem>)}
                    </SelectContent>
                  </Select>
                </div>
              </div>
              <div className="space-y-1.5">
                <Label>Location</Label>
                <LocationCombobox
                  aria-label="Location filter"
                  value={filters.neighborhood || filters.city || ''}
                  options={ALL_LOCATIONS}
                  placeholder="All areas — search city or neighborhood…"
                  onChange={(text) => setFilter({ neighborhood: text, city: '' })}
                  onSelect={(option) =>
                    setFilter(
                      option.kind === 'city'
                        ? { city: option.name, neighborhood: '' }
                        : { neighborhood: option.name, city: '' },
                    )
                  }
                />
              </div>
              <Button className="w-full" size="lg" onClick={() => document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))}>
                Show {total} results
              </Button>
            </div>
          </SheetContent>
        </Sheet>
      </div>

      {/* List / Map toggle */}
      <div className="mt-4 inline-flex rounded-full border border-border bg-card p-1" role="tablist" aria-label="Results view">
        <button
          role="tab"
          aria-selected={view === 'list'}
          onClick={() => setView('list')}
          className={`inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-sm font-medium transition ${
            view === 'list' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <LayoutGrid className="h-4 w-4" /> List
        </button>
        <button
          role="tab"
          aria-selected={view === 'map'}
          onClick={() => setView('map')}
          className={`inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-sm font-medium transition ${
            view === 'map' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <MapIcon className="h-4 w-4" /> Map
        </button>
      </div>

      {/* Active filters */}
      {activeFilterCount > 0 && (
        <div className="mt-3 flex items-center gap-2 text-sm text-muted-foreground">
          <X className="h-4 w-4" />
          <button className="font-medium text-primary hover:underline" onClick={() => setFilters({ q: filters.q, sort: 'newest', status: 'ALL', propertyType: 'ALL' })}>
            Clear all filters
          </button>
        </div>
      )}

      {/* Results */}
      <div className="mt-6">
        {view === 'map' ? (
          mapLoading ? (
            <Skeleton className="h-[60vh] min-h-[380px] rounded-2xl" />
          ) : (
            <PropertiesMap properties={mapItems} />
          )
        ) : loading ? (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {[...Array(6)].map((_, i) => <Skeleton key={i} className="h-80 rounded-2xl" />)}
          </div>
        ) : items.length === 0 ? (
          <div className="flex flex-col items-center rounded-2xl border border-dashed border-border bg-card px-6 py-16 text-center">
            <Building2 className="h-10 w-10 text-muted-foreground/50" />
            <h3 className="mt-4 font-semibold">No properties match your search</h3>
            <p className="mt-1 max-w-xs text-sm text-muted-foreground">
              Try widening the price range or clearing a filter.
            </p>
            <Button
              variant="outline"
              className="mt-4"
              onClick={() => setFilters({ q: '', sort: 'newest', status: 'ALL', propertyType: 'ALL' })}
            >
              Reset search
            </Button>
          </div>
        ) : (
          <>
            <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
              {items.map((p) => <PropertyCard key={p.id} property={p} />)}
            </div>
            <div ref={sentinelRef} className="h-4" />
            {loadingMore && (
              <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                {[...Array(3)].map((_, i) => <Skeleton key={i} className="h-80 rounded-2xl" />)}
              </div>
            )}
            {!loadingMore && items.length < total && (
              <p className="py-6 text-center text-sm text-muted-foreground">Scroll for more…</p>
            )}
          </>
        )}
      </div>
    </div>
  );
}

export default function BrowsePage() {
  return (
    <Suspense>
      <BrowseInner />
    </Suspense>
  );
}
