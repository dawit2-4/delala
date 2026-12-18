'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { KeyRound, Loader2 } from 'lucide-react';
import { authApi } from '@/lib/api';
import { useAuth } from '@/lib/auth-context';
import { PasswordField } from '@/components/auth/password-field';
import { isStrongPassword, STRONG_PASSWORD_MESSAGE } from '@/lib/password';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { toast } from 'sonner';

export default function ForgotPasswordPage() {
  const router = useRouter();
  const { user, loading: authLoading } = useAuth();

  // Already logged in: password changes live on the account page.
  useEffect(() => {
    if (!authLoading && user) router.replace('/account');
  }, [authLoading, user, router]);
  const [phone, setPhone] = useState('');
  const [code, setCode] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [step, setStep] = useState<'request' | 'reset'>('request');
  const [submitting, setSubmitting] = useState(false);

  async function requestCode() {
    if (!/^(\+251|0)9\d{8}$/.test(phone.replace(/\s/g, ''))) {
      toast.error('Enter a valid Ethiopian phone number (+2519XXXXXXXX or 09XXXXXXXX)');
      return;
    }
    setSubmitting(true);
    try {
      await authApi.forgotPassword(phone.trim());
      setStep('reset');
      toast.success('If that phone number is registered, a reset code has been sent.');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not request a reset code');
    } finally {
      setSubmitting(false);
    }
  }

  async function reset() {
    if (!code.trim()) {
      toast.error('Enter the reset code you received.');
      return;
    }
    if (!isStrongPassword(newPassword)) {
      toast.error(STRONG_PASSWORD_MESSAGE);
      return;
    }
    setSubmitting(true);
    try {
      await authApi.resetPassword(phone.trim(), code.trim(), newPassword);
      toast.success('Password updated. Please log in.');
      router.push('/login');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not reset your password');
    } finally {
      setSubmitting(false);
    }
  }

  if (authLoading || user) {
    return (
      <div className="mx-auto flex min-h-[70vh] max-w-md items-center justify-center px-4 py-12">
        <Loader2 className="h-8 w-8 animate-spin text-primary" />
      </div>
    );
  }

  return (
    <div className="mx-auto flex min-h-[70vh] max-w-md flex-col justify-center px-4 py-12">
      <div className="rounded-2xl border border-border/60 bg-card p-6 shadow-sm sm:p-8">
        <div className="mb-6 text-center">
          <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-primary text-primary-foreground">
            <KeyRound className="h-6 w-6" />
          </span>
          <h1 className="mt-4 text-2xl font-bold">Reset your password</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {step === 'request'
              ? 'Enter your registered phone number and we will send you a reset code.'
              : 'Enter the code you received and choose a new password.'}
          </p>
        </div>
        <div className="space-y-4">
          <div className="space-y-1.5">
            <Label>Phone number</Label>
            <Input type="tel" placeholder="+251 911 234 567" value={phone}
              onChange={(e) => setPhone(e.target.value)} disabled={step === 'reset'} />
          </div>
          {step === 'reset' && (
            <>
              <div className="space-y-1.5">
                <Label>Reset code</Label>
                <Input placeholder="6-digit code" value={code} onChange={(e) => setCode(e.target.value)} />
              </div>
              <div className="space-y-1.5">
                <Label>New password</Label>
                <PasswordField value={newPassword} onChange={setNewPassword} showStrength />
              </div>
            </>
          )}
          <Button size="lg" className="w-full" disabled={submitting}
            onClick={step === 'request' ? requestCode : reset}>
            {submitting ? <><Loader2 className="mr-2 h-4 w-4 animate-spin" /> Working…</>
              : step === 'request' ? 'Send reset code' : 'Set new password'}
          </Button>
          {step === 'reset' && (
            <Button variant="ghost" className="w-full" onClick={() => setStep('request')}>
              Use a different phone number
            </Button>
          )}
        </div>
        <p className="mt-5 text-center text-sm text-muted-foreground">
          Remembered it? <Link href="/login" className="font-semibold text-primary hover:underline">Log in</Link>
        </p>
      </div>
    </div>
  );
}
