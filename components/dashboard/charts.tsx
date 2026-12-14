'use client';

import { AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer, BarChart, Bar, CartesianGrid } from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

export function AreaChartPane({
  title,
  data,
  tooltip,
}: {
  title: string;
  data: { date: string; count: number }[];
  tooltip: string;
}) {
  return (
    <Card className="rounded-2xl border-border/60 shadow-sm">
      <CardHeader className="pb-0">
        <CardTitle className="text-base">{title}</CardTitle>
      </CardHeader>
      <CardContent className="pt-2">
        <div className="h-56">
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={data} margin={{ top: 8, right: 8, left: -18, bottom: 0 }}>
              <defs>
                <linearGradient id={`grad-${tooltip}`} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="hsl(152 55% 22%)" stopOpacity={0.35} />
                  <stop offset="100%" stopColor="hsl(152 55% 22%)" stopOpacity={0.02} />
                </linearGradient>
              </defs>
              <XAxis
                dataKey="date"
                tickFormatter={(d: string) => d.slice(5)}
                fontSize={11}
                tickLine={false}
                axisLine={false}
                interval="preserveStartEnd"
              />
              <YAxis fontSize={11} tickLine={false} axisLine={false} allowDecimals={false} />
              <Tooltip
                formatter={(v) => [v, tooltip]}
                labelFormatter={(l) => `Date: ${l}`}
                contentStyle={{ borderRadius: 12, border: '1px solid hsl(36 15% 87%)' }}
              />
              <Area type="monotone" dataKey="count" stroke="hsl(152 55% 22%)" strokeWidth={2} fill={`url(#grad-${tooltip})`} />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}

export function BarChartPane({
  title,
  data,
  tooltip,
}: {
  title: string;
  data: { label: string; value: number }[];
  tooltip: string;
}) {
  return (
    <Card className="rounded-2xl border-border/60 shadow-sm">
      <CardHeader className="pb-0">
        <CardTitle className="text-base">{title}</CardTitle>
      </CardHeader>
      <CardContent className="pt-2">
        <div className="h-56">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={data} margin={{ top: 8, right: 8, left: -18, bottom: 0 }}>
              <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="hsl(36 15% 90%)" />
              <XAxis dataKey="label" fontSize={11} tickLine={false} axisLine={false} interval={0} angle={-20} height={44} textAnchor="end" />
              <YAxis fontSize={11} tickLine={false} axisLine={false} allowDecimals={false} />
              <Tooltip formatter={(v) => [v, tooltip]} contentStyle={{ borderRadius: 12, border: '1px solid hsl(36 15% 87%)' }} />
              <Bar dataKey="value" fill="hsl(152 55% 22%)" radius={[6, 6, 0, 0]} maxBarSize={42} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}
