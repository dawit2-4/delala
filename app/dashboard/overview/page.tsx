'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import {
  Users, Building2, CheckCircle2, Tag, Eye, FileText, PhoneCall, MessageCircle,
  TrendingUp, Loader2, MapPin,
} from 'lucide-react';
import { analyticsApi } from '@/lib/api';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { AreaChartPane, BarChartPane } from '@/components/dashboard/charts';
import { formatDate } from '@/lib/format';

interface OverviewData {
  totalUsers: number;
  totalProperties: number;
  availableProperties: number;
  soldProperties: number;
  totalViews: number;
  totalInquiries: number;
  phoneReveals: number;
  whatsappClicks: number;
  registrationsByDay: { date: string; count: number }[];
  viewsByDay: { date: string; count: number }[];
  inquiriesByDay: { date: string; count: number }[];
  popularityByLocation: { location: string; count: number }[];
  topProperties: { id: string; title: string; views: number }[];
  recentUsers: { name: string; phone: string; createdAt: string }[];
}

export default function OverviewPage() {
  const [data, setData] = useState<OverviewData | null>(null);
  const [error, setError] = useState(false);

  useEffect(() => {
    analyticsApi.overview().then(setData).catch(() => setError(true));
  }, []);

  if (error) {
    return <p className="py-20 text-center text-sm text-muted-foreground">Could not load analytics. Please try again later.</p>;
  }

  if (!data) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-24 rounded-2xl" />
        <div className="grid gap-4 md:grid-cols-2">
          {[...Array(2)].map((_, i) => <Skeleton key={i} className="h-72 rounded-2xl" />)}
        </div>
      </div>
    );
  }

  const kpis = [
    { icon: Users, label: 'Registered users', value: data.totalUsers },
    { icon: Building2, label: 'Total properties', value: data.totalProperties },
    { icon: CheckCircle2, label: 'Available', value: data.availableProperties },
    { icon: Tag, label: 'Sold', value: data.soldProperties },
    { icon: Eye, label: 'Property views', value: data.totalViews },
    { icon: FileText, label: 'Inquiries', value: data.totalInquiries },
    { icon: PhoneCall, label: 'Phone reveals', value: data.phoneReveals },
    { icon: MessageCircle, label: 'WhatsApp clicks', value: data.whatsappClicks },
  ];

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {kpis.map((k) => (
          <Card key={k.label} className="rounded-2xl border-border/60 shadow-sm">
            <CardContent className="p-4">
              <k.icon className="h-5 w-5 text-primary" />
              <p className="mt-2 text-2xl font-bold">{k.value.toLocaleString()}</p>
              <p className="text-xs text-muted-foreground">{k.label}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <AreaChartPane
          title="Property views (14 days)"
          data={data.viewsByDay}
          tooltip="views"
        />
        <AreaChartPane
          title="Inquiries (14 days)"
          data={data.inquiriesByDay}
          tooltip="inquiries"
        />
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <AreaChartPane
          title="New registrations (14 days)"
          data={data.registrationsByDay}
          tooltip="registrations"
        />
        <BarChartPane
          title="Popularity by location"
          data={data.popularityByLocation.map((p) => ({ label: p.location, value: p.count }))}
          tooltip="views"
        />
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <Card className="rounded-2xl border-border/60 shadow-sm">
          <CardHeader className="pb-2">
            <CardTitle className="flex items-center gap-2 text-base">
              <TrendingUp className="h-4 w-4 text-primary" /> Most viewed properties
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {data.topProperties.map((p) => (
              <Link key={p.id} href={`/properties/${p.id}`} className="flex items-center justify-between rounded-lg px-3 py-2 transition hover:bg-secondary">
                <span className="line-clamp-1 text-sm font-medium">{p.title}</span>
                <span className="flex shrink-0 items-center gap-1 text-xs text-muted-foreground">
                  <Eye className="h-3.5 w-3.5" /> {p.views}
                </span>
              </Link>
            ))}
          </CardContent>
        </Card>

        <Card className="rounded-2xl border-border/60 shadow-sm">
          <CardHeader className="pb-2">
            <CardTitle className="flex items-center gap-2 text-base">
              <Users className="h-4 w-4 text-primary" /> Recently registered users
            </CardTitle>
          </CardHeader>
          <CardContent>
            {data.recentUsers.length === 0 ? (
              <p className="px-3 py-6 text-center text-sm text-muted-foreground">
                No user registrations recorded yet in this view.
              </p>
            ) : (
              <div className="space-y-2">
                {data.recentUsers.map((u, i) => (
                  <div key={i} className="flex items-center justify-between px-3 py-2">
                    <div>
                      <p className="text-sm font-medium">{u.name}</p>
                      <p className="text-xs text-muted-foreground">{u.phone}</p>
                    </div>
                    <span className="text-xs text-muted-foreground">{formatDate(u.createdAt)}</span>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
