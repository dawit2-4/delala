'use client';

import { useState } from 'react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { LayoutDashboard, Building2, Users, FileText, ShieldCheck, ArrowLeft } from 'lucide-react';
import { useAuth } from '@/lib/auth-context';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';

const TABS = [
  { id: 'overview', label: 'Overview', icon: LayoutDashboard },
  { id: 'properties', label: 'Properties', icon: Building2 },
  { id: 'inquiries', label: 'Inquiries', icon: FileText },
  { id: 'customers', label: 'Customers', icon: Users },
  { id: 'admin', label: 'Admin', icon: ShieldCheck },
] as const;

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, loading } = useAuth();
  const tabs = user?.role === 'SUPER_ADMIN' ? TABS : TABS.filter((t) => t.id !== 'admin');
  const active = tabs.find((t) => pathname.includes(t.id))?.id ?? 'overview';

  if (loading) {
    return (
      <div className="mx-auto max-w-6xl space-y-4 px-4 py-10">
        <Skeleton className="h-10 w-64" />
        <Skeleton className="h-64 rounded-2xl" />
      </div>
    );
  }

  if (!user || (user.role !== 'BROKER' && user.role !== 'DELALA' && user.role !== 'SUPER_ADMIN')) {
    return (
      <div className="mx-auto max-w-md px-4 py-20 text-center">
        <h1 className="text-2xl font-bold">Broker access only</h1>
        {user ? (
          <>
            <p className="mt-2 text-sm text-muted-foreground">
              You are logged in as {user.fullName} with a customer account. This dashboard
              is for broker accounts — your favorites and inquiries are on your account page.
            </p>
            <div className="mt-6 flex justify-center gap-3">
              <Button asChild>
                <Link href="/account">My account</Link>
              </Button>
              <Button asChild variant="outline">
                <Link href="/properties">Browse properties</Link>
              </Button>
            </div>
          </>
        ) : (
          <>
            <p className="mt-2 text-sm text-muted-foreground">
              This dashboard is reserved for the broker. Log in with a broker account to continue.
            </p>
            <Button asChild className="mt-6">
              <Link href="/login?next=/dashboard">Log in as broker</Link>
            </Button>
          </>
        )}
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-secondary/50">
      <header className="sticky top-0 z-40 border-b border-border/70 bg-background/95 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4">
          <div className="flex items-center gap-3">
            <Button variant="ghost" size="icon" onClick={() => router.push('/')} aria-label="Back to site">
              <ArrowLeft className="h-5 w-5" />
            </Button>
            <div>
              <h1 className="font-bold leading-tight">Broker Dashboard</h1>
              <p className="text-xs text-muted-foreground">{user.fullName}</p>
            </div>
          </div>
          <nav className="hidden gap-1 md:flex">
            {tabs.map((t) => (
              <Link
                key={t.id}
                href={`/dashboard/${t.id}`}
                className={cn(
                  'flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition',
                  active === t.id ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-secondary',
                )}
              >
                <t.icon className="h-4 w-4" /> {t.label}
              </Link>
            ))}
          </nav>
        </div>
        <nav className="flex border-t border-border/70 md:hidden">
          {tabs.map((t) => (
            <Link
              key={t.id}
              href={`/dashboard/${t.id}`}
              className={cn(
                'flex flex-1 flex-col items-center gap-0.5 py-2 text-[11px] font-medium',
                active === t.id ? 'text-primary' : 'text-muted-foreground',
              )}
            >
              <t.icon className="h-4 w-4" />
              {t.label}
            </Link>
          ))}
        </nav>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6 pb-24">{children}</main>
    </div>
  );
}
