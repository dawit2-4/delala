'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { FileText, Loader2, ChevronDown } from 'lucide-react';
import type { Inquiry, InquiryStatus } from '@/types';
import { inquiriesApi } from '@/lib/api';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { formatEtb } from '@/lib/format';
import { formatDate, timeAgo, inquiryStatusLabel } from '@/lib/format';
import { toast } from 'sonner';

const STATUSES: InquiryStatus[] = ['NEW', 'CONTACTED', 'VIEWING_SCHEDULED', 'NEGOTIATING', 'COMPLETED', 'CANCELLED'];

const STATUS_COLORS: Record<string, string> = {
  NEW: 'bg-blue-100 text-blue-800',
  CONTACTED: 'bg-amber-100 text-amber-800',
  VIEWING_SCHEDULED: 'bg-violet-100 text-violet-800',
  NEGOTIATING: 'bg-orange-100 text-orange-800',
  COMPLETED: 'bg-green-100 text-green-800',
  CANCELLED: 'bg-neutral-200 text-neutral-700',
};

export default function DashboardInquiriesPage() {
  const [inquiries, setInquiries] = useState<Inquiry[]>([]);
  const [loading, setLoading] = useState(true);
  const [updatingId, setUpdatingId] = useState<string | null>(null);

  useEffect(() => {
    inquiriesApi.all().then(setInquiries).catch(() => toast.error('Could not load inquiries')).finally(() => setLoading(false));
  }, []);

  async function updateStatus(id: string, status: InquiryStatus) {
    setUpdatingId(id);
    try {
      await inquiriesApi.updateStatus(id, status);
      setInquiries((list) => list.map((i) => (i.id === id ? { ...i, status } : i)));
      toast.success(`Inquiry marked as ${inquiryStatusLabel(status).toLowerCase()}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not update the inquiry status');
    } finally {
      setUpdatingId(null);
    }
  }

  if (loading) {
    return (
      <div className="space-y-3">
        {[...Array(4)].map((_, i) => <Skeleton key={i} className="h-28 rounded-2xl" />)}
      </div>
    );
  }

  if (inquiries.length === 0) {
    return (
      <div className="rounded-2xl border border-dashed border-border bg-card p-12 text-center">
        <FileText className="mx-auto h-9 w-9 text-muted-foreground/50" />
        <p className="mt-3 text-sm text-muted-foreground">No inquiries yet. They will appear here as customers reach out.</p>
      </div>
    );
  }

  return (
    <div className="space-y-3">
      <h2 className="text-xl font-bold">Inquiries</h2>
      {inquiries.map((i) => (
        <div key={i.id} className="rounded-2xl border border-border/60 bg-card p-4 shadow-sm">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <Link href={`/properties/${i.propertyId}`} className="font-semibold hover:text-primary">
                  {i.propertyTitle}
                </Link>
                <Badge className={`border-0 ${STATUS_COLORS[i.status] ?? 'bg-secondary'}`}>{inquiryStatusLabel(i.status)}</Badge>
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                {i.customerName} · {i.customerPhone || 'phone hidden'} · {timeAgo(i.createdAt)} ({formatDate(i.createdAt)})
              </p>
              <p className="mt-2 text-sm leading-relaxed">{i.message}</p>
            </div>
            <div className="flex items-center gap-2">
              {updatingId === i.id && <Loader2 className="h-4 w-4 animate-spin text-primary" />}
              <Select value={i.status} onValueChange={(v) => updateStatus(i.id, v as InquiryStatus)}>
                <SelectTrigger className="h-11 w-48">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {STATUSES.map((s) => (
                    <SelectItem key={s} value={s}>{inquiryStatusLabel(s)}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
