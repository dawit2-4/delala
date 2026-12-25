'use client';

import * as React from 'react';
import { Check, ChevronDown, MapPin, Plus, X } from 'lucide-react';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';
import { searchLocations, type LocationOption } from '@/lib/locations';

interface LocationComboboxProps {
  id?: string;
  /** Current text (a catalogue name or free-text custom location). */
  value: string;
  /** Called on every keystroke / clear with the raw text. */
  onChange: (text: string) => void;
  /** Called when a known place is picked from the list. */
  onSelect?: (option: LocationOption) => void;
  options: LocationOption[];
  placeholder?: string;
  className?: string;
  inputClassName?: string;
  /** Show a clear (×) button when there is text. Default true. */
  clearable?: boolean;
  'aria-label'?: string;
}

/**
 * Searchable location picker: type to filter Ethiopian cities / Addis
 * sefers (English or Amharic — ቦሌ finds Bole), tap to pick, or choose
 * "Use '<text>' as custom location" to enter your own place name if it
 * is not listed. The option list scrolls smoothly on mobile (momentum
 * scrolling, contained overscroll, 44px touch targets), renders at most
 * MAX_RENDERED rows for performance, and supports arrow keys / Enter /
 * Escape.
 */

const MAX_RENDERED = 80;
export function LocationCombobox({
  id,
  value,
  onChange,
  onSelect,
  options,
  placeholder,
  className,
  inputClassName,
  clearable = true,
  'aria-label': ariaLabel,
}: LocationComboboxProps) {
  const [open, setOpen] = React.useState(false);
  const [highlight, setHighlight] = React.useState(-1);
  const rootRef = React.useRef<HTMLDivElement>(null);
  const listRef = React.useRef<HTMLUListElement>(null);
  const listId = React.useId();

  // While the text exactly matches a picked place, show the full list so
  // the user can switch; otherwise filter by what they typed.
  const exact = options.some(
    (o) =>
      o.name.toLowerCase() === value.trim().toLowerCase() ||
      o.amharic === value.trim(),
  );
  const allResults = React.useMemo(
    () => searchLocations(exact ? '' : value, options),
    [value, options, exact],
  );
  const results = allResults.slice(0, MAX_RENDERED);
  const trimmed = value.trim();
  // Offer the typed text as a custom place whenever it is not already a
  // catalogue entry, so users can always choose their own sefer name.
  const showCustom = trimmed.length > 0 && !exact;
  const itemCount = results.length + (showCustom ? 1 : 0);

  React.useEffect(() => {
    if (!open) return;
    function onPointerDown(e: PointerEvent) {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) setOpen(false);
    }
    document.addEventListener('pointerdown', onPointerDown);
    return () => document.removeEventListener('pointerdown', onPointerDown);
  }, [open]);

  React.useEffect(() => {
    if (highlight < 0 || !listRef.current) return;
    listRef.current
      .querySelector(`[data-index="${highlight}"]`)
      ?.scrollIntoView({ block: 'nearest' });
  }, [highlight]);

  function pick(option: LocationOption) {
    onChange(option.name);
    onSelect?.(option);
    setOpen(false);
    setHighlight(-1);
  }

  function pickCustom() {
    onChange(trimmed);
    setOpen(false);
    setHighlight(-1);
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (!open) {
        setOpen(true);
        return;
      }
      const delta = e.key === 'ArrowDown' ? 1 : -1;
      setHighlight((h) => {
        const next = h + delta;
        if (next < 0) return itemCount - 1;
        if (next >= itemCount) return 0;
        return next;
      });
    } else if (e.key === 'Enter' && open && highlight >= 0) {
      e.preventDefault();
      if (highlight < results.length && results[highlight]) pick(results[highlight]);
      else if (showCustom) pickCustom();
    } else if (e.key === 'Escape' && open) {
      e.preventDefault();
      setOpen(false);
      setHighlight(-1);
    }
  }

  let lastKind: string | null = null;

  return (
    <div ref={rootRef} className={cn('relative', className)}>
      <MapPin className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
      <Input
        id={id}
        role="combobox"
        aria-expanded={open}
        aria-controls={listId}
        aria-activedescendant={highlight >= 0 ? `${listId}-${highlight}` : undefined}
        aria-autocomplete="list"
        aria-label={ariaLabel}
        autoComplete="off"
        value={value}
        placeholder={placeholder}
        className={cn('pl-9 pr-16', inputClassName)}
        onFocus={() => setOpen(true)}
        onChange={(e) => {
          onChange(e.target.value);
          setOpen(true);
          setHighlight(-1);
        }}
        onKeyDown={handleKeyDown}
      />
      <span className="absolute right-1 top-1/2 flex -translate-y-1/2 items-center">
        {clearable && value && (
          <button
            type="button"
            aria-label="Clear location"
            className="flex h-11 w-9 items-center justify-center rounded-md text-muted-foreground hover:text-foreground"
            onClick={() => {
              onChange('');
              setHighlight(-1);
            }}
          >
            <X className="h-4 w-4" />
          </button>
        )}
        <button
          type="button"
          aria-label="Show locations"
          tabIndex={-1}
          className="flex h-11 w-8 items-center justify-center rounded-md text-muted-foreground"
          onClick={() => setOpen((o) => !o)}
        >
          <ChevronDown className={cn('h-4 w-4 transition-transform', open && 'rotate-180')} />
        </button>
      </span>

      {open && (
        <ul
          ref={listRef}
          id={listId}
          role="listbox"
          aria-label={ariaLabel ?? 'Locations'}
          className="absolute left-0 right-0 top-full z-50 mt-1 max-h-[min(55dvh,20rem)] touch-pan-y overflow-y-auto overscroll-contain rounded-xl border border-border bg-popover p-1 text-popover-foreground shadow-lg [-webkit-overflow-scrolling:touch]"
        >
          {results.length === 0 && !showCustom && (
            <li className="px-3 py-3 text-sm text-muted-foreground">
              No matching place — type your own sefer name.
            </li>
          )}
          {results.map((option, index) => {
            const showGroup = option.kind !== lastKind;
            lastKind = option.kind;
            const selected = option.name.toLowerCase() === value.trim().toLowerCase();
            return (
              <React.Fragment key={`${option.kind}-${option.name}`}>
                {showGroup && (
                  <li
                    aria-hidden
                    className="px-3 pb-1 pt-2 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground"
                  >
                    {option.kind === 'neighborhood' ? 'Addis Ababa neighborhoods' : 'Cities'}
                  </li>
                )}
                <li
                  id={`${listId}-${index}`}
                  data-index={index}
                  role="option"
                  aria-selected={selected}
                  className={cn(
                    'flex min-h-[44px] cursor-pointer items-center justify-between gap-2 rounded-lg px-3 py-2 text-sm',
                    index === highlight && 'bg-accent text-accent-foreground',
                    selected && 'font-semibold text-primary',
                  )}
                  onMouseEnter={() => setHighlight(index)}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => pick(option)}
                >
                  <span>
                    {option.name}
                    <span className="text-muted-foreground"> · {option.amharic}</span>
                    {option.kind === 'neighborhood' && option.subCity && (
                      <span className="text-muted-foreground"> · {option.subCity}</span>
                    )}
                  </span>
                  {selected && <Check className="h-4 w-4 shrink-0" />}
                </li>
              </React.Fragment>
            );
          })}
          {allResults.length > results.length && (
            <li aria-hidden className="px-3 py-2 text-xs text-muted-foreground">
              Showing first {results.length} of {allResults.length} — keep typing to narrow down.
            </li>
          )}
          {showCustom && (
            <li
              id={`${listId}-${results.length}`}
              data-index={results.length}
              role="option"
              aria-selected={false}
              className={cn(
                'flex min-h-[44px] cursor-pointer items-center gap-2 rounded-lg border-t border-border px-3 py-2 text-sm font-medium text-primary',
                highlight === results.length && 'bg-accent',
              )}
              onMouseEnter={() => setHighlight(results.length)}
              onMouseDown={(e) => e.preventDefault()}
              onClick={pickCustom}
            >
              <Plus className="h-4 w-4 shrink-0" />
              <span>
                Use &ldquo;{trimmed}&rdquo; as custom location
                <span className="block text-xs font-normal text-muted-foreground">
                  Your sefer is not listed? Add it exactly as typed.
                </span>
              </span>
            </li>
          )}
        </ul>
      )}
    </div>
  );
}
