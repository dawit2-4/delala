'use client';

import { Suspense, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { Loader2 } from 'lucide-react';
import { useAuth } from '@/lib/auth-context';
import { Button } from '@/components/ui/button';
import { toast } from 'sonner';

function safeNext(next: string | null): string {
  if (!next || !next.startsWith('/') || next.startsWith('//')) return '/';
  return next;
}

function GoogleCallback() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { loginWithGoogleCode } = useAuth();
  const [error, setError] = useState<string | null>(null);
  const started = useRef(false);

  useEffect(() => {
    // Exchange codes are single-use; guard against React strict-mode
    // double effects burning the code on the first mount.
    if (started.current) return;
    started.current = true;

    const code = searchParams.get('code');
    const next = safeNext(searchParams.get('next'));
    if (!code) {
      setError('Google sign-in did not complete. Please try again.');
      return;
    }
    loginWithGoogleCode(code)
      .then(() => {
        toast.success('Welcome to EpraHouses!');
        router.replace(next);
      })
      .catch((err) => {
        setError(
          err instanceof Error
            ? err.message
            : 'Google sign-in expired. Please try again.',
        );
      });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return (
    <div className="mx-auto flex min-h-[70vh] max-w-md flex-col items-center justify-center px-4 py-12 text-center">
      {error ? (
        <div className="rounded-2xl border border-border/60 bg-card p-8 shadow-sm">
          <h1 className="text-xl font-bold">Google sign-in failed</h1>
          <p className="mt-2 text-sm text-muted-foreground">{error}</p>
          <Button asChild size="lg" className="mt-6 w-full">
            <Link href="/login">Back to log in</Link>
          </Button>
        </div>
      ) : (
        <>
          <Loader2 className="h-8 w-8 animate-spin text-primary" />
          <p className="mt-4 text-sm text-muted-foreground">Finishing Google sign-in…</p>
        </>
      )}
    </div>
  );
}

export default function GoogleCallbackPage() {
  return (
    <Suspense>
      <GoogleCallback />
    </Suspense>
  );
}
