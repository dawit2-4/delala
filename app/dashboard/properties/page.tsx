'use client';

import 'leaflet/dist/leaflet.css';

import { useEffect, useState } from 'react';
import { Plus, Pencil, Archive, Loader2, Building2 } from 'lucide-react';
import type { Property, PropertyType, PropertyStatus } from '@/types';
import { propertiesApi, listNeighborhoods } from '@/lib/api';
import { PropertyCard } from '@/components/property/property-card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Switch } from '@/components/ui/switch';
import { formatEtbCompact, propertyTypeLabel, statusLabel } from '@/lib/format';
import { toast } from 'sonner';
import { LocationPicker } from '@/components/map/property-map';

const EMPTY_FORM = {
  title: '',
  description: '',
  priceEtb: '',
  neighborhood: 'Bole',
  propertyType: 'HOUSE' as PropertyType,
  status: 'INACTIVE' as PropertyStatus,
  bedrooms: '0',
  bathrooms: '0',
  areaSqm: '',
  features: '',
  featured: false,
  latitude: '',
  longitude: '',
};

export default function DashboardPropertiesPage() {
  const [properties, setProperties] = useState<Property[]>([]);
  const [loading, setLoading] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<Property | null>(null);
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState(EMPTY_FORM);
  const [imageUrl, setImageUrl] = useState('');
  const [imageFile, setImageFile] = useState<File | null>(null);
  const neighborhoods = listNeighborhoods();

  async function load() {
    setLoading(true);
    try {
      setProperties(await propertiesApi.myProperties());
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not load your properties');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, []);

  function openCreate() {
    setEditing(null);
    setForm(EMPTY_FORM);
    setDialogOpen(true);
  }

  function openEdit(p: Property) {
    setEditing(p);
    setForm({
      title: p.title,
      description: p.description,
      priceEtb: String(p.priceEtb),
      neighborhood: p.neighborhood,
      propertyType: p.propertyType,
      status: p.status,
      bedrooms: String(p.bedrooms),
      bathrooms: String(p.bathrooms),
      areaSqm: String(p.areaSqm),
      features: p.features.join(', '),
      featured: p.featured,
      latitude: p.latitude != null ? String(p.latitude) : '',
      longitude: p.longitude != null ? String(p.longitude) : '',
    });
    setDialogOpen(true);
  }

  async function save() {
    const price = Number(form.priceEtb.replace(/[^\d]/g, ''));
    if (form.title.trim().length < 5 || !price || form.description.trim().length < 20 || !(Number(form.areaSqm) > 0)) {
      toast.error('Title (5+ chars), description (20+ chars), price and area are required.');
      return;
    }
    const hasLat = form.latitude.trim() !== '';
    const hasLng = form.longitude.trim() !== '';
    const latitude = hasLat ? Number(form.latitude) : null;
    const longitude = hasLng ? Number(form.longitude) : null;
    if (hasLat !== hasLng) {
      toast.error('Set both latitude and longitude, or clear the location.');
      return;
    }
    if (
      (latitude !== null && !(latitude >= -90 && latitude <= 90)) ||
      (longitude !== null && !(longitude >= -180 && longitude <= 180))
    ) {
      toast.error('Coordinates out of range: latitude -90 to 90, longitude -180 to 180.');
      return;
    }
    setSaving(true);
    const payload: Partial<Property> = {
      title: form.title.trim(),
      description: form.description.trim(),
      priceEtb: price,
      city: 'Addis Ababa',
      neighborhood: form.neighborhood,
      propertyType: form.propertyType,
      status: form.status,
      bedrooms: Number(form.bedrooms) || 0,
      bathrooms: Number(form.bathrooms) || 0,
      areaSqm: Number(form.areaSqm) || 0,
      features: form.features.split(',').map((f) => f.trim()).filter(Boolean),
      featured: form.featured,
      ...(latitude !== null && longitude !== null
        ? { latitude, longitude }
        : editing && editing.latitude != null
          ? { clearCoordinates: true }
          : {}),
    };
    try {
      let saved: Property;
      if (editing) {
        saved = await propertiesApi.update(editing.id, payload);
        toast.success('Property updated');
      } else {
        saved = await propertiesApi.create(payload);
        toast.success('Property created');
      }
      if (imageFile) {
        await propertiesApi.uploadMediaFile(saved.id, imageFile, saved.media.length);
      } else if (imageUrl.trim()) {
        await propertiesApi.addMediaUrl(saved.id, imageUrl.trim(), saved.media.length);
      }
      setImageFile(null);
      setImageUrl('');
      setDialogOpen(false);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not save the property');
    } finally {
      setSaving(false);
    }
  }

  async function archive(p: Property) {
    try {
      await propertiesApi.update(p.id, { status: 'SOLD' });
      toast.success(`"${p.title}" marked as sold/archived`);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not update the property');
    }
  }

  async function togglePublish(p: Property) {
    const next = p.status === 'AVAILABLE' ? 'INACTIVE' : 'AVAILABLE';
    try {
      await propertiesApi.update(p.id, { status: next });
      toast.success(next === 'AVAILABLE' ? `"${p.title}" published` : `"${p.title}" unpublished (draft)`);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not update the property');
    }
  }

  async function removeProperty(p: Property) {
    if (!window.confirm(`Delete "${p.title}" permanently?`)) return;
    try {
      await propertiesApi.remove(p.id);
      toast.success('Property deleted');
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not delete the property');
    }
  }

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-bold">Properties</h2>
        <Button onClick={openCreate} className="gap-2">
          <Plus className="h-4 w-4" /> New property
        </Button>
      </div>

      {loading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {[...Array(3)].map((_, i) => <Skeleton key={i} className="h-80 rounded-2xl" />)}
        </div>
      ) : properties.length === 0 ? (
        <div className="rounded-2xl border border-dashed border-border bg-card p-12 text-center">
          <Building2 className="mx-auto h-9 w-9 text-muted-foreground/50" />
          <p className="mt-3 text-sm text-muted-foreground">No properties yet — create your first listing.</p>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {properties.map((p) => (
            <div key={p.id} className="relative rounded-2xl">
              <PropertyCard property={p} />
              <div className="mt-2 flex items-center justify-between gap-2 rounded-xl border border-border/60 bg-card px-3 py-2">
                <Badge variant="outline" className="text-[11px]">
                  {propertyTypeLabel(p.propertyType)} · {statusLabel(p.status)} · {formatEtbCompact(p.priceEtb)}
                </Badge>
                <div className="flex gap-1">
                  <Button size="sm" variant="outline" className="h-8 gap-1 px-2" onClick={() => openEdit(p)}>
                    <Pencil className="h-3.5 w-3.5" /> Edit
                  </Button>
                  <Button size="sm" variant="ghost" className="h-8 gap-1 px-2 text-muted-foreground" onClick={() => togglePublish(p)}>
                    {p.status === 'AVAILABLE' ? 'Unpublish' : 'Publish'}
                  </Button>
                  {p.status !== 'SOLD' && (
                    <Button size="sm" variant="ghost" className="h-8 gap-1 px-2 text-muted-foreground" onClick={() => archive(p)}>
                      <Archive className="h-3.5 w-3.5" /> Sold
                    </Button>
                  )}
                  <Button size="sm" variant="ghost" className="h-8 gap-1 px-2 text-destructive" onClick={() => removeProperty(p)}>
                    Delete
                  </Button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="max-h-[85vh] max-w-lg overflow-y-auto rounded-2xl">
          <DialogHeader>
            <DialogTitle>{editing ? 'Edit property' : 'New property'}</DialogTitle>
            <DialogDescription>
              {editing ? 'Update the listing details below.' : 'Fill in the listing details. New listings start as drafts (Inactive) until you publish them.'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-1.5">
              <Label>Title</Label>
              <Input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder="e.g. Spacious 4-Bedroom Villa in Bole" />
            </div>
            <div className="space-y-1.5">
              <Label>Description</Label>
              <Textarea rows={3} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} placeholder="Describe the property…" />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>Price (ETB)</Label>
                <Input inputMode="numeric" value={form.priceEtb} onChange={(e) => setForm({ ...form, priceEtb: e.target.value })} placeholder="8500000" />
              </div>
              <div className="space-y-1.5">
                <Label>Area (m²)</Label>
                <Input inputMode="numeric" value={form.areaSqm} onChange={(e) => setForm({ ...form, areaSqm: e.target.value })} placeholder="180" />
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>Property type</Label>
                <Select value={form.propertyType} onValueChange={(v) => setForm({ ...form, propertyType: v as PropertyType })}>
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    {['HOUSE', 'APARTMENT', 'VILLA', 'CONDOMINIUM', 'LAND'].map((t) => (
                      <SelectItem key={t} value={t}>{propertyTypeLabel(t)}</SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>Status</Label>
                <Select value={form.status} onValueChange={(v) => setForm({ ...form, status: v as PropertyStatus })}>
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    {['INACTIVE', 'AVAILABLE', 'RESERVED', 'SOLD'].map((s) => (
                      <SelectItem key={s} value={s}>{statusLabel(s)}</SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>Neighborhood</Label>
                <Select value={form.neighborhood} onValueChange={(v) => setForm({ ...form, neighborhood: v })}>
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    {neighborhoods.map((n) => <SelectItem key={n} value={n}>{n}</SelectItem>)}
                  </SelectContent>
                </Select>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label>Beds</Label>
                  <Input inputMode="numeric" value={form.bedrooms} onChange={(e) => setForm({ ...form, bedrooms: e.target.value })} />
                </div>
                <div className="space-y-1.5">
                  <Label>Baths</Label>
                  <Input inputMode="numeric" value={form.bathrooms} onChange={(e) => setForm({ ...form, bathrooms: e.target.value })} />
                </div>
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>Features (comma separated)</Label>
              <Input value={form.features} onChange={(e) => setForm({ ...form, features: e.target.value })} placeholder="Parking, Garden, Security" />
            </div>
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <Label>Map location (optional)</Label>
                {(form.latitude || form.longitude) && (
                  <button
                    type="button"
                    className="text-xs font-medium text-primary hover:underline"
                    onClick={() => setForm({ ...form, latitude: '', longitude: '' })}
                  >
                    Clear location
                  </button>
                )}
              </div>
              <LocationPicker
                value={
                  form.latitude.trim() !== '' &&
                  form.longitude.trim() !== '' &&
                  Number.isFinite(Number(form.latitude)) &&
                  Number.isFinite(Number(form.longitude))
                    ? { latitude: Number(form.latitude), longitude: Number(form.longitude) }
                    : null
                }
                onChange={(coords) =>
                  setForm({
                    ...form,
                    latitude: coords.latitude.toFixed(6),
                    longitude: coords.longitude.toFixed(6),
                  })
                }
              />
              <p className="text-xs text-muted-foreground">
                Click the map to drop a pin where the property is. Listings with a pin appear on the
                browse map. Leave empty if you don&apos;t want to share an exact location.
              </p>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label>Latitude</Label>
                  <Input
                    inputMode="decimal"
                    value={form.latitude}
                    onChange={(e) => setForm({ ...form, latitude: e.target.value })}
                    placeholder="9.030000"
                  />
                </div>
                <div className="space-y-1.5">
                  <Label>Longitude</Label>
                  <Input
                    inputMode="decimal"
                    value={form.longitude}
                    onChange={(e) => setForm({ ...form, longitude: e.target.value })}
                    placeholder="38.740000"
                  />
                </div>
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>Property photo (upload)</Label>
              <Input type="file" accept="image/jpeg,image/png,image/webp" onChange={(e) => setImageFile(e.target.files?.[0] ?? null)} />
              <p className="text-xs text-muted-foreground">JPEG/PNG/WebP, max 5 MB. Or paste an image URL below instead.</p>
            </div>
            <div className="space-y-1.5">
              <Label>Image URL (alternative)</Label>
              <Input value={imageUrl} onChange={(e) => setImageUrl(e.target.value)} placeholder="https://…" />
            </div>
            <label className="flex items-center justify-between rounded-xl border border-border/60 px-4 py-3">
              <span className="text-sm font-medium">Feature on homepage</span>
              <Switch checked={form.featured} onCheckedChange={(v) => setForm({ ...form, featured: v })} />
            </label>
            <Button className="w-full" size="lg" onClick={save} disabled={saving}>
              {saving ? <><Loader2 className="mr-2 h-4 w-4 animate-spin" /> Saving…</> : editing ? 'Save changes' : 'Create property'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
