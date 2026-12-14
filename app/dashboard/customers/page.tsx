'use client';

import { useEffect, useState } from 'react';
import { Users, PhoneCall, CalendarDays } from 'lucide-react';
import type { Inquiry } from '@/types';
import { inquiriesApi } from '@/lib/api';
import { Skeleton } from '@/components/ui/skeleton';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatDate } from '@/lib/format';

interface CustomerRow {
  name: string;
  phone: string;
  firstSeen: string;
  inquiries: number;
  properties: string[];
  isDemo: boolean;
}

export default function DashboardCustomersPage() {
  const [customers, setCustomers] = useState<CustomerRow[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    inquiriesApi.all().catch(() => [] as Inquiry[]).then((inquiries: Inquiry[]) => {
      const map = new Map<string, CustomerRow>();
      inquiries.forEach((i) => {
        const key = i.customerPhone || i.customerName;
        const existing = map.get(key);
        if (existing) {
          existing.inquiries += 1;
          if (!existing.properties.includes(i.propertyTitle)) existing.properties.push(i.propertyTitle);
        } else {
          map.set(key, {
            name: i.customerName,
            phone: i.customerPhone || '—',
            firstSeen: i.createdAt,
            inquiries: 1,
            properties: [i.propertyTitle],
            isDemo: i.isDemo,
          });
        }
      });
      setCustomers(Array.from(map.values()).sort((a, b) => b.inquiries - a.inquiries));
      setLoading(false);
    });
  }, []);

  if (loading) {
    return <Skeleton className="h-72 rounded-2xl" />;
  }

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-bold">Customers</h2>
        <span className="text-sm text-muted-foreground">{customers.length} total</span>
      </div>

      {customers.length === 0 ? (
        <div className="rounded-2xl border border-dashed border-border bg-card p-12 text-center">
          <Users className="mx-auto h-9 w-9 text-muted-foreground/50" />
          <p className="mt-3 text-sm text-muted-foreground">
            No customers yet. Customers appear here after they register or send their first inquiry.
          </p>
        </div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {customers.map((c) => (
            <Card key={`${c.name}-${c.phone}`} className="rounded-2xl border-border/60 shadow-sm">
              <CardHeader className="pb-2">
                <CardTitle className="flex items-center justify-between text-base">
                  <span className="flex items-center gap-2">
                    <span className="flex h-8 w-8 items-center justify-center rounded-full bg-primary text-sm font-bold text-primary-foreground">
                      {c.name.charAt(0)}
                    </span>
                    {c.name}
                  </span>
                  {c.isDemo && (
                    <span className="rounded-full bg-secondary px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-muted-foreground">
                      Demo
                    </span>
                  )}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-1.5 text-sm text-muted-foreground">
                <p className="flex items-center gap-2"><PhoneCall className="h-3.5 w-3.5 text-primary" /> {c.phone}</p>
                <p className="flex items-center gap-2"><CalendarDays className="h-3.5 w-3.5 text-primary" /> First contact {formatDate(c.firstSeen)}</p>
                <p className="pt-1 font-medium text-foreground">{c.inquiries} inquiry · recently interested in:</p>
                <ul className="list-inside list-disc space-y-0.5">
                  {c.properties.slice(0, 3).map((p) => <li key={p} className="line-clamp-1">{p}</li>)}
                </ul>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
