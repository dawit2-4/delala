'use client';

import { useState } from 'react';
import { Check, Copy, Dices, Eye, EyeOff, X } from 'lucide-react';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { generateStrongPassword, passwordChecks, passwordStrength } from '@/lib/password';
import { toast } from 'sonner';

const STRENGTH_LABELS = ['', 'Weak', 'Fair', 'Good', 'Strong'];
const STRENGTH_COLORS = ['bg-muted', 'bg-red-500', 'bg-amber-500', 'bg-lime-500', 'bg-green-600'];

interface PasswordFieldProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  autoComplete?: string;
  /** Show strength meter + checklist + generator (for NEW passwords). */
  showStrength?: boolean;
  id?: string;
}

/**
 * Password input with show/hide, and for new passwords a strength meter,
 * requirement checklist, and a "Generate strong password" button.
 */
export function PasswordField({
  value,
  onChange,
  placeholder,
  autoComplete = 'new-password',
  showStrength = false,
  id,
}: PasswordFieldProps) {
  const [visible, setVisible] = useState(false);
  const strength = passwordStrength(value);
  const checks = passwordChecks(value);

  function generate() {
    const generated = generateStrongPassword();
    onChange(generated);
    setVisible(true);
    toast.success('Strong password generated', {
      description: 'Save it in your password manager — copy it before continuing.',
    });
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      toast.success('Password copied');
    } catch {
      toast.error('Could not copy — select and copy it manually.');
    }
  }

  return (
    <div className="space-y-2">
      <div className="relative">
        <Input
          id={id}
          type={visible ? 'text' : 'password'}
          placeholder={placeholder ?? 'At least 10 characters'}
          autoComplete={autoComplete}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          className="pr-20"
        />
        <div className="absolute inset-y-0 right-1 flex items-center gap-0.5">
          {value && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="h-8 w-8"
              onClick={copy}
              aria-label="Copy password"
              title="Copy password"
            >
              <Copy className="h-4 w-4" />
            </Button>
          )}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            onClick={() => setVisible((v) => !v)}
            aria-label={visible ? 'Hide password' : 'Show password'}
            title={visible ? 'Hide password' : 'Show password'}
          >
            {visible ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
          </Button>
        </div>
      </div>

      {showStrength && (
        <>
          <div className="flex items-center gap-2">
            <div className="flex flex-1 gap-1" aria-hidden>
              {[1, 2, 3, 4].map((bar) => (
                <span
                  key={bar}
                  className={cn(
                    'h-1.5 flex-1 rounded-full transition-colors',
                    strength >= bar ? STRENGTH_COLORS[strength] : 'bg-muted',
                  )}
                />
              ))}
            </div>
            <span className="w-12 text-right text-xs text-muted-foreground">
              {value ? STRENGTH_LABELS[strength] : ''}
            </span>
          </div>
          <ul className="grid grid-cols-1 gap-x-3 gap-y-0.5 text-xs sm:grid-cols-2">
            {checks.map((check) => (
              <li
                key={check.label}
                className={cn(
                  'flex items-center gap-1.5',
                  check.ok ? 'text-green-700 dark:text-green-400' : 'text-muted-foreground',
                )}
              >
                {check.ok ? <Check className="h-3.5 w-3.5 shrink-0" /> : <X className="h-3.5 w-3.5 shrink-0" />}
                {check.label}
              </li>
            ))}
          </ul>
          <Button type="button" variant="outline" size="sm" className="w-full" onClick={generate}>
            <Dices className="mr-2 h-4 w-4" /> Generate strong password
          </Button>
        </>
      )}
    </div>
  );
}
