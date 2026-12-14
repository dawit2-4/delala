import Link from 'next/link';
import { Phone, Mail, MapPin, Facebook, Instagram, Youtube, KeyRound } from 'lucide-react';

const links = [
  { href: '/', label: 'Home' },
  { href: '/properties', label: 'Browse Properties' },
  { href: '/insights', label: 'Market Insights' },
  { href: '/game', label: 'Guess the Price' },
  { href: '/about', label: 'About' },
];

export function Footer() {
  return (
    <footer className="border-t border-border/70 bg-card pb-20 md:pb-0">
      <div className="mx-auto grid max-w-6xl gap-10 px-4 py-12 md:grid-cols-3">
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-primary text-primary-foreground">
              <KeyRound className="h-5 w-5" />
            </span>
            <span className="text-xl font-bold text-primary">Delala</span>
          </div>
          <p className="max-w-xs text-sm leading-relaxed text-muted-foreground">
            Ethiopia&apos;s trusted marketplace for finding homes with a licensed broker — your Delala.
          </p>
          <div className="flex gap-3 pt-1">
            {[Facebook, Instagram, Youtube].map((Icon, i) => (
              <a
                key={i}
                href="#"
                aria-label="Social media"
                className="flex h-9 w-9 items-center justify-center rounded-full border border-border text-muted-foreground transition hover:border-primary hover:text-primary"
              >
                <Icon className="h-4 w-4" />
              </a>
            ))}
          </div>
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
              <Mail className="h-4 w-4 text-primary/70" /> hello@delala.et
            </li>
          </ul>
        </div>
      </div>
      <div className="border-t border-border/70 py-4 text-center text-xs text-muted-foreground">
        © {new Date().getFullYear()} Delala. Demo listings shown for illustration only.
      </div>
    </footer>
  );
}
