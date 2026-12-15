'use client';

import { useEffect, useState, useRef } from 'react';
import Link from 'next/link';
import { Trophy, Gamepad2, LogIn, Sparkles, Loader2, MapPin, BedDouble, Maximize, CalendarClock } from 'lucide-react';
import type { Property, GameGuess, LeaderboardEntry } from '@/types';
import { ApiError, gameApi } from '@/lib/api';
import { useAuth } from '@/lib/auth-context';
import { MediaPlaceholder } from '@/components/property/media-placeholder';
import { Skeleton } from '@/components/ui/skeleton';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { formatEtb } from '@/lib/format';
import { cn } from '@/lib/utils';
import { toast } from 'sonner';

type Phase = 'guessing' | 'revealed';

export default function GamePage() {
  const { user, loading: authLoading } = useAuth();
  const [round, setRound] = useState<{ roundId: string; property: Property } | null>(null);
  const [phase, setPhase] = useState<Phase>('guessing');
  const [guessInput, setGuessInput] = useState('');
  const [result, setResult] = useState<GameGuess | null>(null);
  const [leaderboard, setLeaderboard] = useState<LeaderboardEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  async function loadRound() {
    setLoading(true);
    setPhase('guessing');
    setResult(null);
    setGuessInput('');
    try {
      const r = await gameApi.currentRound();
      setRound(r);
      // One guess per daily round: if they already played today, show
      // their result instead of a form that would only conflict.
      const history = await gameApi.myGuesses().catch(() => [] as GameGuess[]);
      const played = history.find((g) => g.roundId === r.roundId);
      if (played) {
        setResult(played);
        setPhase('revealed');
      }
      setLeaderboard(await gameApi.leaderboard());
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) {
        // No published property to build a round from yet — a friendly
        // empty state, not an error.
        setRound(null);
        setLeaderboard(await gameApi.leaderboard().catch(() => [] as LeaderboardEntry[]));
      } else {
        toast.error('Could not load the game round');
      }
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    if (authLoading) return;
    if (!user) { setLoading(false); return; }
    loadRound();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user, authLoading]);

  async function submitGuess() {
    const value = Number(guessInput.replace(/[^\d]/g, ''));
    if (!value || !round) return;
    setSubmitting(true);
    try {
      const g = await gameApi.guess(round.roundId, round.property.id, value);
      setResult(g);
      setPhase('revealed');
      setLeaderboard(await gameApi.leaderboard());
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        // Already guessed this round (e.g. in another tab): reveal the
        // recorded result instead of leaving a dead form.
        const history = await gameApi.myGuesses().catch(() => [] as GameGuess[]);
        const played = history.find((g) => g.roundId === round.roundId);
        if (played) {
          setResult(played);
          setPhase('revealed');
          setLeaderboard(await gameApi.leaderboard().catch(() => leaderboard));
        } else {
          toast.error('You have already guessed for this round');
        }
      } else {
        toast.error('Could not submit your guess', {
          description: err instanceof Error ? err.message : 'Try again.',
        });
      }
    } finally {
      setSubmitting(false);
    }
  }

  const accuracy = result && result.actualEtb > 0
    ? Math.max(0, Math.round(100 - (Math.abs(result.guessedEtb - result.actualEtb) / result.actualEtb) * 100))
    : 0;

  return (
    <div className="mx-auto max-w-4xl px-4 py-8">
      <header className="mb-8 text-center">
        <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-primary text-primary-foreground">
          <Gamepad2 className="h-6 w-6" />
        </span>
        <h1 className="mt-4 text-2xl font-bold sm:text-3xl">Guess the House Price</h1>
        <p className="mx-auto mt-2 max-w-md text-sm text-muted-foreground">
          A quick game using real listings. How well do you know the Addis market? The closer your guess,
          the more points you earn.
        </p>
      </header>

      {loading || authLoading ? (
        <Skeleton className="mx-auto aspect-[16/10] w-full max-w-2xl rounded-2xl" />
      ) : !user ? (
        <div className="mx-auto max-w-md rounded-2xl border border-border/60 bg-card p-8 text-center">
          <LogIn className="mx-auto h-8 w-8 text-primary" />
          <h2 className="mt-3 font-semibold">Log in to play</h2>
          <p className="mt-1 text-sm text-muted-foreground">
            The game is for registered members — scores are saved to the leaderboard.
          </p>
          <div className="mt-5 flex justify-center gap-3">
            <Button asChild><Link href="/login?next=/game">Log in</Link></Button>
            <Button asChild variant="outline"><Link href="/register?next=/game">Register</Link></Button>
          </div>
          {leaderboard.length > 0 && <LeaderboardCard entries={leaderboard} className="mt-8 text-left" />}
        </div>
      ) : !round ? (
        <div className="rounded-2xl border border-dashed border-border bg-card p-10 text-center text-sm text-muted-foreground">
          No properties are available for a round right now. Please check back soon.
        </div>
      ) : (
        <div className="grid gap-8 md:grid-cols-[1fr_280px]">
          <div className="space-y-4">
            <div className="overflow-hidden rounded-2xl border border-border/60 bg-card shadow-sm">
              {!round.property.media[0] || round.property.media[0].url.startsWith('gradient:') ? (
                <MediaPlaceholder seed={round.property.title} className="aspect-[16/10] w-full" />
              ) : (
                // eslint-disable-next-line @next/next/no-img-element
                <img src={round.property.media[0]?.url} alt={round.property.title} className="aspect-[16/10] w-full object-cover" />
              )}
              <div className="space-y-1 p-5">
                <h2 className="text-lg font-bold">{round.property.title}</h2>
                <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
                  <span className="inline-flex items-center gap-1"><MapPin className="h-4 w-4 text-primary" /> {round.property.neighborhood}, {round.property.city}</span>
                  {round.property.bedrooms > 0 && <span className="inline-flex items-center gap-1"><BedDouble className="h-4 w-4 text-primary" /> {round.property.bedrooms} bed</span>}
                  <span className="inline-flex items-center gap-1"><Maximize className="h-4 w-4 text-primary" /> {round.property.areaSqm} m²</span>
                </div>
              </div>
            </div>

            {phase === 'guessing' ? (
              <div className="space-y-3">
                <div className="flex gap-2">
                  <Input
                    ref={inputRef}
                    value={guessInput}
                    onChange={(e) => setGuessInput(e.target.value)}
                    onKeyDown={(e) => e.key === 'Enter' && submitGuess()}
                    inputMode="numeric"
                    placeholder="Your guess in ETB, e.g. 12,500,000"
                    className="h-12 bg-card text-base"
                  />
                  <Button size="lg" onClick={submitGuess} disabled={submitting || !guessInput} className="gap-2">
                    {submitting ? <Loader2 className="h-4 w-4 animate-spin" /> : <Sparkles className="h-4 w-4" />}
                    Guess
                  </Button>
                </div>
                <p className="text-xs text-muted-foreground">
                  Guess the full asking price in Ethiopian Birr. One guess per day.
                </p>
              </div>
            ) : (
              result && (
                <div className="animate-fade-up space-y-4 rounded-2xl border border-border/60 bg-card p-6">
                  <div className="grid gap-3 sm:grid-cols-2">
                    <div className="rounded-xl bg-secondary p-4 text-center">
                      <p className="text-xs uppercase tracking-wide text-muted-foreground">Your guess</p>
                      <p className="mt-1 text-lg font-bold">{formatEtb(result.guessedEtb)}</p>
                    </div>
                    <div className="rounded-xl bg-accent p-4 text-center">
                      <p className="text-xs uppercase tracking-wide text-muted-foreground">Asking price</p>
                      <p className="mt-1 text-lg font-bold text-primary">{formatEtb(result.actualEtb)}</p>
                    </div>
                  </div>
                  <div className="text-center">
                    <p className="text-4xl font-bold text-primary">{result.points} pts</p>
                    <p className="mt-1 text-sm text-muted-foreground">
                      You were {accuracy}% accurate.
                      {result.points >= 800 ? ' Incredible — you know this market!' : result.points >= 400 ? ' Solid guess.' : ' The market is full of surprises!'}
                    </p>
                  </div>
                  <p className="flex items-center justify-center gap-2 text-center text-sm text-muted-foreground">
                    <CalendarClock className="h-4 w-4 text-primary" />
                    That&apos;s today&apos;s round — a new property arrives tomorrow.
                  </p>
                  <div className="flex gap-2">
                    <Button asChild variant="outline" className="flex-1">
                      <a href="#leaderboard">View leaderboard</a>
                    </Button>
                    <Button asChild className="flex-1">
                      <Link href="/properties">Browse properties</Link>
                    </Button>
                  </div>
                </div>
              )
            )}
          </div>

          <LeaderboardCard entries={leaderboard} />
        </div>
      )}
    </div>
  );
}

function LeaderboardCard({ entries, className }: { entries: LeaderboardEntry[]; className?: string }) {
  return (
    <div id="leaderboard" className={cn('scroll-mt-24 rounded-2xl border border-border/60 bg-card p-5 shadow-sm', className)}>
      <h3 className="flex items-center gap-2 font-bold">
        <Trophy className="h-5 w-5 text-warning" /> Leaderboard
      </h3>
      {entries.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">No scores yet — be the first!</p>
      ) : (
        <ol className="mt-4 space-y-2">
          {entries.map((e, i) => (
            <li key={`${e.name}-${i}`} className="flex items-center justify-between text-sm">
              <span className="flex items-center gap-2">
                <span className={cn(
                  'flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold',
                  i === 0 ? 'bg-warning/20 text-warning' : 'bg-secondary text-muted-foreground',
                )}>
                  {i + 1}
                </span>
                {e.name}
              </span>
              <span className="flex items-center gap-2">
                <span className="text-xs text-muted-foreground">{e.guesses} g.</span>
                <span className="font-bold text-primary">{e.points} pts</span>
              </span>
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}
