'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { toast } from 'sonner';
import { useAuth } from '@/lib/auth-context';
import Link from 'next/link';
import { ChevronLeft, ChevronRight, Play, X, Heart, MapPin, BedDouble, Bath, Maximize, Home, CalendarDays, Eye } from 'lucide-react';
import type { Property } from '@/types';
import { MediaPlaceholder } from './media-placeholder';
import { favoritesApi } from '@/lib/api';
import { formatEtb, propertyTypeLabel, statusLabel, formatDate } from '@/lib/format';
import { Dialog, DialogContent } from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';

interface PropertyGalleryProps {
  property: Property;
}

export function PropertyGallery({ property }: PropertyGalleryProps) {
  const [index, setIndex] = useState(0);
  const [fullOpen, setFullOpen] = useState(false);
  const [favorited, setFavorited] = useState(false);
  const { user } = useAuth();
  const router = useRouter();
  useEffect(() => {
    let live = true;
    if (user) favoritesApi.check(property.id).then((v) => { if (live) setFavorited(v); });
    else setFavorited(false);
    return () => { live = false; };
  }, [property.id, user]);
  const media = property.media;

  const current = media[index];
  const isVideo = current?.type === 'VIDEO';

  function prev() {
    setIndex((i) => (i - 1 + media.length) % media.length);
  }
  function next() {
    setIndex((i) => (i + 1) % media.length);
  }
  async function toggleFavorite() {
    if (!user) { router.push(`/login?next=/properties/${property.id}`); return; }
    const next = !favorited;
    setFavorited(next);
    try {
      if (next) await favoritesApi.add(property.id);
      else await favoritesApi.remove(property.id);
    } catch (err) {
      setFavorited(!next);
      toast.error(err instanceof Error ? err.message : 'Could not update favorites');
    }
  }

  return (
    <div className="space-y-3">
      <div className="relative aspect-[16/10] overflow-hidden rounded-2xl border border-border/60 bg-card">
        {isVideo ? (
          <video src={current.url} controls playsInline className="h-full w-full bg-black object-contain" />
        ) : !current || current.url.startsWith('gradient:') ? (
          <button className="block h-full w-full text-left" onClick={() => setFullOpen(true)} aria-label="View full screen">
            <MediaPlaceholder seed={property.title} className="h-full w-full" />
          </button>
        ) : (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={current?.url}
            alt={property.title}
            className="h-full w-full cursor-zoom-in object-cover"
            onClick={() => setFullOpen(true)}
          />
        )}

        {!isVideo && media.length > 1 && (
          <>
            <button
              onClick={prev}
              aria-label="Previous image"
              className="absolute left-3 top-1/2 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-white/90 shadow transition hover:scale-105"
            >
              <ChevronLeft className="h-5 w-5" />
            </button>
            <button
              onClick={next}
              aria-label="Next image"
              className="absolute right-3 top-1/2 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-white/90 shadow transition hover:scale-105"
            >
              <ChevronRight className="h-5 w-5" />
            </button>
          </>
        )}

        <div className="absolute left-3 top-3 flex gap-2">
          <Badge className={cn('border-0', property.status === 'AVAILABLE' ? 'bg-primary' : property.status === 'RESERVED' ? 'bg-warning' : 'bg-neutral-700')}>
            {statusLabel(property.status)}
          </Badge>
          {property.isDemo && (
            <Badge variant="outline" className="border-0 bg-white/85 text-[10px] uppercase tracking-wide text-foreground/70">Demo</Badge>
          )}
        </div>
        <button
          aria-label="Toggle favorite"
          onClick={toggleFavorite}
          className="absolute right-3 top-3 rounded-full bg-white/90 p-2.5 shadow-sm backdrop-blur transition hover:scale-110"
        >
          <Heart className={cn('h-5 w-5', favorited ? 'fill-destructive text-destructive' : 'text-neutral-600')} />
        </button>
        {media.length > 1 && (
          <span className="absolute bottom-3 right-3 rounded-full bg-black/55 px-3 py-1 text-xs font-medium text-white">
            {index + 1} / {media.length}
          </span>
        )}
      </div>

      {media.length > 1 && (
        <div className="flex gap-2 overflow-x-auto pb-1 [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
          {media.map((m, i) => (
            <button
              key={m.id}
              onClick={() => setIndex(i)}
              className={cn(
                'relative h-16 w-24 shrink-0 overflow-hidden rounded-lg border-2 transition',
                i === index ? 'border-primary' : 'border-transparent opacity-70 hover:opacity-100',
              )}
            >
              {m.type === 'VIDEO' ? (
                <span className="flex h-full w-full items-center justify-center bg-neutral-900">
                  <Play className="h-4 w-4 text-white" />
                </span>
              ) : m.url.startsWith('gradient:') ? (
                <MediaPlaceholder seed={`view ${i + 1}`} className="h-full w-full" />
              ) : (
                // eslint-disable-next-line @next/next/no-img-element
                <img src={m.url} alt="" className="h-full w-full object-cover" loading="lazy" />
              )}
            </button>
          ))}
        </div>
      )}

      <Dialog open={fullOpen} onOpenChange={setFullOpen}>
        <DialogContent className="max-w-4xl border-0 bg-black/95 p-2 [&>button]:text-white">
          <div className="relative aspect-video">
            {current?.url.startsWith('gradient:') ? (
              <MediaPlaceholder seed={property.title} className="h-full w-full" />
            ) : (
              // eslint-disable-next-line @next/next/no-img-element
              <img src={current?.url} alt={property.title} className="h-full w-full rounded-lg object-contain" />
            )}
            {media.length > 1 && (
              <>
                <button onClick={prev} aria-label="Previous" className="absolute left-2 top-1/2 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-white/90">
                  <ChevronLeft className="h-5 w-5" />
                </button>
                <button onClick={next} aria-label="Next" className="absolute right-2 top-1/2 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-white/90">
                  <ChevronRight className="h-5 w-5" />
                </button>
              </>
            )}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export function PropertySummaryRow({ property }: { property: Property }) {
  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
      {[
        { icon: BedDouble, label: 'Bedrooms', value: property.bedrooms || '—' },
        { icon: Bath, label: 'Bathrooms', value: property.bathrooms || '—' },
        { icon: Maximize, label: 'Area', value: `${property.areaSqm} m²` },
        { icon: Home, label: 'Type', value: propertyTypeLabel(property.propertyType) },
      ].map(({ icon: Icon, label, value }) => (
        <div key={label} className="rounded-xl border border-border/60 bg-card p-3 text-center">
          <Icon className="mx-auto h-5 w-5 text-primary/70" />
          <p className="mt-1 text-sm font-bold">{value}</p>
          <p className="text-xs text-muted-foreground">{label}</p>
        </div>
      ))}
    </div>
  );
}

export function PropertyMeta({ property }: { property: Property }) {
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
      <span className="inline-flex items-center gap-1"><CalendarDays className="h-3.5 w-3.5" /> Listed {formatDate(property.listedAt)}</span>
      <span className="inline-flex items-center gap-1"><Eye className="h-3.5 w-3.5" /> {property.views} views</span>
      <span className="inline-flex items-center gap-1"><MapPin className="h-3.5 w-3.5" /> {property.neighborhood}, {property.city}</span>
    </div>
  );
}
