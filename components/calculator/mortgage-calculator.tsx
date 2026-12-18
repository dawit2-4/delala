'use client';

import { useMemo, useState } from 'react';
import { Calculator } from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { amortizationByYear, calculateMortgage, validateMortgageInput } from '@/lib/mortgage';
import { formatEtb, formatEtbCompact } from '@/lib/format';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Slider } from '@/components/ui/slider';

interface MortgageCalculatorProps {
  /** Prefill the home price (e.g. from a property detail page). */
  initialPriceEtb?: number;
  /** Hide the section heading when the page already provides one. */
  hideHeading?: boolean;
}

/**
 * Shared mortgage estimator. Defaults (30% down, 15% rate, 20 years) are
 * editable assumptions for illustration, not any specific bank's terms.
 */
export function MortgageCalculator({ initialPriceEtb, hideHeading }: MortgageCalculatorProps) {
  const [price, setPrice] = useState(String(initialPriceEtb ?? 8000000));
  const [downPercent, setDownPercent] = useState(30);
  const [rate, setRate] = useState('15');
  const [termYears, setTermYears] = useState(20);

  const priceEtb = Number(price.replace(/[^\d]/g, '')) || 0;
  const downPaymentEtb = Math.round((priceEtb * downPercent) / 100);
  const annualRatePercent = Number(rate) || 0;
  const input = useMemo(
    () => ({ priceEtb, downPaymentEtb, annualRatePercent, termYears }),
    [priceEtb, downPaymentEtb, annualRatePercent, termYears],
  );
  const error = validateMortgageInput(input);
  const result = useMemo(() => (error ? null : calculateMortgage(input)), [error, input]);
  const chartData = useMemo(
    () =>
      error
        ? []
        : amortizationByYear(input).map((y) => ({
            year: `Y${y.year}`,
            Principal: y.principalEtb,
            Interest: y.interestEtb,
          })),
    [error, input],
  );

  return (
    <section className="rounded-2xl border border-border/60 bg-card p-5 shadow-sm sm:p-6">
      {!hideHeading && (
        <div className="mb-5 flex items-center gap-3">
          <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-accent">
            <Calculator className="h-5 w-5 text-primary" />
          </span>
          <div>
            <h2 className="text-lg font-semibold">Mortgage calculator</h2>
            <p className="text-xs text-muted-foreground">
              Estimate a monthly payment. Defaults are assumptions — adjust them to your bank&apos;s terms.
            </p>
          </div>
        </div>
      )}

      <div className="grid gap-6 md:grid-cols-2">
        <div className="space-y-5">
          <div className="space-y-1.5">
            <Label htmlFor="mortgage-price">Home price (ETB)</Label>
            <Input
              id="mortgage-price"
              inputMode="numeric"
              value={price}
              onChange={(e) => setPrice(e.target.value)}
              placeholder="8000000"
            />
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <Label>Down payment</Label>
              <span className="text-sm font-medium">
                {downPercent}% · {formatEtb(downPaymentEtb)}
              </span>
            </div>
            <Slider
              value={[downPercent]}
              min={0}
              max={90}
              step={1}
              onValueChange={([v]) => setDownPercent(v)}
              aria-label="Down payment percentage"
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1.5">
              <Label htmlFor="mortgage-rate">Interest rate (% / year)</Label>
              <Input
                id="mortgage-rate"
                inputMode="decimal"
                value={rate}
                onChange={(e) => setRate(e.target.value)}
                placeholder="15"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="mortgage-term">Term (years)</Label>
              <Input
                id="mortgage-term"
                inputMode="numeric"
                value={termYears}
                min={1}
                max={40}
                onChange={(e) => setTermYears(Math.max(0, Math.min(40, Number(e.target.value) || 0)))}
              />
            </div>
          </div>
          <Slider
            value={[termYears]}
            min={1}
            max={40}
            step={1}
            onValueChange={([v]) => setTermYears(v)}
            aria-label="Loan term in years"
          />
        </div>

        <div>
          {error || !result ? (
            <div className="flex h-full items-center justify-center rounded-xl border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
              {error ?? 'Enter a price to see your estimate.'}
            </div>
          ) : (
            <div className="space-y-4">
              <div className="rounded-xl bg-accent p-4 text-center">
                <p className="text-xs uppercase tracking-wide text-muted-foreground">Monthly payment</p>
                <p className="mt-1 text-3xl font-bold text-primary">{formatEtb(result.monthlyPaymentEtb)}</p>
                <p className="mt-1 text-xs text-muted-foreground">
                  {result.numberOfPayments} payments over {termYears} years
                </p>
              </div>
              <dl className="grid grid-cols-3 gap-3 text-center">
                <div className="rounded-xl bg-secondary p-3">
                  <dt className="text-[11px] uppercase tracking-wide text-muted-foreground">Loan amount</dt>
                  <dd className="mt-1 text-sm font-semibold">{formatEtbCompact(result.loanAmountEtb)}</dd>
                </div>
                <div className="rounded-xl bg-secondary p-3">
                  <dt className="text-[11px] uppercase tracking-wide text-muted-foreground">Total interest</dt>
                  <dd className="mt-1 text-sm font-semibold">{formatEtbCompact(result.totalInterestEtb)}</dd>
                </div>
                <div className="rounded-xl bg-secondary p-3">
                  <dt className="text-[11px] uppercase tracking-wide text-muted-foreground">Total cost</dt>
                  <dd className="mt-1 text-sm font-semibold">{formatEtbCompact(result.totalCostEtb)}</dd>
                </div>
              </dl>
            </div>
          )}
        </div>
      </div>

      {chartData.length > 0 && (
        <div className="mt-6">
          <h3 className="mb-2 text-sm font-semibold">Principal vs interest by year</h3>
          <div className="h-52">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={chartData} margin={{ top: 4, right: 8, bottom: 0, left: 8 }}>
                <CartesianGrid strokeDasharray="3 3" vertical={false} />
                <XAxis dataKey="year" tick={{ fontSize: 11 }} interval="preserveStartEnd" />
                <YAxis
                  tick={{ fontSize: 11 }}
                  tickFormatter={(v: number) => formatEtbCompact(v).replace('ETB ', '')}
                  width={56}
                />
                <Tooltip formatter={(value: number, name: string) => [formatEtb(value), name]} />
                <Legend wrapperStyle={{ fontSize: 12 }} />
                <Bar dataKey="Principal" stackId="a" fill="hsl(152 55% 22%)" />
                <Bar dataKey="Interest" stackId="a" fill="hsl(36 80% 55%)" />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      )}

      <p className="mt-5 text-xs leading-relaxed text-muted-foreground">
        Estimate only. Actual bank rates, fees, insurance and approval terms vary — confirm the
        final figures with your bank before committing.
      </p>
    </section>
  );
}
