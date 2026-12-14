'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Home, Building2, BarChart3, Heart, LayoutDashboard, KeyRound } from 'lucide-react';
import { useAuth } from '@/lib/auth-context';
import { cn } from '@/lib/utils';

export function BottomNav() {
  const pathname = usePathname();
  const { user } = useAuth();

  const items = [
    { href: '/', label: 'Home', icon: Home },
    { href: '/properties', label: 'Browse', icon: Building2 },
    { href: '/insights', label: 'Insights', icon: BarChart3 },
    user?.role === 'BROKER'
      ? { href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard }
      : { href: '/account', label: 'Saved', icon: Heart },
  ];

  if (pathname.startsWith('/dashboard')) return null;

  return (
    <nav className="fixed inset-x-0 bottom-0 z-40 border-t border-border/70 bg-background/95 pb-[env(safe-area-inset-bottom)] backdrop-blur-md md:hidden">
      <div className="mx-auto grid max-w-md grid-cols-4">
        {items.map((item) => {
          const active = pathname === item.href;
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                'flex flex-col items-center gap-1 py-2.5 text-[11px] font-medium transition-colors',
                active ? 'text-primary' : 'text-muted-foreground',
              )}
            >
              <item.icon className={cn('h-5 w-5', active && 'stroke-[2.5]')} />
              {item.label}
            </Link>
          );
        })}
      </div>
    </nav>
  );
}

export function BrandMark() {
  return (
    <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
      <KeyRound className="h-4 w-4" />
    </span>
  );
}
