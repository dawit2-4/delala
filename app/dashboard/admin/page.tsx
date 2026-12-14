'use client';

import { useEffect, useState } from 'react';
import { ShieldCheck, Star, Trash2 } from 'lucide-react';
import type { Property } from '@/types';
import { adminApi, analyticsApi, type AdminUser, type OverviewData } from '@/lib/api';
import { useAuth } from '@/lib/auth-context';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { formatDate, formatEtbCompact, statusLabel } from '@/lib/format';
import { toast } from 'sonner';

interface AuditLog { id: string; action: string; entityType?: string; userId?: string; createdAt: string }

export default function AdminPage() {
  const { user } = useAuth();
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [properties, setProperties] = useState<Property[]>([]);
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [overview, setOverview] = useState<OverviewData | null>(null);
  const [loading, setLoading] = useState(true);

  async function load() {
    setLoading(true);
    try {
      const [u, p, l, o] = await Promise.all([
        adminApi.users(), adminApi.properties(), adminApi.auditLogs(),
        analyticsApi.platformOverview().catch(() => null),
      ]);
      setUsers(u); setProperties(p); setLogs(l); setOverview(o);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not load admin data');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { if (user?.role === 'SUPER_ADMIN') load(); }, [user]);

  if (user && user.role !== 'SUPER_ADMIN') {
    return <p className="py-20 text-center text-sm text-muted-foreground">Admin access only.</p>;
  }
  if (loading) return <Skeleton className="h-72 rounded-2xl" />;

  async function changeRole(id: string, role: 'CUSTOMER' | 'DELALA' | 'SUPER_ADMIN') {
    try {
      await adminApi.updateUserRole(id, role);
      toast.success('Role updated');
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not update role');
    }
  }

  return (
    <div className="space-y-8">
      <h2 className="flex items-center gap-2 text-xl font-bold">
        <ShieldCheck className="h-5 w-5 text-primary" /> Platform administration
      </h2>
      {overview && (
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          {[
            ['Users', overview.totalUsers], ['Properties', overview.totalProperties],
            ['Views', overview.totalViews], ['Inquiries', overview.totalInquiries],
          ].map(([label, value]) => (
            <div key={label} className="rounded-2xl border border-border/60 bg-card p-4">
              <p className="text-2xl font-bold">{Number(value).toLocaleString()}</p>
              <p className="text-xs text-muted-foreground">{label}</p>
            </div>
          ))}
        </div>
      )}

      <section>
        <h3 className="mb-3 font-bold">Users ({users.length})</h3>
        <div className="space-y-2">
          {users.map((u) => (
            <div key={u.id} className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border/60 bg-card px-4 py-3">
              <div>
                <p className="text-sm font-semibold">{u.fullName}</p>
                <p className="text-xs text-muted-foreground">{u.phone}{u.email ? ` · ${u.email}` : ''} · joined {formatDate(u.createdAt)}</p>
              </div>
              <Select value={u.role} onValueChange={(v) => changeRole(u.id, v as 'CUSTOMER' | 'DELALA' | 'SUPER_ADMIN')}>
                <SelectTrigger className="h-9 w-40"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="CUSTOMER">Customer</SelectItem>
                  <SelectItem value="DELALA">Broker (Delala)</SelectItem>
                  <SelectItem value="SUPER_ADMIN">Super admin</SelectItem>
                </SelectContent>
              </Select>
            </div>
          ))}
          {users.length === 0 && <p className="text-sm text-muted-foreground">No users yet.</p>}
        </div>
      </section>

      <section>
        <h3 className="mb-3 font-bold">All properties ({properties.length})</h3>
        <div className="space-y-2">
          {properties.map((p) => (
            <div key={p.id} className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border/60 bg-card px-4 py-3">
              <div className="min-w-0">
                <p className="truncate text-sm font-semibold">{p.title}</p>
                <p className="text-xs text-muted-foreground">
                  {p.neighborhood}, {p.city} · {formatEtbCompact(p.priceEtb)}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Badge variant="outline">{statusLabel(p.status)}</Badge>
                {p.featured && <Badge>Featured</Badge>}
                <Button size="sm" variant="outline" className="gap-1" onClick={async () => {
                  try { await adminApi.featureProperty(p.id); toast.success('Property featured'); await load(); }
                  catch (err) { toast.error(err instanceof Error ? err.message : 'Could not feature property'); }
                }}>
                  <Star className="h-3.5 w-3.5" /> Feature
                </Button>
                <Button size="sm" variant="ghost" className="gap-1 text-destructive" onClick={async () => {
                  if (!window.confirm(`Delete "${p.title}"?`)) return;
                  try { await adminApi.deleteProperty(p.id); toast.success('Property deleted'); await load(); }
                  catch (err) { toast.error(err instanceof Error ? err.message : 'Could not delete property'); }
                }}>
                  <Trash2 className="h-3.5 w-3.5" /> Delete
                </Button>
              </div>
            </div>
          ))}
          {properties.length === 0 && <p className="text-sm text-muted-foreground">No properties yet.</p>}
        </div>
      </section>

      <section>
        <h3 className="mb-3 font-bold">Audit log</h3>
        <div className="space-y-1.5">
          {logs.slice(0, 50).map((l) => (
            <div key={l.id} className="flex flex-wrap justify-between gap-2 rounded-lg bg-secondary/60 px-3 py-2 text-xs">
              <span className="font-medium">{l.action}{l.entityType ? ` · ${l.entityType}` : ''}</span>
              <span className="text-muted-foreground">{formatDate(l.createdAt)}</span>
            </div>
          ))}
          {logs.length === 0 && <p className="text-sm text-muted-foreground">No audit entries yet.</p>}
        </div>
      </section>
    </div>
  );
}
