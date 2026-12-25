import Link from 'next/link';
import { Phone, Mail, MapPin } from 'lucide-react';
import { LogoMark } from '@/components/brand/logo-mark';

const links = [
  { href: '/', label: 'Home' },
  { href: '/properties', label: 'Browse Properties' },
  { href: '/insights', label: 'Market Insights' },
  { href: '/game', label: 'Guess the Price' },
  { href: '/calculator', label: 'Mortgage Calculator' },
  { href: '/about', label: 'About' },
];

export function Footer() {
  return (
    <footer className="border-t border-border/70 bg-card pb-20 md:pb-0">
      <div className="mx-auto grid max-w-6xl gap-10 px-4 py-12 md:grid-cols-3">
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-primary text-primary-foreground">
              <LogoMark className="h-5 w-5" />
            </span>
            <span className="text-xl font-bold text-primary">Menoria</span>
          </div>
          <p className="max-w-xs text-sm leading-relaxed text-muted-foreground">
            Ethiopia&apos;s trusted marketplace for finding homes with a licensed broker — your Menoria broker.
          </p>
        </div>

        <div>
          <h3 className="mb-3 text-sm font-semibold uppercase tracking-wide text-foreground">Explore</h3>
          <ul className="space-y-2">
            {links.map((l) => (
              <li key={l.href}>
                <Link href={l.href} className="text-sm text-muted-foreground transition hover:text-primary">
                  {l.label}
                </Link>
              </li>
            ))}
          </ul>
        </div>

        <div>
          <h3 className="mb-3 text-sm font-semibold uppercase tracking-wide text-foreground">Contact</h3>
          <ul className="space-y-2.5 text-sm text-muted-foreground">
            <li className="flex items-center gap-2">
              <MapPin className="h-4 w-4 text-primary/70" /> Bole Road, Addis Ababa, Ethiopia
            </li>
            <li className="flex items-center gap-2">
              <Phone className="h-4 w-4 text-primary/70" /> Registered users can reach the broker on every listing
            </li>
            <li className="flex items-center gap-2">
              <Mail className="h-4 w-4 text-primary/70" /> hello@menoria.et
            </li>
          </ul>
        </div>
      </div>
      <div className="border-t border-border/70 py-4 text-center text-xs text-muted-foreground">
        © {new Date().getFullYear()} Menoria. Prices shown are asking prices in Ethiopian Birr.
      </div>
    </footer>
  );
}
