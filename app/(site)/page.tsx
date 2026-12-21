'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Search, MapPin, ChevronRight, Sparkles, Handshake, CalendarCheck, FileText, KeyRound, ShieldCheck, Lock, TrendingUp, ArrowRight } from 'lucide-react';
import { propertiesApi, insightsApi } from '@/lib/api';
import { ALL_LOCATIONS, type LocationOption } from '@/lib/locations';
import { LocationCombobox } from '@/components/location/location-combobox';
import type { Property, MarketObservation } from '@/types';
import { PropertyCard } from '@/components/property/property-card';
import { MediaPlaceholder } from '@/components/property/media-placeholder';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { propertyTypeLabel, formatEtbCompact, formatDate } from '@/lib/format';
import { useAuth } from '@/lib/auth-context';

const STEPS = [
  { icon: Search, title: 'Discover a property', text: 'Browse verified listings with real photos, videos, and clear ETB prices.' },
  { icon: Sparkles, title: 'Register and contact the broker', text: 'Create a free account to unlock the broker\u2019s phone number and WhatsApp.' },
  { icon: CalendarCheck, title: 'Arrange a viewing', text: 'Schedule a visit at a time that suits you and see the home in person.' },
  { icon: Handshake, title: 'Negotiate with the owner', text: 'Your EpraHouses broker guides the negotiation and keeps everything transparent.' },
  { icon: FileText, title: 'Complete the purchase', text: 'Finalize paperwork confidently with support from your broker at every step.' },
];

const WHY = [
  { icon: ShieldCheck, title: 'A broker you can trust', text: 'Every visit is guided by a licensed EpraHouses broker who knows the neighborhood and the owner.' },
  { icon: Lock, title: 'Protected contacts', text: 'Broker contact details stay private until you register — no spam, no leaked numbers.' },
  { icon: TrendingUp, title: 'Honest market insight', text: 'Neighborhood price trends based on actual listings, clearly dated and never invented.' },
];

export default function HomePage() {
  const { user, loading: authLoading } = useAuth();
  const [featured, setFeatured] = useState<Property[]>([]);
  const [recent, setRecent] = useState<Property[]>([]);
  const [observations, setObservations] = useState<MarketObservation[]>([]);
  const [loading, setLoading] = useState(true);
  const [q, setQ] = useState('');
  const [type, setType] = useState('ALL');
  const [location, setLocation] = useState('');
  const [locationOption, setLocationOption] = useState<LocationOption | null>(null);

  useEffect(() => {
    Promise.all([propertiesApi.featured(), propertiesApi.list({}, 1, 6), insightsApi.all()])
      .then(([f, r, o]) => {
        setFeatured(f);
        setRecent(r.items);
        setObservations(o);
      })
      .catch(() => undefined)
      .finally(() => setLoading(false));
  }, []);

  function search() {
    const params = new URLSearchParams();
    if (q) params.set('q', q);
    if (type !== 'ALL') params.set('propertyType', type);
    if (locationOption?.kind === 'city') params.set('city', locationOption.name);
    else if (location.trim()) params.set('neighborhood', location.trim());
    const query = params.toString();
    window.location.href = `/properties${query ? `?${query}` : ''}`;
  }

  return (
    <div>
      {/* Hero */}
      <section className="relative overflow-hidden bg-primary-dark text-primary-foreground">
        <div className="absolute inset-0" aria-hidden>
          <MediaPlaceholder seed="Find Your Next Home" icon="home" className="h-full w-full opacity-25" />
          <div className="absolute inset-0 bg-gradient-to-b from-primary-dark/70 via-primary-dark/85 to-primary-dark" />
        </div>
        <div className="relative mx-auto max-w-6xl px-4 pb-16 pt-14 sm:pt-20 md:pb-24 md:pt-28">
          <div className="max-w-2xl animate-fade-up">
            <span className="inline-flex items-center gap-2 rounded-full border border-white/30 bg-black/20 px-3 py-1 text-xs font-medium text-white backdrop-blur">
              <KeyRound className="h-3.5 w-3.5" /> Ethiopia&apos;s broker marketplace
            </span>
            <h1 className="mt-5 text-4xl font-bold leading-[1.1] text-white sm:text-5xl md:text-6xl">
              Find Your Next Home in Ethiopia.
            </h1>
            <p className="mt-4 max-w-lg text-base leading-relaxed text-white/90 sm:text-lg">
              Houses, apartments, villas and land across Addis Ababa — presented by your trusted
              EpraHouses broker, with honest prices in Birr and personal help at every step.
            </p>
            <div className="mt-6 flex flex-wrap gap-3">
              <Button asChild size="lg" className="bg-white text-primary-dark hover:bg-white/90">
                <Link href="/properties">
                  Browse Properties <ChevronRight className="ml-1 h-4 w-4" />
                </Link>
              </Button>
              <Button asChild size="lg" variant="outline" className="border-white/60 bg-black/20 text-white hover:bg-white/15 hover:text-white">
                <Link href="/game">Guess the House Price</Link>
              </Button>
            </div>
          </div>

          {/* Search card */}
          <div className="mt-10 animate-fade-up rounded-2xl border border-white/20 bg-black/25 p-3 shadow-lg backdrop-blur-md sm:p-4">
            <div className="flex flex-col gap-3 sm:flex-row">
              <div className="relative flex-1">
                <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-500" />
                <Input
                  value={q}
                  onChange={(e) => setQ(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && search()}
                  placeholder="Search by title or location, e.g. Bole villa"
                  className="h-12 border-0 bg-white pl-9 text-foreground placeholder:text-neutral-500 focus-visible:ring-2 focus-visible:ring-primary"
                />
              </div>
              <Select value={type} onValueChange={setType}>
                <SelectTrigger className="h-12 w-full border-0 bg-white text-foreground sm:w-44">
                  <SelectValue placeholder="Property type" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ALL">All types</SelectItem>
                  {['HOUSE', 'APARTMENT', 'VILLA', 'CONDOMINIUM', 'LAND'].map((t) => (
                    <SelectItem key={t} value={t}>{propertyTypeLabel(t)}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <LocationCombobox
                aria-label="Location"
                className="w-full sm:w-56"
                inputClassName="h-12 border-0 bg-white text-foreground placeholder:text-neutral-500"
                value={location}
                options={ALL_LOCATIONS}
                placeholder="City or neighborhood"
                onChange={(text) => {
                  setLocation(text);
                  setLocationOption(null);
                }}
                onSelect={(option) => {
                  setLocation(option.name);
                  setLocationOption(option);
                }}
              />
              <Button size="lg" onClick={search} className="h-12 bg-primary hover:bg-primary-dark">
                <Search className="mr-1 h-4 w-4" /> Search
              </Button>
            </div>
          </div>
        </div>
      </section>

      {/* Featured */}
      <section className="mx-auto max-w-6xl px-4 py-12 md:py-16">
        <div className="mb-6 flex items-end justify-between">
          <div>
            <h2 className="text-2xl font-bold sm:text-3xl">Featured Properties</h2>
            <p className="mt-1 text-sm text-muted-foreground">Hand-picked homes our broker recommends this week.</p>
          </div>
          <Link href="/properties" className="hidden items-center gap-1 text-sm font-semibold text-primary hover:underline sm:flex">
            View all <ArrowRight className="h-4 w-4" />
          </Link>
        </div>
        {loading ? (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {[...Array(3)].map((_, i) => <Skeleton key={i} className="h-80 rounded-2xl" />)}
          </div>
        ) : (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {featured.map((p) => <PropertyCard key={p.id} property={p} />)}
          </div>
        )}
      </section>

      {/* Recently added */}
      <section className="bg-secondary/60 py-12 md:py-16">
        <div className="mx-auto max-w-6xl px-4">
          <div className="mb-6 flex items-end justify-between">
            <div>
              <h2 className="text-2xl font-bold sm:text-3xl">Recently Added</h2>
              <p className="mt-1 text-sm text-muted-foreground">The newest listings to hit the market.</p>
            </div>
            <Link href="/properties" className="hidden items-center gap-1 text-sm font-semibold text-primary hover:underline sm:flex">
              View all <ArrowRight className="h-4 w-4" />
            </Link>
          </div>
          {loading ? (
            <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
              {[...Array(6)].map((_, i) => <Skeleton key={i} className="h-80 rounded-2xl" />)}
            </div>
          ) : (
            <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
              {recent.map((p) => <PropertyCard key={p.id} property={p} />)}
            </div>
          )}
        </div>
      </section>

      {/* How it works */}
      <section className="mx-auto max-w-6xl px-4 py-12 md:py-16">
        <h2 className="text-center text-2xl font-bold sm:text-3xl">How It Works</h2>
        <p className="mx-auto mt-2 max-w-xl text-center text-sm text-muted-foreground">
          From first search to signed contract — your EpraHouses broker walks with you through all five steps.
        </p>
        <div className="mt-10 grid gap-6 sm:grid-cols-2 lg:grid-cols-5">
          {STEPS.map((step, i) => (
            <div key={i} className="relative rounded-2xl border border-border/60 bg-card p-5 shadow-sm">
              <span className="absolute -top-3 left-5 rounded-full bg-primary px-2.5 py-0.5 text-xs font-bold text-primary-foreground">
                {i + 1}
              </span>
              <step.icon className="mt-2 h-8 w-8 text-primary" strokeWidth={1.75} />
              <h3 className="mt-3 font-semibold">{step.title}</h3>
              <p className="mt-1.5 text-sm leading-relaxed text-muted-foreground">{step.text}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Why choose us */}
      <section className="bg-primary-dark py-12 text-primary-foreground md:py-16">
        <div className="mx-auto max-w-6xl px-4">
          <h2 className="text-center text-2xl font-bold sm:text-3xl">Why Choose EpraHouses?</h2>
          <div className="mt-10 grid gap-6 md:grid-cols-3">
            {WHY.map((w) => (
              <div key={w.title} className="rounded-2xl border border-white/20 bg-white/10 p-6 backdrop-blur">
                <w.icon className="h-9 w-9 text-white" strokeWidth={1.5} />
                <h3 className="mt-4 text-lg font-semibold text-white">{w.title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-white/85">{w.text}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Market insights preview */}
      <section className="mx-auto max-w-6xl px-4 py-12 md:py-16">
        <div className="mb-6 flex items-end justify-between">
          <div>
            <h2 className="text-2xl font-bold sm:text-3xl">Market Insights</h2>
            <p className="mt-1 text-sm text-muted-foreground">Observations from the field, dated and clearly sourced.</p>
          </div>
          <Link href="/insights" className="hidden items-center gap-1 text-sm font-semibold text-primary hover:underline sm:flex">
            All insights <ArrowRight className="h-4 w-4" />
          </Link>
        </div>
        {loading ? (
          <div className="grid gap-4 md:grid-cols-2">{[...Array(2)].map((_, i) => <Skeleton key={i} className="h-36 rounded-2xl" />)}</div>
        ) : observations.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-border bg-card p-8 text-center text-sm text-muted-foreground">
            No market observations published yet — more data is being collected.
          </div>
        ) : (
          <div className="grid gap-4 md:grid-cols-2">
            {observations.slice(0, 2).map((o) => (
              <Link key={o.id} href="/insights" className="rounded-2xl border border-border/60 bg-card p-5 shadow-sm transition hover:shadow-md">
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  <MapPin className="h-3.5 w-3.5 text-primary" />
                  <span className="font-semibold text-primary">{o.neighborhood}</span>
                  <span>•</span>
                  <span>{formatDate(o.recordedAt)}</span>
                </div>
                <h3 className="mt-2 font-semibold">{o.title}</h3>
                <p className="mt-1 line-clamp-2 text-sm text-muted-foreground">{o.body}</p>
              </Link>
            ))}
          </div>
        )}
      </section>

      {/* CTA: create-account prompt only for logged-out visitors. */}
      <section className="mx-auto max-w-6xl px-4 pb-16">
        <div className="relative overflow-hidden rounded-3xl bg-primary px-6 py-12 text-center text-primary-foreground sm:px-12">
          {authLoading ? (
            <div className="mx-auto h-36 max-w-md animate-pulse rounded-2xl bg-white/10" aria-hidden />
          ) : user ? (
            <>
              <h2 className="text-2xl font-bold sm:text-3xl">
                Welcome back, {user.fullName.split(' ')[0]}
              </h2>
              <p className="mx-auto mt-2 max-w-md text-sm text-white/90">
                {user.role === 'CUSTOMER'
                  ? 'Pick up where you left off — browse new listings, revisit your favorites, or play today\u2019s price-guessing game.'
                  : 'Your listings, inquiries, and analytics are waiting in the dashboard.'}
              </p>
              <div className="mt-6 flex flex-wrap justify-center gap-3">
                {user.role === 'CUSTOMER' ? (
                  <>
                    <Button asChild size="lg" className="bg-white text-primary hover:bg-white/90">
                      <Link href="/account">Favorites &amp; inquiries</Link>
                    </Button>
                    <Button asChild size="lg" variant="outline" className="border-white/40 bg-transparent text-white hover:bg-white/10 hover:text-white">
                      <Link href="/game">Play the price game</Link>
                    </Button>
                  </>
                ) : (
                  <Button asChild size="lg" className="bg-white text-primary hover:bg-white/90">
                    <Link href="/dashboard">Open dashboard</Link>
                  </Button>
                )}
                <Button asChild size="lg" variant="outline" className="border-white/40 bg-transparent text-white hover:bg-white/10 hover:text-white">
                  <Link href="/properties">Browse properties</Link>
                </Button>
              </div>
            </>
          ) : (
            <>
              <h2 className="text-2xl font-bold sm:text-3xl">Ready to meet your next home?</h2>
              <p className="mx-auto mt-2 max-w-md text-sm text-white/90">
                Create a free account to unlock broker contacts, save favorites, and join the price-guessing game.
              </p>
              <div className="mt-6 flex flex-wrap justify-center gap-3">
                <Button asChild size="lg" className="bg-white text-primary hover:bg-white/90">
                  <Link href="/register">Create free account</Link>
                </Button>
                <Button asChild size="lg" variant="outline" className="border-white/40 bg-transparent text-white hover:bg-white/10 hover:text-white">
                  <Link href="/properties">Browse properties</Link>
                </Button>
              </div>
            </>
          )}
        </div>
      </section>
    </div>
  );
}
