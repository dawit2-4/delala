import type { Metadata } from 'next';
import { MortgageCalculator } from '@/components/calculator/mortgage-calculator';

export const metadata: Metadata = {
  title: 'Mortgage Calculator — Menoria',
  description:
    'Estimate your monthly mortgage payment in Ethiopian Birr: home price, down payment, interest rate and term.',
};

export default function CalculatorPage() {
  return (
    <div className="mx-auto max-w-4xl px-4 py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-bold sm:text-3xl">Mortgage Calculator</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Work out what a home would cost you each month. Adjust the price, down payment, rate and
          term — the estimate updates as you type.
        </p>
      </div>
      <MortgageCalculator hideHeading />
    </div>
  );
}
