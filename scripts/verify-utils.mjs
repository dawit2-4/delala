#!/usr/bin/env node
/**
 * Verification for pure frontend utils (price input, mortgage math,
 * location catalogue). No frontend test runner is set up in this repo,
 * so this script transpiles the TypeScript modules with the project's
 * own typescript dependency and runs known-value assertions.
 *
 * Run: node scripts/verify-utils.mjs
 */
import assert from 'node:assert';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import ts from 'typescript';

const require = createRequire(import.meta.url);

function loadTsModule(path) {
  const source = readFileSync(new URL(path, import.meta.url), 'utf8');
  const { outputText } = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  });
  const mod = { exports: {} };
  new Function('module', 'exports', 'require', outputText)(mod, mod.exports, require);
  return mod.exports;
}

const price = loadTsModule('../lib/price-input.ts');
const mortgage = loadTsModule('../lib/mortgage.ts');
const locations = loadTsModule('../lib/locations.ts');

let checks = 0;
function eq(actual, expected, label) {
  assert.deepStrictEqual(actual, expected, label);
  checks++;
}

// --- Price input: separators, parsing, paste, caret ---
eq(price.formatPriceInput(5400000), '5,400,000', 'format millions');
eq(price.formatPriceInput(8500000), '8,500,000', 'format 8.5M');
eq(price.formatPriceInput(999), '999', 'format hundreds');
eq(price.formatPriceInput(0), '0', 'format zero');
eq(price.formatPriceInput(null), '', 'format null empty');
eq(price.parsePriceInput('5,400,000'), 5400000, 'parse pasted commas');
eq(price.parsePriceInput('5400000'), 5400000, 'parse plain digits');
eq(price.parsePriceInput('ETB 5,400,000'), 5400000, 'parse with prefix text');
eq(price.parsePriceInput(''), null, 'parse empty null');
eq(price.parsePriceInput('000123'), 123, 'parse leading zeros');
eq(price.parsePriceInput(price.formatPriceInput(12345678)), 12345678, 'round trip');
// Typing "5400000" then inserting a digit at the front keeps caret after it.
eq(price.caretPositionForDigitCount('15,400,000', 1), 1, 'caret after first digit');
eq(price.caretPositionForDigitCount('5,400,000', 4), 5, 'caret skips comma');
eq(price.caretPositionForDigitCount('5,400,000', 0), 0, 'caret start');
eq(price.caretPositionForDigitCount('5,400,000', 99), 9, 'caret clamps to end');

// --- Mortgage math: known values ---
const cbe = mortgage.calculateMortgage({
  priceEtb: 8000000, downPaymentEtb: 1600000, annualRatePercent: 14, termYears: 20,
});
eq(cbe.loanAmountEtb, 6400000, 'CBE preset loan amount (80% of 8M)');
eq(cbe.monthlyPaymentEtb, 79585, 'CBE preset monthly (6.4M, 14%, 20y)');
eq(cbe.numberOfPayments, 240, 'payments count');

const condo = mortgage.calculateMortgage({
  priceEtb: 8000000, downPaymentEtb: 1600000, annualRatePercent: 12, termYears: 20,
});
eq(condo.monthlyPaymentEtb, 70470, 'condominium preset monthly (6.4M, 12%, 20y)');

const priv = mortgage.calculateMortgage({
  priceEtb: 8000000, downPaymentEtb: 2400000, annualRatePercent: 18, termYears: 20,
});
eq(priv.monthlyPaymentEtb, 86425, 'private preset monthly (5.6M, 18%, 20y)');

eq(
  mortgage.calculateMortgage({ priceEtb: 1120000, downPaymentEtb: 1000000, annualRatePercent: 12, termYears: 1 })
    .monthlyPaymentEtb,
  10662,
  'known value: 120k loan, 12%, 1y',
);
eq(
  mortgage.calculateMortgage({ priceEtb: 1200000, downPaymentEtb: 200000, annualRatePercent: 0, termYears: 10 })
    .monthlyPaymentEtb,
  8333,
  'zero rate degenerates to P/n',
);
eq(mortgage.requiredMonthlyIncomeEtb(79585), 198963, 'income at 40% debt cap');
eq(mortgage.ETHIOPIAN_MORTGAGE_PRESETS.length, 3, 'three Ethiopian presets');
eq(
  mortgage.ETHIOPIAN_MORTGAGE_PRESETS.map((p) => [p.downPercent, p.annualRatePercent, p.termYears]),
  [[20, 14, 20], [20, 12, 20], [30, 18, 20]],
  'preset terms',
);
const years = mortgage.amortizationByYear({
  priceEtb: 8000000, downPaymentEtb: 1600000, annualRatePercent: 14, termYears: 20,
});
eq(years.length, 20, 'amortization years');
eq(years[years.length - 1].balanceEtb, 0, 'amortization ends at zero balance');

// --- Location catalogue ---
eq(locations.findLocation('bole')?.name, 'Bole', 'find neighborhood case-insensitive');
eq(locations.findLocation('Hawassa')?.kind, 'city', 'find city');
eq(locations.findLocation('My Custom Area'), null, 'custom text not in catalogue');
eq(locations.searchLocations('bahir')[0]?.name, 'Bahir Dar', 'prefix search');
eq(locations.searchLocations('ቦሌ')[0]?.name, 'Bole', 'Amharic search finds Bole');
eq(locations.findLocation('መገናኛ')?.name, 'Megenagna', 'Amharic exact match');
eq(locations.findLocation('Merkato')?.subCity, 'Addis Ketema', 'sefer sub-city');
assert.ok(locations.ADDIS_NEIGHBORHOODS.length >= 140, 'sefer coverage 140+'); checks++;
assert.ok(locations.ETHIOPIAN_CITIES.length >= 70, 'city coverage 70+'); checks++;
assert.ok(locations.ADDIS_NEIGHBORHOODS.every((o) => o.amharic && o.subCity), 'every sefer has Amharic + sub-city'); checks++;
const seferNames = locations.ADDIS_NEIGHBORHOODS.map((o) => o.name);
eq(new Set(seferNames).size, seferNames.length, 'no duplicate sefers');
assert.ok(locations.searchLocations('k').length > 5, 'substring search returns matches');
checks++;
for (const name of ['Addis Ababa', 'Dire Dawa', 'Mekelle', 'Gondar', 'Hawassa', 'Bahir Dar',
  'Adama', 'Jimma', 'Dessie', 'Jigjiga', 'Shashamane', 'Bishoftu', 'Arba Minch', 'Hosaena',
  'Harar', 'Dilla', 'Nekemte', 'Debre Birhan', 'Asella', 'Kombolcha']) {
  assert.ok(locations.findLocation(name), `city present: ${name}`);
  checks++;
}
for (const name of ['Bole', 'Yeka', 'Kirkos', 'Lideta', 'Arada', 'Addis Ketema', 'Kolfe Keranio',
  'Nifas Silk-Lafto', 'Akaki Kality', 'Gulele', 'Lemi Kura', 'CMC', 'Summit', 'Ayat', 'Lebu',
  'Jemo', 'Gerji', 'Megenagna', 'Piassa', 'Kazanchis', 'Saris', 'Kaliti', 'Tafo', 'Kara', 'Goro',
  'Hayat', 'Alem Bank', 'Bethel', 'Koye Feche']) {
  const found = locations.findLocation(name);
  assert.ok(found && found.city === 'Addis Ababa', `neighborhood present: ${name}`);
  assert.ok(found.latitude > 8.8 && found.latitude < 9.2, `approx latitude: ${name}`);
  checks += 2;
}

console.log(`verify-utils: all ${checks} checks passed`);
