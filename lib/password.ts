// Strong-password policy, mirrored from the backend
// (backend-go/internal/application/services/password_policy.go):
// at least 10 characters and at least 3 of
// {lowercase, uppercase, digit, symbol}. Keep the two in sync.

export interface PasswordCheck {
  label: string;
  ok: boolean;
}

export function passwordChecks(password: string): PasswordCheck[] {
  const hasLower = /[a-z]/.test(password);
  const hasUpper = /[A-Z]/.test(password);
  const hasDigit = /\d/.test(password);
  const hasSymbol = /[^A-Za-z0-9]/.test(password);
  const classes = [hasLower, hasUpper, hasDigit, hasSymbol].filter(Boolean).length;
  return [
    { label: 'At least 10 characters', ok: password.length >= 10 },
    { label: 'Lowercase letter', ok: hasLower },
    { label: 'Uppercase letter', ok: hasUpper },
    { label: 'Number', ok: hasDigit },
    { label: 'Symbol (e.g. ! @ #)', ok: hasSymbol },
    { label: 'At least 3 of the 4 types above', ok: classes >= 3 },
  ];
}

export function isStrongPassword(password: string): boolean {
  if (password.length < 10 || password.length > 72) return false;
  const classes = [/[a-z]/, /[A-Z]/, /\d/, /[^A-Za-z0-9]/].filter((re) => re.test(password)).length;
  return classes >= 3;
}

export const STRONG_PASSWORD_MESSAGE =
  'Use at least 10 characters with at least 3 of: lowercase, uppercase, numbers, symbols.';

/** 0 (empty) to 4 (strong), for the strength meter. */
export function passwordStrength(password: string): number {
  if (!password) return 0;
  let score = 0;
  if (password.length >= 10) score += 1;
  if (password.length >= 14) score += 1;
  const classes = [/[a-z]/, /[A-Z]/, /\d/, /[^A-Za-z0-9]/].filter((re) => re.test(password)).length;
  if (classes >= 3) score += 1;
  if (classes === 4) score += 1;
  return Math.min(score, 4);
}

const LOWER = 'abcdefghjkmnpqrstuvwxyz';
const UPPER = 'ABCDEFGHJKMNPQRSTUVWXYZ';
const DIGITS = '23456789';
const SYMBOLS = '!@#$%^&*-_=+';

function randomIndex(max: number): number {
  const buf = new Uint32Array(1);
  // Rejection sampling to avoid modulo bias.
  const limit = Math.floor(0xffffffff / max) * max;
  let value: number;
  do {
    crypto.getRandomValues(buf);
    value = buf[0];
  } while (value >= limit);
  return value % max;
}

function pick(chars: string): string {
  return chars[randomIndex(chars.length)];
}

/**
 * Generates a strong password (18 chars, all four character classes)
 * using crypto.getRandomValues — the same idea as a browser's
 * "suggest strong password", generated locally and never sent anywhere
 * except the normal registration/reset request.
 */
export function generateStrongPassword(length = 18): string {
  const all = LOWER + UPPER + DIGITS + SYMBOLS;
  const chars = [pick(LOWER), pick(UPPER), pick(DIGITS), pick(SYMBOLS)];
  while (chars.length < length) chars.push(pick(all));
  // Fisher-Yates shuffle so the guaranteed classes aren't up front.
  for (let i = chars.length - 1; i > 0; i--) {
    const j = randomIndex(i + 1);
    [chars[i], chars[j]] = [chars[j], chars[i]];
  }
  return chars.join('');
}
