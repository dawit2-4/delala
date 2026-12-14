import Link from 'next/link';
import { KeyRound, ShieldCheck, HeartHandshake, Smartphone, MapPin } from 'lucide-react';
import { Button } from '@/components/ui/button';

export default function AboutPage() {
  return (
    <div className="mx-auto max-w-3xl px-4 py-12">
      <div className="text-center">
        <span className="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-primary text-primary-foreground">
          <KeyRound className="h-7 w-7" />
        </span>
        <h1 className="mt-5 text-3xl font-bold sm:text-4xl">About Delala</h1>
        <p className="mx-auto mt-4 max-w-xl text-base leading-relaxed text-muted-foreground">
          In Ethiopia, a <em>delala</em> is the trusted broker who knows every home and every
          neighborhood. Delala brings that tradition online — one place where buyers browse real
          listings and reach a professional broker safely.
        </p>
      </div>

      <div className="mt-12 grid gap-5 sm:grid-cols-3">
        {[
          { icon: ShieldCheck, title: 'Trust first', text: 'Listings are managed personally by the broker. Contact details stay protected until you register.' },
          { icon: HeartHandshake, title: 'Human help', text: 'Viewings, negotiation, and paperwork are guided by a real person — not a faceless portal.' },
          { icon: Smartphone, title: 'Built for mobile', text: 'Fast and light on data, designed for the way Ethiopia browses — on the phone.' },
        ].map((c) => (
          <div key={c.title} className="rounded-2xl border border-border/60 bg-card p-5 text-center shadow-sm">
            <c.icon className="mx-auto h-8 w-8 text-primary" strokeWidth={1.75} />
            <h2 className="mt-3 font-semibold">{c.title}</h2>
            <p className="mt-1.5 text-sm leading-relaxed text-muted-foreground">{c.text}</p>
          </div>
        ))}
      </div>

      <div className="mt-12 rounded-2xl bg-primary px-6 py-10 text-center text-primary-foreground">
        <MapPin className="mx-auto h-8 w-8" />
        <h2 className="mt-3 text-xl font-bold">Serving Addis Ababa and beyond</h2>
        <p className="mx-auto mt-2 max-w-md text-sm leading-relaxed text-white/80">
          From Bole to Ayat, Megenagna to Lebu — we cover the neighborhoods families actually want to
          live in. Prices are always shown in Ethiopian Birr.
        </p>
        <Button asChild size="lg" className="mt-6 bg-white text-primary hover:bg-white/90">
          <Link href="/properties">Start browsing</Link>
        </Button>
      </div>

      <p className="mt-10 text-center text-xs leading-relaxed text-muted-foreground">
        Demo notice: listings marked &quot;Demo&quot; are sample properties created to illustrate the
        marketplace and are not real offers.
      </p>
    </div>
  );
}
