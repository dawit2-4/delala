'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Heart, FileText, LogIn } from 'lucide-react';
import type { Property, Inquiry } from '@/types';
import { authApi, favoritesApi, inquiriesApi } from '@/lib/api';
import { Input } from '@/components/ui/input';
import { PasswordField } from '@/components/auth/password-field';
import { isStrongPassword } from '@/lib/password';
import { Label } from '@/components/ui/label';
import { toast } from 'sonner';
import { useAuth } from '@/lib/auth-context';
import { PropertyCard } from '@/components/property/property-card';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { formatDate, timeAgo, inquiryStatusLabel } from '@/lib/format';
import { Button } from '@/components/ui/button';

const STATUS_COLORS: Record<string, string> = {
  NEW: 'bg-blue-100 text-blue-800',
  CONTACTED: 'bg-amber-100 text-amber-800',
  VIEWING_SCHEDULED: 'bg-violet-100 text-violet-800',
  NEGOTIATING: 'bg-orange-100 text-orange-800',
  COMPLETED: 'bg-green-100 text-green-800',
  CANCELLED: 'bg-neutral-200 text-neutral-700',
};

export default function AccountPage() {
  const { user, loading: authLoading } = useAuth();
  const [favorites, setFavorites] = useState<Property[]>([]);
  const [inquiries, setInquiries] = useState<Inquiry[]>([]);
  const [loading, setLoading] = useState(true);
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [changing, setChanging] = useState(false);

  useEffect(() => {
    if (authLoading) return;
    if (!user) {
      setLoading(false);
      return;
    }
    Promise.all([favoritesApi.all().catch(() => []), inquiriesApi.mine().catch(() => [])]).then(([f, i]) => {
      setFavorites(f);
      setInquiries(i);
      setLoading(false);
    });
  }, [user, authLoading]);

  if (authLoading) {
    return (
      <div className="mx-auto max-w-4xl space-y-4 px-4 py-12">
        <Skeleton className="h-10 w-52" />
        <Skeleton className="h-40 rounded-2xl" />
      </div>
    );
  }

  if (!user) {
    return (
      <div className="mx-auto max-w-md px-4 py-20 text-center">
        <span className="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-accent">
          <LogIn className="h-6 w-6 text-primary" />
        </span>
        <h1 className="mt-4 text-2xl font-bold">Log in to see your saved homes</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Your favorites and inquiry history live here once you sign in.
        </p>
        <div className="mt-6 flex justify-center gap-3">
          <Button asChild><Link href="/login?next=/account">Log in</Link></Button>
          <Button asChild variant="outline"><Link href="/register?next=/account">Register</Link></Button>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-6xl px-4 py-8">
      <header className="mb-8">
        <h1 className="text-2xl font-bold sm:text-3xl">Hello, {user.fullName.split(' ')[0]}</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {user.role === 'BROKER' ? 'Broker account' : user.role === 'SUPER_ADMIN' ? 'Admin account' : 'Customer account'}
          {user.phone ? ` · ${user.phone}` : user.email ? ` · ${user.email}` : ''}
        </p>
      </header>

      <section className="mb-12">
        <h2 className="mb-4 flex items-center gap-2 text-xl font-bold">
          <Heart className="h-5 w-5 text-primary" /> Favorites
        </h2>
        {loading ? (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {[...Array(3)].map((_, i) => <Skeleton key={i} className="h-80 rounded-2xl" />)}
          </div>
        ) : favorites.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-border bg-card p-10 text-center">
            <p className="text-sm text-muted-foreground">
              No favorites yet — tap the heart on any property to save it here.
            </p>
            <Button asChild variant="outline" className="mt-4"><Link href="/properties">Browse properties</Link></Button>
          </div>
        ) : (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {favorites.map((p) => (
              <PropertyCard key={p.id} property={p} onFavoriteChange={() => { favoritesApi.all().then(setFavorites); }} />
            ))}
          </div>
        )}
      </section>

      <section className="mb-12 max-w-md">
        <h2 className="mb-4 text-xl font-bold">
          {user.hasPassword === false ? 'Set a password' : 'Change password'}
        </h2>
        <div className="space-y-3 rounded-2xl border border-border/60 bg-card p-5">
          {user.hasPassword === false ? (
            <p className="text-sm text-muted-foreground">
              You signed in with Google and have no password yet. Set one to also log in
              with your phone number later.
            </p>
          ) : (
            <div className="space-y-1.5">
              <Label>Current password</Label>
              <PasswordField
                value={currentPassword}
                onChange={setCurrentPassword}
                placeholder="Current password"
                autoComplete="current-password"
              />
            </div>
          )}
          <div className="space-y-1.5">
            <Label>New password</Label>
            <PasswordField value={newPassword} onChange={setNewPassword} showStrength />
          </div>
          <Button
            disabled={
              changing ||
              (user.hasPassword !== false && !currentPassword) ||
              !isStrongPassword(newPassword)
            }
            onClick={async () => {
            setChanging(true);
            try {
              await authApi.changePassword(currentPassword, newPassword);
              toast.success('Password updated');
              setCurrentPassword(''); setNewPassword('');
            } catch (err) {
              toast.error(err instanceof Error ? err.message : 'Could not change password');
            } finally { setChanging(false); }
          }}>
            {changing ? 'Updating…' : 'Update password'}
          </Button>
        </div>
      </section>

      <section>
        <h2 className="mb-4 flex items-center gap-2 text-xl font-bold">
          <FileText className="h-5 w-5 text-primary" /> My Inquiries
        </h2>
        {loading ? (
          <Skeleton className="h-32 rounded-2xl" />
        ) : inquiries.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-border bg-card p-10 text-center text-sm text-muted-foreground">
            You haven&apos;t sent any inquiries yet. Open a property and use &quot;Send inquiry&quot; to start a conversation.
          </div>
        ) : (
          <div className="space-y-3">
            {inquiries.map((i) => (
              <div key={i.id} className="rounded-2xl border border-border/60 bg-card p-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <Link href={`/properties/${i.propertyId}`} className="font-semibold text-foreground hover:text-primary">
                    {i.propertyTitle}
                  </Link>
                  <Badge className={`border-0 ${STATUS_COLORS[i.status] ?? 'bg-secondary'}`}>
                    {inquiryStatusLabel(i.status)}
                  </Badge>
                </div>
                <p className="mt-2 text-sm text-muted-foreground">{i.message}</p>
                <p className="mt-2 text-xs text-muted-foreground">Sent {timeAgo(i.createdAt)} · {formatDate(i.createdAt)}</p>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
