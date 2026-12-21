'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { MapPin, TrendingUp, Info, Plus, Trash2, Loader2, Lock } from 'lucide-react';
import type { MarketObservation } from '@/types';
import { insightsApi, propertiesApi } from '@/lib/api';
import { useAuth } from '@/lib/auth-context';
import { MediaPlaceholder } from '@/components/property/media-placeholder';
import { Skeleton } from '@/components/ui/skeleton';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ALL_LOCATIONS } from '@/lib/locations';
import { LocationCombobox } from '@/components/location/location-combobox';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { formatEtbCompact, formatDate } from '@/lib/format';
import { toast } from 'sonner';

interface NeighborhoodStat {
  neighborhood: string;
  listings: number;
  avgPrice: number | null;
  pricePerSqm: number | null;
  minPrice: number | null;
  maxPrice: number | null;
}

export default function InsightsPage() {
  const { user } = useAuth();
  const [observations, setObservations] = useState<MarketObservation[]>([]);
  const [stats, setStats] = useState<NeighborhoodStat[]>([]);
  const [loading, setLoading] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState({ neighborhood: '', title: '', body: '' });

  useEffect(() => {
    Promise.all([insightsApi.all().catch(() => []), propertiesApi.list({}, 1, 100).catch(() => ({ items: [], total: 0, page: 1, pageSize: 100 }))]).then(([obs, props]) => {
      setObservations(obs);
      const byLocation = new Map<string, typeof props.items>();
      props.items.forEach((p) => {
        const list = byLocation.get(p.neighborhood) ?? [];
        list.push(p);
        byLocation.set(p.neighborhood, list);
      });
      const computed: NeighborhoodStat[] = Array.from(byLocation.entries()).map(([neighborhood, list]) => {
        const listings = list.length;
        const prices = list.map((p) => p.priceEtb);
        const perSqm = list.filter((p) => p.areaSqm > 0);
        return {
          neighborhood,
          listings,
          avgPrice: Math.round(prices.reduce((a, b) => a + b, 0) / listings),
          pricePerSqm: perSqm.length
            ? Math.round(perSqm.reduce((s, p) => s + p.priceEtb / p.areaSqm, 0) / perSqm.length)
            : null,
          minPrice: Math.min(...prices),
          maxPrice: Math.max(...prices),
        };
      });
      computed.sort((a, b) => (b.avgPrice ?? 0) - (a.avgPrice ?? 0));
      setStats(computed);
      setLoading(false);
    });
  }, []);

  const isBroker = user?.role === 'SUPER_ADMIN';

  async function saveObservation() {
    if (!form.neighborhood.trim() || !form.title.trim() || !form.body.trim()) return;
    setSaving(true);
    try {
      const created = await insightsApi.create({ ...form });
      setObservations((o) => [created, ...o]);
      setDialogOpen(false);
      setForm({ neighborhood: '', title: '', body: '' });
      toast.success('Observation published');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not save the observation');
    } finally {
      setSaving(false);
    }
  }

  async function removeObservation(id: string) {
    try {
      await insightsApi.remove(id);
      setObservations((o) => o.filter((x) => x.id !== id));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not delete the observation');
    }
  }

  return (
    <div className="mx-auto max-w-6xl px-4 py-8">
      <header className="mb-8 flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold sm:text-3xl">Market Insights</h1>
          <p className="mt-1 max-w-lg text-sm leading-relaxed text-muted-foreground">
            Asking-price statistics computed from the listings currently published on EpraHouses. These are
            <strong className="font-semibold text-foreground"> asking prices, not completed transactions</strong>.
          </p>
        </div>
        {isBroker && (
          <Button onClick={() => setDialogOpen(true)} className="gap-2">
            <Plus className="h-4 w-4" /> Add observation
          </Button>
        )}
      </header>

      {/* Neighborhood comparison */}
      <section>
        <h2 className="mb-4 flex items-center gap-2 text-xl font-bold">
          <TrendingUp className="h-5 w-5 text-primary" /> Average asking price by neighborhood
        </h2>
        {loading ? (
          <div className="space-y-3">
            {[...Array(4)].map((_, i) => <Skeleton key={i} className="h-16 rounded-xl" />)}
          </div>
        ) : stats.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-border bg-card p-10 text-center">
            <Info className="mx-auto h-8 w-8 text-muted-foreground/50" />
            <p className="mt-3 text-sm text-muted-foreground">
              There isn&apos;t enough listing data yet to compute neighborhood statistics. Statistics will
              appear here as more properties are added.
            </p>
          </div>
        ) : (
          <div className="space-y-3">
            {stats.map((s) => {
              const max = Math.max(...stats.map((x) => x.avgPrice ?? 0), 1);
              return (
                <div key={s.neighborhood} className="rounded-2xl border border-border/60 bg-card p-4">
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <p className="flex items-center gap-2 font-semibold">
                      <MapPin className="h-4 w-4 text-primary" /> {s.neighborhood}
                    </p>
                    <p className="text-sm font-bold text-primary">{s.avgPrice ? formatEtbCompact(s.avgPrice) : '—'}</p>
                  </div>
                  <div className="mt-2 h-2.5 overflow-hidden rounded-full bg-secondary">
                    <div
                      className="h-full rounded-full bg-primary transition-all duration-700"
                      style={{ width: `${Math.max(4, ((s.avgPrice ?? 0) / max) * 100)}%` }}
                    />
                  </div>
                  <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                    <span>{s.listings} listing{s.listings === 1 ? '' : 's'} behind this figure</span>
                    {s.pricePerSqm && <span>≈ {formatEtbCompact(s.pricePerSqm)} / m²</span>}
                    {s.minPrice !== s.maxPrice && (
                      <span>Range: {formatEtbCompact(s.minPrice!)} – {formatEtbCompact(s.maxPrice!)}</span>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}

        {!loading && stats.length > 0 && (
          <div className="mt-4 flex items-start gap-2 rounded-xl bg-secondary/70 p-4 text-xs leading-relaxed text-muted-foreground">
            <Info className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
            <p>
              Computed from {stats.reduce((s, x) => s + x.listings, 0)} live listing(s) on {formatDate(new Date().toISOString())}.
              Asking prices differ from final transaction prices.
            </p>
          </div>
        )}
      </section>

      {/* Broker observations */}
      <section className="mt-12">
        <h2 className="mb-4 text-xl font-bold">Market observations</h2>
        {loading ? (
          <div className="grid gap-4 md:grid-cols-2">{[...Array(2)].map((_, i) => <Skeleton key={i} className="h-36 rounded-2xl" />)}</div>
        ) : observations.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-border bg-card p-10 text-center text-sm text-muted-foreground">
            No observations published yet.
          </div>
        ) : (
          <div className="grid gap-4 md:grid-cols-2">
            {observations.map((o) => (
              <article key={o.id} className="rounded-2xl border border-border/60 bg-card p-5 shadow-sm">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2 text-xs text-muted-foreground">
                    <MapPin className="h-3.5 w-3.5 text-primary" />
                    <span className="font-semibold text-primary">{o.neighborhood}</span>
                    <span>•</span>
                    <span>{formatDate(o.recordedAt)}</span>
                  </div>
                  {isBroker && (
                    <button
                      aria-label="Delete observation"
                      onClick={() => removeObservation(o.id)}
                      className="rounded-full p-1.5 text-muted-foreground transition hover:bg-destructive/10 hover:text-destructive"
                    >
                      <Trash2 className="h-4 w-4" />
                    </button>
                  )}
                </div>
                <h3 className="mt-2 font-semibold">{o.title}</h3>
                <p className="mt-1 text-sm leading-relaxed text-muted-foreground">{o.body}</p>
              </article>
            ))}
          </div>
        )}
      </section>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="max-w-md rounded-2xl">
          <DialogHeader>
            <DialogTitle>New market observation</DialogTitle>
            <DialogDescription>
              Share what you&apos;re seeing on the ground. Be factual and date-stamped.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-1.5">
              <Label>Neighborhood</Label>
              <LocationCombobox aria-label="Neighborhood" value={form.neighborhood} options={ALL_LOCATIONS} onChange={(neighborhood) => setForm({ ...form, neighborhood })} placeholder="e.g. Bole" />
            </div>
            <div className="space-y-1.5">
              <Label>Title</Label>
              <Input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder="e.g. Demand rising near the airport" />
            </div>
            <div className="space-y-1.5">
              <Label>Observation</Label>
              <Textarea rows={4} value={form.body} onChange={(e) => setForm({ ...form, body: e.target.value })} placeholder="What are you seeing in this area?" />
            </div>
            <Button className="w-full" size="lg" onClick={saveObservation} disabled={saving}>
              {saving ? <><Loader2 className="mr-2 h-4 w-4 animate-spin" /> Publishing…</> : 'Publish observation'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {!isBroker && !loading && (
        <p className="mt-8 flex items-center justify-center gap-1.5 text-xs text-muted-foreground">
          <Lock className="h-3 w-3" /> Only EpraHouses admins can publish new observations.
        </p>
      )}
    </div>
  );
}
