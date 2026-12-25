'use client';

import * as React from 'react';
import { Input } from '@/components/ui/input';
import {
  caretPositionForDigitCount,
  countDigits,
  formatPriceInput,
  parsePriceInput,
} from '@/lib/price-input';

interface PriceInputProps
  extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'value' | 'onChange' | 'type'> {
  /** Whole ETB, or null when empty. */
  value: number | null;
  onChange: (value: number | null) => void;
}

/**
 * ETB amount input showing thousands separators while typing
 * (5,400,000). Reports the raw whole-ETB number; pasting text with
 * commas works; the caret stays next to the digit being edited.
 */
export function PriceInput({ value, onChange, ...props }: PriceInputProps) {
  const [display, setDisplay] = React.useState(() => formatPriceInput(value));
  const inputRef = React.useRef<HTMLInputElement>(null);
  const pendingCaret = React.useRef<number | null>(null);

  // Sync when the value changes from outside (edit form load, clear, preset).
  React.useEffect(() => {
    if (parsePriceInput(display) !== value) {
      setDisplay(formatPriceInput(value));
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [value]);

  React.useLayoutEffect(() => {
    if (pendingCaret.current != null && inputRef.current) {
      const pos = pendingCaret.current;
      pendingCaret.current = null;
      try {
        inputRef.current.setSelectionRange(pos, pos);
      } catch {
        // Some mobile browsers reject selection APIs on numeric inputs.
      }
    }
  }, [display]);

  function handleChange(e: React.ChangeEvent<HTMLInputElement>) {
    const raw = e.target.value;
    const caret = e.target.selectionStart ?? raw.length;
    const digitsBeforeCaret = countDigits(raw.slice(0, caret));
    const parsed = parsePriceInput(raw);
    const formatted = formatPriceInput(parsed);
    pendingCaret.current = caretPositionForDigitCount(formatted, digitsBeforeCaret);
    setDisplay(formatted);
    onChange(parsed);
  }

  return (
    <Input
      {...props}
      ref={inputRef}
      type="text"
      inputMode="numeric"
      autoComplete="off"
      value={display}
      onChange={handleChange}
    />
  );
}
