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
import {
  amortizationByYear,
  calculateMortgage,
  requiredMonthlyIncomeEtb,
  validateMortgageInput,
  ETHIOPIAN_MORTGAGE_PRESETS,
} from '@/lib/mortgage';
import { PriceInput } from '@/components/ui/price-input';
import { cn } from '@/lib/utils';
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
 * Shared mortgage estimator in Ethiopian context. Defaults and presets
 * reflect publicly reported Ethiopian bank terms (most banks: at least
 * 20% down, up to 20 years; CBE 14%/yr since March 2025, condominium
 * schemes 12%/yr, many private banks near 18%/yr) — illustrative
 * starting points only, not any bank's offer. See lib/mortgage.ts.
 */
export function MortgageCalculator({ initialPriceEtb, hideHeading }: MortgageCalculatorProps) {
  const [price, setPrice] = useState<number | null>(initialPriceEtb ?? 8000000);
  const [downPercent, setDownPercent] = useState(20);
  const [rate, setRate] = useState('14');
  const [termYears, setTermYears] = useState(20);
  const [activePreset, setActivePreset] = useState<string | null>('cbe-long-term');

  const priceEtb = price ?? 0;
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

      <div className="mb-5">
        <p className="mb-2 text-xs font-medium text-muted-foreground">
          Ethiopian bank presets (illustrative — confirm current terms with your bank)
        </p>
        <div className="flex gap-2 overflow-x-auto pb-1 [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
          {ETHIOPIAN_MORTGAGE_PRESETS.map((preset) => (
            <button
              key={preset.id}
              type="button"
              aria-pressed={activePreset === preset.id}
              onClick={() => {
                setActivePreset(preset.id);
                setDownPercent(preset.downPercent);
                setRate(String(preset.annualRatePercent));
                setTermYears(preset.termYears);
              }}
              className={cn(
                'min-h-[44px] shrink-0 rounded-xl border px-3 py-2 text-left transition',
                activePreset === preset.id
                  ? 'border-primary bg-accent'
                  : 'border-border bg-background hover:border-primary/40',
              )}
            >
              <span className="block text-sm font-semibold">{preset.label}</span>
              <span className="block text-xs text-muted-foreground">{preset.note}</span>
            </button>
          ))}
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        <div className="space-y-5">
          <div className="space-y-1.5">
            <Label htmlFor="mortgage-price">Home price (ETB)</Label>
            <PriceInput
              id="mortgage-price"
              value={price}
              onChange={setPrice}
              placeholder="8,000,000"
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
              onValueChange={([v]) => {
                setDownPercent(v);
                setActivePreset(null);
              }}
              aria-label="Down payment percentage"
            />
            <PriceInput
              aria-label="Down payment amount (ETB)"
              value={downPaymentEtb || null}
              placeholder="Down payment (ETB)"
              onChange={(v) => {
                setActivePreset(null);
                if (priceEtb > 0) {
                  setDownPercent(Math.max(0, Math.min(95, Math.round(((v ?? 0) / priceEtb) * 100))));
                }
              }}
            />
            <p className="text-xs text-muted-foreground">
              Most Ethiopian banks ask for at least 20% down; some saver schemes expect around 30%.
            </p>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1.5">
              <Label htmlFor="mortgage-rate">Interest rate (% / year)</Label>
              <Input
                id="mortgage-rate"
                inputMode="decimal"
                value={rate}
                onChange={(e) => { setRate(e.target.value); setActivePreset(null); }}
                placeholder="14"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="mortgage-term">Term (years)</Label>
              <Input
                id="mortgage-term"
                inputMode="numeric"
                value={termYears}
                min={1}
                max={30}
                onChange={(e) => { setTermYears(Math.max(0, Math.min(30, Number(e.target.value) || 0))); setActivePreset(null); }}
              />
            </div>
          </div>
          <Slider
            value={[termYears]}
            min={1}
            max={30}
            step={1}
            onValueChange={([v]) => { setTermYears(v); setActivePreset(null); }}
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
                <p className="mt-2 text-xs text-muted-foreground">
                  Banks commonly cap repayments near 40% of net salary — that suggests a monthly
                  income around {formatEtb(requiredMonthlyIncomeEtb(result.monthlyPaymentEtb))} for
                  this payment (illustrative).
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

      <div className="mt-5 space-y-2 text-xs leading-relaxed text-muted-foreground">
        <p>
          How it usually works in Ethiopia: you save the down payment first (at least 20% at most
          banks), the bank finances the rest against the house title deed, and approval depends on
          your income. Most banks lend for up to 20 years. Diaspora loans are often repaid in
          foreign currency. Condominium schemes (20/80, 40/60) run through CBE at lower rates.
        </p>
        <p>
          Estimate only — presets are illustrative, based on publicly reported terms, and exclude
          bank fees, insurance, valuation and registration costs. Rates and eligibility change;
          confirm the current offer with your bank (e.g. CBE, Awash, Dashen) before committing.
        </p>
      </div>
    </section>
  );
}
