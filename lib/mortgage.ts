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

  const { monthlyPaymentEtb } = calculateMortgage(input);
  const monthlyRate = input.annualRatePercent / 100 / 12;
  let balance = input.priceEtb - input.downPaymentEtb;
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
