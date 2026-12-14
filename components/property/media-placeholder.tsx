import { Home, Building2, Landmark, Waves, BedDouble, Bath, Maximize, Briefcase } from 'lucide-react';

interface MediaPlaceholderProps {
  seed: string;
  className?: string;
  icon?: 'home' | 'building' | 'land' | 'condo' | 'bath' | 'briefcase';
}

const ICONS = {
  home: Home,
  building: Building2,
  land: Landmark,
  condo: Waves,
  bath: Bath,
  briefcase: Briefcase,
};

export function MediaPlaceholder({ seed, className = '', icon = 'home' }: MediaPlaceholderProps) {
  const Icon = ICONS[icon] ?? Home;
  return (
    <div className={`media-placeholder flex items-center justify-center bg-secondary ${className}`}>
      <div className="z-10 flex flex-col items-center gap-2 text-primary/50">
        <Icon className="h-10 w-10" strokeWidth={1.5} />
        <span className="text-[11px] font-medium uppercase tracking-widest">
          {seed.split(' ').slice(0, 3).join(' ')}
        </span>
      </div>
    </div>
  );
}

export function PropertyStat({
  icon,
  value,
  label,
}: {
  icon: 'bed' | 'bath' | 'area';
  value: string | number;
  label?: string;
}) {
  const icons = {
    bed: BedDouble,
    bath: Bath,
    area: Maximize,
  };
  const Icon = icons[icon];
  return (
    <span className="inline-flex items-center gap-1.5 text-sm text-muted-foreground">
      <Icon className="h-4 w-4 text-primary/70" />
      {value}
      {label ? <span className="hidden sm:inline">{label}</span> : null}
    </span>
  );
}
