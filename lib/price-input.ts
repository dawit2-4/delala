/**
 * Whole-ETB price input helpers: thousands separators while typing
 * (5,400,000), parsing back to a raw number, paste-with-commas support.
 * Pure functions so they can be verified by scripts/verify-utils.mjs.
 */

/** Parse user text ("5,400,000", "5400000", "ETB 5.4M" digits only) to whole ETB. */
export function parsePriceInput(text: string): number | null {
  const digits = text.replace(/[^\d]/g, '').replace(/^0+(?=\d)/, '');
  if (!digits) return null;
  const value = Number(digits);
  return Number.isFinite(value) ? value : null;
}

/** Format a whole-ETB amount with thousands separators; empty for null. */
export function formatPriceInput(value: number | null | undefined): string {
  if (value == null || !Number.isFinite(value)) return '';
  return new Intl.NumberFormat('en-US').format(Math.round(Math.abs(value)));
}

/** Count digits in a string (for caret preservation across reformatting). */
export function countDigits(text: string): number {
  return (text.match(/\d/g) ?? []).length;
}

/**
 * Caret index in `formatted` that sits just after the `digitsBefore`-th
 * digit — keeps the cursor sane when commas appear/disappear while typing.
 */
export function caretPositionForDigitCount(formatted: string, digitsBefore: number): number {
  if (digitsBefore <= 0) return 0;
  let seen = 0;
  for (let i = 0; i < formatted.length; i++) {
    if (/\d/.test(formatted[i])) {
      seen++;
      if (seen === digitsBefore) return i + 1;
    }
  }
  return formatted.length;
}
