import type { Metadata } from 'next';
import { MortgageCalculator } from '@/components/calculator/mortgage-calculator';

export const metadata: Metadata = {
  title: 'Mortgage Calculator — EpraHouses',
  description:
    'Estimate your monthly mortgage payment in Ethiopian Birr with Ethiopian bank presets: down payment, interest rate and term.',
};

export default function CalculatorPage() {
  return (
    <div className="mx-auto max-w-4xl px-4 py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-bold sm:text-3xl">Mortgage Calculator</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Work out what a home would cost you each month, with presets based on Ethiopian bank
          terms (down payment, rate, term). Adjust anything — the estimate updates as you type.
        </p>
      </div>
      <MortgageCalculator hideHeading />
    </div>
  );
}
