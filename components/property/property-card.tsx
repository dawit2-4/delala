import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { toast } from 'sonner';
import { useAuth } from '@/lib/auth-context';
import Link from 'next/link';
import { Heart, MapPin, Camera } from 'lucide-react';
import type { Property } from '@/types';
import { formatEtbCompact, propertyTypeLabel, statusLabel } from '@/lib/format';
import { favoritesApi } from '@/lib/api';
import { MediaPlaceholder, PropertyStat } from './media-placeholder';
import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';

const ICON_BY_TYPE = {
  HOUSE: 'home',
  VILLA: 'home',
  APARTMENT: 'building',
  CONDOMINIUM: 'condo',
  LAND: 'land',
  COMMERCIAL: 'briefcase',
} as const;

const STATUS_STYLES: Record<string, string> = {
  AVAILABLE: 'bg-primary text-primary-foreground',
  RESERVED: 'bg-warning text-white',
  SOLD: 'bg-neutral-700 text-white',
};

interface PropertyCardProps {
  property: Property;
  onFavoriteChange?: () => void;
}

export function PropertyCard({ property, onFavoriteChange }: PropertyCardProps) {
  const [favorited, setFavorited] = useState(false);
  const { user } = useAuth();
  const router = useRouter();
  useEffect(() => {
    let live = true;
    if (user) favoritesApi.check(property.id).then((v) => { if (live) setFavorited(v); });
    else setFavorited(false);
    return () => { live = false; };
  }, [property.id, user]);
  const cover = property.media[0];

  async function toggleFavorite(e: React.MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    if (!user) { router.push('/login?next=/properties'); return; }
    const next = !favorited;
    setFavorited(next);
    try {
      if (next) await favoritesApi.add(property.id);
      else await favoritesApi.remove(property.id);
      onFavoriteChange?.();
    } catch (err) {
      setFavorited(!next);
      toast.error(err instanceof Error ? err.message : 'Could not update favorites');
    }
  }

  return (
    <Link
      href={`/properties/${property.id}`}
      className="group block overflow-hidden rounded-2xl border border-border/60 bg-card shadow-sm transition-all duration-300 hover:-translate-y-1 hover:shadow-lg"
    >
      <div className="relative aspect-[4/3]">
        {cover ? (
          cover.url.startsWith('gradient:') ? (
            <MediaPlaceholder seed={property.title} icon={ICON_BY_TYPE[property.propertyType]} className="h-full w-full" />
          ) : (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={cover.url} alt={property.title} loading="lazy" className="h-full w-full object-cover transition-transform duration-500 group-hover:scale-105" />
          )
        ) : (
          <MediaPlaceholder seed={property.title} icon={ICON_BY_TYPE[property.propertyType]} className="h-full w-full" />
        )}
        <div className="absolute left-3 top-3 flex gap-2">
          <Badge className={cn('border-0', STATUS_STYLES[property.status] ?? '')}>{statusLabel(property.status)}</Badge>
          {property.isDemo && (
            <Badge variant="outline" className="border-0 bg-white/85 text-[10px] uppercase tracking-wide text-foreground/70">
              Demo
            </Badge>
          )}
        </div>
        <button
          aria-label={favorited ? 'Remove from favorites' : 'Add to favorites'}
          onClick={toggleFavorite}
          className="absolute right-3 top-3 rounded-full bg-white/90 p-2 shadow-sm backdrop-blur transition hover:scale-110"
        >
          <Heart className={cn('h-4 w-4 transition-colors', favorited ? 'fill-destructive text-destructive' : 'text-neutral-600')} />
        </button>
        {property.media.length > 1 && (
          <span className="absolute bottom-3 right-3 inline-flex items-center gap-1 rounded-full bg-black/55 px-2 py-1 text-[11px] font-medium text-white">
            <Camera className="h-3 w-3" /> {property.media.length}
          </span>
        )}
      </div>
      <div className="space-y-2 p-4">
        <div className="flex items-baseline justify-between gap-2">
          <p className="text-lg font-bold text-primary">{formatEtbCompact(property.priceEtb)}</p>
          <span className="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
            {propertyTypeLabel(property.propertyType)}
          </span>
        </div>
        <h3 className="line-clamp-1 font-semibold text-foreground">{property.title}</h3>
        <p className="flex items-center gap-1 text-sm text-muted-foreground">
          <MapPin className="h-3.5 w-3.5 shrink-0 text-primary/60" />
          {property.neighborhood}, {property.city}
        </p>
        <div className="flex items-center gap-4 border-t border-border/60 pt-3">
          {property.bedrooms > 0 && <PropertyStat icon="bed" value={property.bedrooms} />}
          {property.bathrooms > 0 && <PropertyStat icon="bath" value={property.bathrooms} />}
          <PropertyStat icon="area" value={`${property.areaSqm} m²`} />
        </div>
      </div>
    </Link>
  );
}
