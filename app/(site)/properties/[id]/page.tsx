'use client';

import 'leaflet/dist/leaflet.css';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useParams } from 'next/navigation';
import { Phone, MessageCircle, Lock, Send, Heart, LogIn, MapPin, ExternalLink } from 'lucide-react';
import { propertiesApi, contactApi, inquiriesApi, trackPropertyView } from '@/lib/api';
import type { Property, BrokerContact } from '@/types';
import { PropertyGallery, PropertySummaryRow, PropertyMeta } from '@/components/property/property-gallery';
import { PropertyCard } from '@/components/property/property-card';
import { useAuth } from '@/lib/auth-context';
import { formatEtb } from '@/lib/format';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { Skeleton } from '@/components/ui/skeleton';
import { Separator } from '@/components/ui/separator';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { toast } from 'sonner';
import { PropertyMiniMap } from '@/components/map/property-map';
import { MortgageCalculator } from '@/components/calculator/mortgage-calculator';

export default function PropertyDetailPage() {
  const params = useParams<{ id: string }>();
  const { user, loading: authLoading } = useAuth();
  const [property, setProperty] = useState<Property | null>(null);
  const [similar, setSimilar] = useState<Property[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);
  const [contact, setContact] = useState<BrokerContact | null>(null);
  const [revealOpen, setRevealOpen] = useState(false);
  const [inquiryOpen, setInquiryOpen] = useState(false);
  const [message, setMessage] = useState('');
  const [sending, setSending] = useState(false);

  useEffect(() => {
    setLoading(true);
    propertiesApi
      .get(params.id)
      .then(async (p) => {
        setProperty(p);
        trackPropertyView(p.id);
        const sim = await propertiesApi.similar(p.id).catch(() => []);
        setSimilar(sim.filter((x) => x.id !== p.id).slice(0, 3));
      })
      .catch(() => setError(true))
      .finally(() => setLoading(false));
  }, [params.id]);

  async function handleContactClick() {
    if (!user) {
      setRevealOpen(true);
      return;
    }
    try {
      if (!property?.brokerId) throw new Error('Broker contact is not available for this listing yet.');
      const c = await contactApi.revealBroker(property.brokerId);
      await contactApi.recordEvent('PHONE_REVEAL', property.id);
      setContact(c);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not reveal broker contact');
    }
  }

  async function handleWhatsApp() {
    if (!contact) return;
    await contactApi.whatsappClick(property!.id);
    window.open(`https://wa.me/${contact.whatsapp}`, '_blank');
  }

  async function submitInquiry() {
    if (message.trim().length < 10) {
      toast.error('Please write at least 10 characters so the broker can help you.');
      return;
    }
    setSending(true);
    try {
      await inquiriesApi.submit({ propertyId: property!.id, message: message.trim() });
      setInquiryOpen(false);
      setMessage('');
      toast.success('Inquiry sent', { description: 'The broker will get back to you soon.' });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not send your inquiry. Please try again.');
    } finally {
      setSending(false);
    }
  }

  if (loading) {
    return (
      <div className="mx-auto max-w-6xl space-y-4 px-4 py-8">
        <Skeleton className="aspect-[16/10] rounded-2xl" />
        <Skeleton className="h-8 w-3/4" />
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          {[...Array(4)].map((_, i) => <Skeleton key={i} className="h-20 rounded-xl" />)}
        </div>
      </div>
    );
  }

  if (error || !property) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-20 text-center">
        <h1 className="text-2xl font-bold">Property not found</h1>
        <p className="mt-2 text-muted-foreground">This listing may have been removed.</p>
        <Button asChild className="mt-6">
          <Link href="/properties">Back to browse</Link>
        </Button>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-6xl px-4 py-6 md:py-8">
      <PropertyGallery property={property} />

      <div className="mt-6 grid gap-8 lg:grid-cols-[1fr_340px]">
        <div className="space-y-6">
          <div className="animate-fade-up space-y-3">
            <PropertyMeta property={property} />
            <h1 className="text-2xl font-bold sm:text-3xl">{property.title}</h1>
            <p className="text-3xl font-bold text-primary">{formatEtb(property.priceEtb)}</p>
          </div>

          <PropertySummaryRow property={property} />

          {property.description?.trim() && (
            <div>
              <h2 className="mb-2 text-lg font-semibold">Description</h2>
              <p className="text-sm leading-relaxed text-muted-foreground sm:text-base">{property.description}</p>
            </div>
          )}

          {typeof property.latitude === 'number' && typeof property.longitude === 'number' && (
            <div>
              <div className="mb-3 flex items-center justify-between gap-3">
                <h2 className="flex items-center gap-2 text-lg font-semibold">
                  <MapPin className="h-5 w-5 text-primary" /> Location
                </h2>
                <a
                  href={`https://www.google.com/maps/search/?api=1&query=${property.latitude},${property.longitude}`}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline"
                >
                  Open in Google Maps <ExternalLink className="h-3.5 w-3.5" />
                </a>
              </div>
              <PropertyMiniMap property={property} />
              <p className="mt-2 text-sm text-muted-foreground">
                {property.neighborhood}, {property.city}
              </p>
            </div>
          )}

          {property.features.length > 0 && (
            <div>
              <h2 className="mb-3 text-lg font-semibold">Features &amp; Amenities</h2>
              <div className="flex flex-wrap gap-2">
                {property.features.map((f) => (
                  <span key={f} className="rounded-full bg-secondary px-3 py-1.5 text-sm text-secondary-foreground">
                    {f}
                  </span>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* Contact card */}
        <aside className="lg:sticky lg:top-24 lg:self-start">
          <div className="rounded-2xl border border-border/60 bg-card p-5 shadow-sm">
            {contact ? (
              <div className="space-y-3 animate-fade-in">
                <div className="flex items-center gap-3">
                  <span className="flex h-11 w-11 items-center justify-center rounded-full bg-primary text-lg font-bold text-primary-foreground">
                    {contact.fullName.charAt(0)}
                  </span>
                  <div>
                    <p className="font-semibold">{contact.fullName}</p>
                    <p className="text-xs text-muted-foreground">Licensed broker · your EpraHouses broker</p>
                  </div>
                </div>
                <Separator />
                <a href={`tel:${contact.phone}`} className="flex items-center justify-center gap-2 rounded-xl bg-primary py-3 font-semibold text-primary-foreground transition hover:bg-primary-dark">
                  <Phone className="h-4 w-4" /> {contact.phone}
                </a>
                <Button variant="outline" className="w-full gap-2 border-primary text-primary hover:bg-accent" onClick={handleWhatsApp}>
                  <MessageCircle className="h-4 w-4" /> Chat on WhatsApp
                </Button>
                <Button variant="secondary" className="w-full gap-2" onClick={() => setInquiryOpen(true)}>
                  <Send className="h-4 w-4" /> Send inquiry
                </Button>
              </div>
            ) : (
              <div className="space-y-3 text-center">
                <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-accent">
                  <Lock className="h-5 w-5 text-primary" />
                </span>
                <h2 className="font-semibold">Contact the broker</h2>
                <p className="text-sm leading-relaxed text-muted-foreground">
                  {authLoading
                    ? 'Checking your account…'
                    : user
                      ? 'Reveal the broker\u2019s phone number and WhatsApp to arrange a viewing.'
                      : 'Registration is required to access the broker\u2019s contact information. It only takes a minute.'}
                </p>
                <Button className="w-full gap-2" size="lg" onClick={handleContactClick} disabled={authLoading}>
                  {authLoading ? 'Please wait…' : user ? <><Phone className="h-4 w-4" /> Show broker contact</> : <><LogIn className="h-4 w-4" /> Log in to see contact</>}
                </Button>
                {!authLoading && !user && (
                  <p className="text-xs text-muted-foreground">
                    New here? <Link href="/register" className="font-semibold text-primary hover:underline">Create a free account</Link>
                  </p>
                )}
              </div>
            )}
          </div>
        </aside>
      </div>

      <div className="mt-12">
        <MortgageCalculator initialPriceEtb={property.priceEtb} />
      </div>

      {similar.length > 0 && (
        <section className="mt-12">
          <h2 className="mb-5 text-xl font-bold sm:text-2xl">Similar Properties</h2>
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {similar.map((p) => <PropertyCard key={p.id} property={p} />)}
          </div>
        </section>
      )}

      {/* Login prompt dialog */}
      <Dialog open={revealOpen} onOpenChange={setRevealOpen}>
        <DialogContent className="max-w-sm rounded-2xl text-center">
          <DialogHeader className="items-center">
            <span className="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-accent">
              <Lock className="h-6 w-6 text-primary" />
            </span>
            <DialogTitle className="text-xl">Registration required</DialogTitle>
            <DialogDescription className="leading-relaxed">
              Broker contact information is protected. Please log in or create a free account to see the
              broker&apos;s phone number and WhatsApp details.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-2">
            <Button asChild size="lg">
              <Link href={`/login?next=/properties/${property.id}`}>Log in</Link>
            </Button>
            <Button asChild variant="outline" size="lg">
              <Link href={`/register?next=/properties/${property.id}`}>Register free</Link>
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* Inquiry dialog */}
      <Dialog open={inquiryOpen} onOpenChange={setInquiryOpen}>
        <DialogContent className="max-w-md rounded-2xl">
          <DialogHeader>
            <DialogTitle>Send an inquiry</DialogTitle>
            <DialogDescription>About: {property.title}</DialogDescription>
          </DialogHeader>
          <Textarea
            rows={4}
            value={message}
            onChange={(e) => setMessage(e.target.value)}
            placeholder="Hi, I'm interested in this property. When can I arrange a viewing?"
          />
          <Button className="w-full gap-2" size="lg" onClick={submitInquiry} disabled={sending || !message.trim()}>
            <Send className="h-4 w-4" /> {sending ? 'Sending…' : 'Send inquiry'}
          </Button>
        </DialogContent>
      </Dialog>
    </div>
  );
}
