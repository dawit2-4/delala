/**
 * Mortgage estimation math (whole ETB). Pure functions, no UI.
 *
 * Standard fixed-rate amortization:
 *   monthly = P * r / (1 - (1 + r)^-n)
 * where P is the loan amount, r the monthly rate and n the number of
 * monthly payments. A 0% rate degenerates to P / n.
 */

export interface MortgageInput {
  /** Home price in whole ETB (> 0). */
  priceEtb: number;
  /** Down payment in whole ETB (>= 0 and < price). */
  downPaymentEtb: number;
  /** Annual interest rate as a percentage, e.g. 15 for 15% (>= 0). */
  annualRatePercent: number;
  /** Loan term in years (1-40). */
  termYears: number;
}

export interface MortgageResult {
  loanAmountEtb: number;
  monthlyPaymentEtb: number;
  totalInterestEtb: number;
  totalCostEtb: number;
  numberOfPayments: number;
}

export interface AmortizationYear {
  year: number;
  /** Principal repaid during this year (whole ETB). */
  principalEtb: number;
  /** Interest paid during this year (whole ETB). */
  interestEtb: number;
  /** Remaining balance at year end (whole ETB). */
  balanceEtb: number;
}

export function validateMortgageInput(input: MortgageInput): string | null {
  if (!Number.isFinite(input.priceEtb) || input.priceEtb <= 0) {
    return 'Home price must be greater than zero.';
  }
  if (!Number.isFinite(input.downPaymentEtb) || input.downPaymentEtb < 0) {
    return 'Down payment cannot be negative.';
  }
  if (input.downPaymentEtb >= input.priceEtb) {
    return 'Down payment must be less than the home price.';
  }
  if (!Number.isFinite(input.annualRatePercent) || input.annualRatePercent < 0) {
    return 'Interest rate cannot be negative.';
  }
  if (!Number.isFinite(input.termYears) || input.termYears < 1 || input.termYears > 40) {
    return 'Term must be between 1 and 40 years.';
  }
  return null;
}

export function calculateMortgage(input: MortgageInput): MortgageResult {
  const error = validateMortgageInput(input);
  if (error) throw new Error(error);

  const loanAmountEtb = input.priceEtb - input.downPaymentEtb;
  const numberOfPayments = Math.round(input.termYears * 12);
  const monthlyRate = input.annualRatePercent / 100 / 12;

  const monthlyPaymentEtb =
    monthlyRate === 0
      ? loanAmountEtb / numberOfPayments
      : (loanAmountEtb * monthlyRate) / (1 - Math.pow(1 + monthlyRate, -numberOfPayments));

  const totalPaid = monthlyPaymentEtb * numberOfPayments;
  return {
    loanAmountEtb: Math.round(loanAmountEtb),
    monthlyPaymentEtb: Math.round(monthlyPaymentEtb),
    totalInterestEtb: Math.round(totalPaid - loanAmountEtb),
    totalCostEtb: Math.round(input.downPaymentEtb + totalPaid),
    numberOfPayments,
  };
}

/** Year-by-year principal/interest split for charting. */
export function amortizationByYear(input: MortgageInput): AmortizationYear[] {
  const error = validateMortgageInput(input);
  if (error) throw new Error(error);

  const monthlyRate = input.annualRatePercent / 100 / 12;
  let balance = input.priceEtb - input.downPaymentEtb;
  // Exact (unrounded) payment so the schedule amortizes to zero;
  // calculateMortgage rounds only for display.
  const numberOfPayments = Math.round(input.termYears * 12);
  const monthlyPaymentEtb =
    monthlyRate === 0
      ? balance / numberOfPayments
      : (balance * monthlyRate) / (1 - Math.pow(1 + monthlyRate, -numberOfPayments));
  const years: AmortizationYear[] = [];
  const totalYears = Math.ceil(input.termYears);

  for (let year = 1; year <= totalYears && balance > 0.5; year++) {
    let principal = 0;
    let interest = 0;
    for (let month = 0; month < 12 && balance > 0.5; month++) {
      const interestPart = balance * monthlyRate;
      const principalPart = Math.min(balance, monthlyPaymentEtb - interestPart);
      interest += interestPart;
      principal += principalPart;
      balance -= principalPart;
    }
    years.push({
      year,
      principalEtb: Math.round(principal),
      interestEtb: Math.round(interest),
      balanceEtb: Math.max(0, Math.round(balance)),
    });
  }
  return years;
}

/**
 * Illustrative Ethiopian mortgage presets, based on publicly reported
 * terms checked December 2026 (see PR/report for sources):
 * - Most banks ask at least 20% down and lend up to 20 years.
 * - Commercial Bank of Ethiopia: 14%/year long-term mortgage since
 *   March 2025; 12%/year for residential condominium schemes
 *   (20/80, 40/60, 10/90).
 * - Many private banks charge near 18%/year; e.g. Awash Bank's
 *   Mortgage Saver scheme expects ~30% equity before lending 70%.
 * These are starting points for estimation only — NOT bank offers.
 * Confirm current rate, fees and eligibility with the bank.
 */
export interface MortgagePreset {
  id: string;
  label: string;
  note: string;
  downPercent: number;
  annualRatePercent: number;
  termYears: number;
}

export const ETHIOPIAN_MORTGAGE_PRESETS: MortgagePreset[] = [
  {
    id: 'cbe-long-term',
    label: 'CBE-style long-term',
    note: '20% down · 14%/yr · 20 years',
    downPercent: 20,
    annualRatePercent: 14,
    termYears: 20,
  },
  {
    id: 'condominium-scheme',
    label: 'Condominium scheme (20/80)',
    note: '20% saved upfront · 12%/yr · 20 years',
    downPercent: 20,
    annualRatePercent: 12,
    termYears: 20,
  },
  {
    id: 'private-bank',
    label: 'Private bank typical',
    note: '30% down · 18%/yr · 20 years',
    downPercent: 30,
    annualRatePercent: 18,
    termYears: 20,
  },
];

/**
 * Rough income a bank may want to see: Ethiopian lenders commonly cap
 * total monthly debt payments around 40% of net salary (reported
 * practice, varies by bank). Illustrative only.
 */
export function requiredMonthlyIncomeEtb(monthlyPaymentEtb: number, maxDebtRatio = 0.4): number {
  if (!Number.isFinite(monthlyPaymentEtb) || monthlyPaymentEtb <= 0 || maxDebtRatio <= 0) return 0;
  return Math.round(monthlyPaymentEtb / maxDebtRatio);
}
