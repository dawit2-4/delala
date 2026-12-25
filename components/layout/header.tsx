'use client';

import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useState } from 'react';
import { Home, Building2, BarChart3, Calculator, Info, LogOut, LayoutDashboard, Heart } from 'lucide-react';
import { useAuth } from '@/lib/auth-context';
import { LogoMark } from '@/components/brand/logo-mark';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

const NAV = [
  { href: '/', label: 'Home', icon: Home },
  { href: '/properties', label: 'Browse Properties', icon: Building2 },
  { href: '/insights', label: 'Market Insights', icon: BarChart3 },
  { href: '/calculator', label: 'Mortgage Calculator', icon: Calculator },
  { href: '/about', label: 'About', icon: Info },
];

export function Header() {
  const pathname = usePathname();
  const router = useRouter();
  const { user, loading: authLoading, logout } = useAuth();
  const [mobileOpen, setMobileOpen] = useState(false);

  async function handleLogout() {
    await logout();
    router.push('/');
  }

  return (
    <header className="sticky top-0 z-40 border-b border-border/70 bg-background/90 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4">
        <Link href="/" className="flex items-center gap-2">
          <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-primary text-primary-foreground">
            <LogoMark className="h-5 w-5" />
          </span>
          <span className="text-xl font-bold tracking-tight text-primary">Menoria</span>
        </Link>

        <nav className="hidden items-center gap-1 md:flex">
          {NAV.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                'rounded-lg px-3 py-2 text-sm font-medium transition-colors',
                pathname === item.href
                  ? 'bg-accent text-accent-foreground'
                  : 'text-muted-foreground hover:bg-secondary hover:text-foreground',
              )}
            >
              {item.label}
            </Link>
          ))}
        </nav>

        <div className="flex items-center gap-2">
          {authLoading ? (
            // Reserve the space without flashing Login/Register at a
            // user who is already signed in.
            <span className="h-10 w-28 animate-pulse rounded-lg bg-secondary" aria-hidden />
          ) : user ? (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="outline" className="gap-2 border-border">
                  <span className="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-xs font-bold text-primary-foreground">
                    {user.fullName.charAt(0)}
                  </span>
                  <span className="hidden max-w-28 truncate sm:inline">{user.fullName.split(' ')[0]}</span>
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-56">
                <DropdownMenuLabel>
                  <p className="text-sm font-semibold">{user.fullName}</p>
                  <p className="text-xs font-normal text-muted-foreground">
                    {user.role === 'BROKER' || user.role === 'DELALA' ? 'Broker' : user.role === 'SUPER_ADMIN' ? 'Super Admin' : 'Customer'}
                  </p>
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                {(user.role === 'BROKER' || user.role === 'DELALA' || user.role === 'SUPER_ADMIN') && (
                  <DropdownMenuItem onClick={() => router.push('/dashboard')}>
                    <LayoutDashboard className="h-4 w-4" /> Dashboard
                  </DropdownMenuItem>
                )}
                {user.role === 'CUSTOMER' && (
                  <DropdownMenuItem onClick={() => router.push('/account')}>
                    <Heart className="h-4 w-4" /> Favorites &amp; inquiries
                  </DropdownMenuItem>
                )}
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={handleLogout}>
                  <LogOut className="h-4 w-4" /> Log out
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          ) : (
            <Button asChild className="bg-primary hover:bg-primary-dark">
              <Link href="/login">Login / Register</Link>
            </Button>
          )}
          <button
            aria-label="Menu"
            onClick={() => setMobileOpen((v) => !v)}
            className="flex h-10 w-10 items-center justify-center rounded-lg text-foreground md:hidden"
          >
            <span className="relative block h-4 w-5">
              <span className={cn('absolute left-0 h-0.5 w-5 bg-foreground transition-all', mobileOpen ? 'top-2 rotate-45' : 'top-0')} />
              <span className={cn('absolute left-0 top-2 h-0.5 w-5 bg-foreground transition-all', mobileOpen && 'opacity-0')} />
              <span className={cn('absolute left-0 h-0.5 w-5 bg-foreground transition-all', mobileOpen ? 'top-2 -rotate-45' : 'top-4')} />
            </span>
          </button>
        </div>
      </div>

      {mobileOpen && (
        <nav className="animate-fade-in border-t border-border/70 bg-background px-4 py-3 md:hidden">
          {NAV.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              onClick={() => setMobileOpen(false)}
              className="flex items-center gap-3 rounded-lg px-3 py-3 text-sm font-medium text-foreground hover:bg-secondary"
            >
              <item.icon className="h-4 w-4 text-primary" />
              {item.label}
            </Link>
          ))}
        </nav>
      )}
    </header>
  );
}
