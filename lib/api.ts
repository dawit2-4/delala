import type {
  Property,
  PropertyFilters,
  User,
  PaginatedProperties,
  Inquiry,
  InquiryStatus,
  BrokerContact,
  MarketObservation,
  GameGuess,
  LeaderboardEntry,
  TrackingEventType,
} from '@/types';
import { ADDIS_NEIGHBORHOODS } from '@/lib/locations';

// ---------------------------------------------------------------------------
// EpraHouses API client — talks to the Go backend (backend-go) only.
// There is no demo/mock fallback: if the backend is unreachable or returns an
// error, callers see a real error and render their error state.
//
// Base URL: NEXT_PUBLIC_API_URL, e.g. http://localhost:8080/api/v1
// (a trailing "/api" is upgraded to "/api/v1" for older env files).
// Money: priceEtb / guessedEtb / actualEtb / minPrice / maxPrice are whole ETB
// on the wire in both directions (the backend stores cents internally).
// Roles: backend DELALA is presented as BROKER in the UI; SUPER_ADMIN is admin.
// ---------------------------------------------------------------------------

function resolveBaseUrl(): string {
  const raw = (process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080/api/v1').replace(/\/+$/, '');
  return raw.endsWith('/api') ? `${raw}/v1` : raw;
}

export const API_BASE_URL = resolveBaseUrl();

const TOKEN_KEY = 'delala_access_token';
const REFRESH_TOKEN_KEY = 'delala_refresh_token';

function getAccessToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem(TOKEN_KEY);
}

function getRefreshToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

function setTokens(accessToken: string, refreshToken: string): void {
  if (typeof window === 'undefined') return;
  localStorage.setItem(TOKEN_KEY, accessToken);
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
}

function clearTokens(): void {
  if (typeof window === 'undefined') return;
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);
}

export function hasSession(): boolean {
  return Boolean(getAccessToken() || getRefreshToken());
}

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

// Single-flight refresh so parallel 401s share one refresh request.
let refreshInFlight: Promise<boolean> | null = null;

function refreshAccessToken(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  refreshInFlight = (async () => {
    const refreshToken = getRefreshToken();
    if (!refreshToken) return false;
    try {
      const res = await fetch(`${API_BASE_URL}/auth/refresh`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refreshToken }),
      });
      if (!res.ok) return false;
      const data = await res.json();
      if (!data.accessToken) return false;
      setTokens(data.accessToken, data.refreshToken ?? refreshToken);
      return true;
    } catch {
      return false;
    } finally {
      refreshInFlight = null;
    }
  })();
  return refreshInFlight;
}

async function parseError(res: Response): Promise<ApiError> {
  const body = await res.json().catch(() => null);
  const message =
    (body && (body.message || body.error)) || `Request failed (${res.status})`;
  return new ApiError(res.status, message);
}

async function apiFetch<T>(path: string, init?: RequestInit, retry = true): Promise<T> {
  const isFormData = typeof FormData !== 'undefined' && init?.body instanceof FormData;
  const headers: Record<string, string> = {
    ...(isFormData ? {} : { 'Content-Type': 'application/json' }),
    ...((init?.headers as Record<string, string>) ?? {}),
  };
  const accessToken = getAccessToken();
  if (accessToken) headers.Authorization = `Bearer ${accessToken}`;

  let res: Response;
  try {
    res = await fetch(`${API_BASE_URL}${path}`, { ...init, headers });
  } catch {
    throw new ApiError(0, 'Cannot reach the EpraHouses server. Check that the backend is running.');
  }

  if (res.status === 401 && retry && accessToken && getRefreshToken() && !path.startsWith('/auth/')) {
    if (await refreshAccessToken()) {
      return apiFetch<T>(path, init, false);
    }
    clearTokens();
    throw new ApiError(401, 'Session expired. Please log in again.');
  }

  if (!res.ok) throw await parseError(res);
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

// --- DTO mapping ------------------------------------------------------------

interface BackendMedia { id: string; type?: string; mediaType?: string; url?: string; mediaUrl?: string }
interface BackendProperty {
  id: string; brokerId?: string; title: string; description: string;
  priceEtb: number; city: string; neighborhood: string; location?: string;
  propertyType: Property['propertyType']; status: string;
  bedrooms?: number; bathrooms?: number; areaSqm?: number; parkingSpaces?: number;
  latitude?: number | null; longitude?: number | null;
  features?: string[] | null; media?: BackendMedia[] | null;
  isFeatured?: boolean; views?: number; viewsCount?: number;
  listedAt?: string; createdAt?: string; isDemo?: boolean;
}

function mapProperty(b: BackendProperty): Property {
  return {
    id: b.id,
    brokerId: b.brokerId,
    title: b.title,
    description: b.description,
    priceEtb: b.priceEtb,
    city: b.city,
    neighborhood: b.neighborhood,
    location: b.location,
    propertyType: b.propertyType,
    status: (b.status === 'ACTIVE' ? 'AVAILABLE' : b.status) as Property['status'],
    bedrooms: b.bedrooms ?? 0,
    bathrooms: b.bathrooms ?? 0,
    areaSqm: b.areaSqm ?? 0,
    parkingSpaces: b.parkingSpaces ?? 0,
    latitude: b.latitude ?? null,
    longitude: b.longitude ?? null,
    features: b.features ?? [],
    media: (b.media ?? []).map((m) => {
      const raw = m.url ?? m.mediaUrl ?? '';
      // Local uploads are served by the backend at /uploads/... (root-relative);
      // resolve them against the backend origin, not the frontend origin.
      const url = raw.startsWith('/uploads/')
        ? `${API_BASE_URL.replace(/\/api\/v1$/, '')}${raw}`
        : raw;
      return { id: m.id, type: ((m.type ?? m.mediaType ?? 'IMAGE') as 'IMAGE' | 'VIDEO'), url };
    }),
    featured: Boolean(b.isFeatured),
    views: b.views ?? b.viewsCount ?? 0,
    listedAt: b.listedAt ?? b.createdAt ?? new Date(0).toISOString(),
    isDemo: Boolean(b.isDemo),
  };
}

interface BackendUser {
  id: string; fullName: string; phoneNumber: string; email?: string | null;
  role: string; createdAt: string; hasPassword?: boolean; googleLinked?: boolean;
}

function mapUser(b: BackendUser): User {
  return {
    id: b.id,
    fullName: b.fullName,
    phone: b.phoneNumber,
    email: b.email ?? undefined,
    role: b.role === 'DELALA' ? 'BROKER' : (b.role as User['role']),
    createdAt: b.createdAt,
    isDemo: false,
    hasPassword: b.hasPassword ?? true,
    googleLinked: b.googleLinked ?? false,
  };
}

interface BackendInquiry {
  id: string; propertyId: string; propertyTitle?: string; customerId: string;
  customerName?: string; customerPhone?: string; message: string;
  status: string; createdAt: string; isDemo?: boolean;
}

function mapInquiry(b: BackendInquiry): Inquiry {
  return {
    id: b.id,
    propertyId: b.propertyId,
    propertyTitle: b.propertyTitle ?? '',
    customerId: b.customerId,
    customerName: b.customerName ?? '',
    customerPhone: b.customerPhone ?? '',
    message: b.message,
    status: b.status as InquiryStatus,
    createdAt: b.createdAt,
    isDemo: Boolean(b.isDemo),
  };
}

function itemsOf<T>(data: { items?: T[] | null } | T[]): T[] {
  if (Array.isArray(data)) return data;
  return data.items ?? [];
}

// --- Properties -------------------------------------------------------------

export const propertiesApi = {
  async list(filters: PropertyFilters = {}, page = 1, pageSize = 6): Promise<PaginatedProperties> {
    const params = new URLSearchParams();
    if (filters.q) params.set('q', filters.q);
    if (filters.propertyType && filters.propertyType !== 'ALL') params.set('propertyType', filters.propertyType);
    if (filters.minPrice) params.set('minPrice', String(Math.round(filters.minPrice)));
    if (filters.maxPrice) params.set('maxPrice', String(Math.round(filters.maxPrice)));
    if (filters.bedrooms !== undefined) params.set('bedrooms', String(filters.bedrooms));
    if (filters.bathrooms !== undefined) params.set('bathrooms', String(filters.bathrooms));
    if (filters.neighborhood) params.set('neighborhood', filters.neighborhood);
    if (filters.city) params.set('city', filters.city);
    if (filters.sort) params.set('sort', filters.sort);
    // Public listing: never ask the backend for unpublished stock. 'ALL' means
    // "no status filter" and the backend defaults to AVAILABLE.
    if (filters.status && filters.status !== 'ALL') params.set('status', filters.status);
    params.set('page', String(page));
    params.set('pageSize', String(pageSize));
    const data = await apiFetch<{ items: BackendProperty[]; total: number; page: number; pageSize: number }>(
      `/properties?${params.toString()}`,
    );
    return {
      items: itemsOf(data).map(mapProperty),
      total: data.total ?? itemsOf(data).length,
      page: data.page ?? page,
      pageSize: data.pageSize ?? pageSize,
    };
  },

  async featured(): Promise<Property[]> {
    const data = await apiFetch<{ items: BackendProperty[] }>('/properties/featured');
    return itemsOf(data).map(mapProperty);
  },

  async get(id: string): Promise<Property> {
    return mapProperty(await apiFetch<BackendProperty>(`/properties/${encodeURIComponent(id)}`));
  },

  async similar(id: string): Promise<Property[]> {
    const data = await apiFetch<{ items: BackendProperty[] }>(`/properties/${encodeURIComponent(id)}/similar`);
    return itemsOf(data).map(mapProperty);
  },

  async create(payload: Partial<Property>): Promise<Property> {
    const data = await apiFetch<BackendProperty>('/properties', {
      method: 'POST',
      body: JSON.stringify({
        title: payload.title ?? '',
        description: payload.description ?? '',
        propertyType: payload.propertyType ?? 'HOUSE',
        priceEtb: Math.round(payload.priceEtb ?? 0),
        currency: 'ETB',
        location: payload.location ?? payload.neighborhood ?? payload.city ?? 'Addis Ababa',
        neighborhood: payload.neighborhood ?? '',
        city: payload.city ?? 'Addis Ababa',
        areaSqm: payload.areaSqm ?? 0,
        bedrooms: payload.bedrooms ?? 0,
        bathrooms: payload.bathrooms ?? 0,
        parkingSpaces: payload.parkingSpaces ?? 0,
        ...(payload.latitude != null && payload.longitude != null
          ? { latitude: payload.latitude, longitude: payload.longitude }
          : {}),
        status: payload.status ?? 'INACTIVE',
        isFeatured: payload.featured ?? false,
        features: payload.features ?? [],
      }),
    });
    return mapProperty(data);
  },

  async update(id: string, payload: Partial<Property>): Promise<Property> {
    const body: Record<string, unknown> = {};
    if (payload.title !== undefined) body.title = payload.title;
    if (payload.description !== undefined) body.description = payload.description;
    if (payload.priceEtb !== undefined) body.priceEtb = Math.round(payload.priceEtb);
    if (payload.propertyType !== undefined) body.propertyType = payload.propertyType;
    if (payload.status !== undefined) body.status = payload.status;
    if (payload.featured !== undefined) body.isFeatured = payload.featured;
    if (payload.features !== undefined) body.features = payload.features;
    if (payload.bedrooms !== undefined) body.bedrooms = payload.bedrooms;
    if (payload.bathrooms !== undefined) body.bathrooms = payload.bathrooms;
    if (payload.areaSqm !== undefined) body.areaSqm = payload.areaSqm;
    if (payload.parkingSpaces !== undefined) body.parkingSpaces = payload.parkingSpaces;
    if (payload.city !== undefined) body.city = payload.city;
    if (payload.neighborhood !== undefined) body.neighborhood = payload.neighborhood;
    if (payload.location !== undefined) body.location = payload.location;
    if (payload.clearCoordinates) {
      body.clearCoordinates = true;
    } else if (payload.latitude != null && payload.longitude != null) {
      body.latitude = payload.latitude;
      body.longitude = payload.longitude;
    }
    const data = await apiFetch<BackendProperty>(`/properties/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    });
    return mapProperty(data);
  },

  async remove(id: string): Promise<void> {
    await apiFetch(`/properties/${encodeURIComponent(id)}`, { method: 'DELETE' });
  },

  async myProperties(): Promise<Property[]> {
    const data = await apiFetch<{ items: BackendProperty[] }>('/properties/my?page=1&pageSize=100');
    return itemsOf(data).map(mapProperty);
  },

  async incrementViews(id: string): Promise<void> {
    await apiFetch(`/properties/${encodeURIComponent(id)}/views`, { method: 'POST' }).catch(() => undefined);
  },

  /** Attach an image by URL (JSON media endpoint). */
  async addMediaUrl(propertyId: string, url: string, displayOrder = 0): Promise<void> {
    await apiFetch('/properties/media', {
      method: 'POST',
      body: JSON.stringify({ propertyId, mediaType: 'IMAGE', mediaUrl: url, displayOrder }),
    });
  },

  /** Upload an image file (multipart endpoint; local-disk or Cloudinary server-side). */
  async uploadMediaFile(propertyId: string, file: File, displayOrder = 0): Promise<void> {
    const form = new FormData();
    form.append('file', file);
    form.append('propertyId', propertyId);
    form.append('displayOrder', String(displayOrder));
    await apiFetch('/properties/media/upload', { method: 'POST', body: form });
  },

  async deleteMedia(propertyId: string, mediaId: string): Promise<void> {
    await apiFetch(`/properties/${encodeURIComponent(propertyId)}/media/${encodeURIComponent(mediaId)}`, {
      method: 'DELETE',
    });
  },
};

// --- Auth -------------------------------------------------------------------

export const authApi = {
  async me(): Promise<User | null> {
    if (!hasSession()) return null;
    try {
      return mapUser(await apiFetch<BackendUser>('/auth/me'));
    } catch {
      return null;
    }
  },

  async login(phone: string, password: string): Promise<User> {
    const data = await apiFetch<{ accessToken: string; refreshToken: string; user: BackendUser }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ phoneNumber: phone, password }),
    });
    setTokens(data.accessToken, data.refreshToken);
    return mapUser(data.user);
  },

  async register(payload: {
    fullName: string; phone: string; email?: string; password: string; role?: 'CUSTOMER' | 'BROKER';
  }): Promise<User> {
    const data = await apiFetch<{ accessToken: string; refreshToken: string; user: BackendUser }>('/auth/register', {
      method: 'POST',
      body: JSON.stringify({
        fullName: payload.fullName,
        phoneNumber: payload.phone,
        email: payload.email || undefined,
        password: payload.password,
        role: payload.role === 'BROKER' ? 'DELALA' : 'CUSTOMER',
      }),
    });
    setTokens(data.accessToken, data.refreshToken);
    return mapUser(data.user);
  },

  async logout(): Promise<void> {
    try {
      if (hasSession()) {
        await apiFetch('/auth/logout', {
          method: 'POST',
          body: JSON.stringify({ refreshToken: getRefreshToken() ?? '' }),
        });
      }
    } catch {
      // Local logout must succeed even if the server call fails.
    } finally {
      clearTokens();
    }
  },

  async changePassword(currentPassword: string, newPassword: string): Promise<void> {
    await apiFetch('/auth/change-password', {
      method: 'POST',
      body: JSON.stringify({ currentPassword, newPassword }),
    });
  },

  async forgotPassword(phone: string): Promise<void> {
    await apiFetch('/auth/forgot-password', {
      method: 'POST',
      body: JSON.stringify({ phoneNumber: phone }),
    });
  },

  async resetPassword(phone: string, code: string, newPassword: string): Promise<void> {
    await apiFetch('/auth/reset-password', {
      method: 'POST',
      body: JSON.stringify({ phoneNumber: phone, code, newPassword }),
    });
  },

  async verifyEmail(userId: string, code: string): Promise<void> {
    await apiFetch('/auth/verify-email', {
      method: 'POST',
      body: JSON.stringify({ userId, code }),
    });
  },

  /** Which login providers the backend has configured (no secrets). */
  async providers(): Promise<{ google: boolean }> {
    return apiFetch<{ google: boolean }>('/auth/providers');
  },

  /** Full-page redirect target that starts the Google OAuth flow. */
  googleStartUrl(next = '/'): string {
    return `${API_BASE_URL}/auth/google/start?next=${encodeURIComponent(next)}`;
  },

  /** Swap the one-time code from the Google callback for EpraHouses tokens. */
  async googleExchange(code: string): Promise<User> {
    const data = await apiFetch<{ accessToken: string; refreshToken: string; user: BackendUser }>(
      '/auth/google/exchange',
      { method: 'POST', body: JSON.stringify({ code }) },
    );
    setTokens(data.accessToken, data.refreshToken);
    return mapUser(data.user);
  },

  async resendVerification(userId: string): Promise<void> {
    await apiFetch('/auth/resend-verification', {
      method: 'POST',
      body: JSON.stringify({ userId }),
    });
  },
};

// --- Contact ----------------------------------------------------------------

export const contactApi = {
  /** Reveal broker contact. Requires login; brokerId comes from the property. */
  async revealBroker(brokerId: string): Promise<BrokerContact> {
    return apiFetch<BrokerContact>(`/contacts/delalas/${encodeURIComponent(brokerId)}`);
  },

  async recordEvent(type: 'PHONE_REVEAL' | 'WHATSAPP_CLICK' | 'PHONE_CLICK', propertyId?: string): Promise<void> {
    if (!hasSession()) return;
    await apiFetch('/contacts/events', {
      method: 'POST',
      body: JSON.stringify({ type, propertyId }),
    }).catch(() => undefined);
  },

  async whatsappClick(propertyId: string): Promise<void> {
    await contactApi.recordEvent('WHATSAPP_CLICK', propertyId);
  },

  async phoneClick(propertyId: string): Promise<void> {
    await contactApi.recordEvent('PHONE_CLICK', propertyId);
  },
};

// --- Favorites --------------------------------------------------------------

export const favoritesApi = {
  async all(): Promise<Property[]> {
    const data = await apiFetch<{ items: BackendProperty[] }>('/favorites?page=1&pageSize=100');
    return itemsOf(data)
      .filter((p) => typeof p.title === 'string')
      .map(mapProperty);
  },

  async add(propertyId: string): Promise<void> {
    await apiFetch('/favorites', { method: 'POST', body: JSON.stringify({ propertyId }) });
  },

  async remove(propertyId: string): Promise<void> {
    await apiFetch(`/favorites/${encodeURIComponent(propertyId)}`, { method: 'DELETE' });
  },

  async check(propertyId: string): Promise<boolean> {
    if (!hasSession()) return false;
    const data = await apiFetch<{ isFavorite: boolean }>(
      `/favorites/${encodeURIComponent(propertyId)}/check`,
    ).catch(() => ({ isFavorite: false }));
    return Boolean(data.isFavorite);
  },
};

// --- Inquiries --------------------------------------------------------------

export const inquiriesApi = {
  async submit(payload: { propertyId: string; message: string }): Promise<Inquiry> {
    const data = await apiFetch<BackendInquiry>('/inquiries', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
    return mapInquiry(data);
  },

  async mine(): Promise<Inquiry[]> {
    const data = await apiFetch<{ items: BackendInquiry[] }>('/inquiries/my?page=1&pageSize=100');
    return itemsOf(data).map(mapInquiry);
  },

  /** All inquiries across the broker's properties. */
  async all(): Promise<Inquiry[]> {
    const data = await apiFetch<{ items: BackendInquiry[] }>('/inquiries/broker?page=1&pageSize=100');
    return itemsOf(data).map(mapInquiry);
  },

  async forProperty(propertyId: string): Promise<Inquiry[]> {
    const data = await apiFetch<{ items: BackendInquiry[] }>(
      `/inquiries/property/${encodeURIComponent(propertyId)}?page=1&pageSize=100`,
    );
    return itemsOf(data).map(mapInquiry);
  },

  async updateStatus(id: string, status: InquiryStatus): Promise<void> {
    await apiFetch(`/inquiries/${encodeURIComponent(id)}/status`, {
      method: 'PUT',
      body: JSON.stringify({ status }),
    });
  },
};

// --- Analytics --------------------------------------------------------------

type Pair = { key: string; value: number } | [string, number];
type Triple = { first: string; second: string; third: number } | [string, string, number];

const pairDate = (p: Pair) => (Array.isArray(p) ? { date: p[0], count: p[1] } : { date: p.key, count: p.value });
const pairLoc = (p: Pair) => (Array.isArray(p) ? { location: p[0], count: p[1] } : { location: p.key, count: p.value });
const tripleProp = (t: Triple) =>
  Array.isArray(t) ? { id: t[0], title: t[1], views: t[2] } : { id: t.first, title: t.second, views: t.third };

export interface OverviewData {
  totalUsers: number; totalProperties: number; availableProperties: number;
  soldProperties: number; totalViews: number; totalInquiries: number;
  phoneReveals: number; whatsappClicks: number;
  registrationsByDay: { date: string; count: number }[];
  viewsByDay: { date: string; count: number }[];
  inquiriesByDay: { date: string; count: number }[];
  popularityByLocation: { location: string; count: number }[];
  topProperties: { id: string; title: string; views: number }[];
  recentUsers: { name: string; phone: string; createdAt: string }[];
}

export const analyticsApi = {
  /** Broker dashboard overview, from GET /analytics/me (own listings only). */
  async overview(): Promise<OverviewData> {
    const d = await apiFetch<Record<string, unknown>>('/analytics/me');
    return {
      totalUsers: 0,
      totalProperties: Number(d.totalProperties ?? 0),
      availableProperties: Number(d.availableProperties ?? 0),
      soldProperties: Number(d.soldProperties ?? 0),
      totalViews: Number(d.totalViews ?? 0),
      totalInquiries: Number(d.totalInquiries ?? 0),
      phoneReveals: Number(d.phoneReveals ?? 0),
      whatsappClicks: Number(d.whatsappClicks ?? 0),
      registrationsByDay: [],
      viewsByDay: ((d.viewsByDay as Pair[]) ?? []).map(pairDate),
      inquiriesByDay: ((d.inquiriesByDay as Pair[]) ?? []).map(pairDate),
      popularityByLocation: [],
      topProperties: ((d.topProperties as Triple[]) ?? []).map(tripleProp),
      recentUsers: [],
    };
  },

  /** Platform overview (SUPER_ADMIN only), from GET /analytics/overview. */
  async platformOverview(): Promise<OverviewData> {
    const d = await apiFetch<Record<string, unknown>>('/analytics/overview');
    return {
      totalUsers: Number(d.totalUsers ?? 0),
      totalProperties: Number(d.totalProperties ?? 0),
      availableProperties: Number(d.availableProperties ?? 0),
      soldProperties: Number(d.soldProperties ?? 0),
      totalViews: Number(d.totalViews ?? 0),
      totalInquiries: Number(d.totalInquiries ?? 0),
      phoneReveals: Number(d.phoneReveals ?? 0),
      whatsappClicks: Number(d.whatsappClicks ?? 0),
      registrationsByDay: ((d.registrationsByDay as Pair[]) ?? []).map(pairDate),
      viewsByDay: ((d.viewsByDay as Pair[]) ?? []).map(pairDate),
      inquiriesByDay: ((d.inquiriesByDay as Pair[]) ?? []).map(pairDate),
      popularityByLocation: ((d.popularityByLocation as Pair[]) ?? []).map(pairLoc),
      topProperties: ((d.topProperties as Triple[]) ?? []).map(tripleProp),
      recentUsers: ((d.recentUsers as { first: string; second: string; third: string }[]) ?? []).map((u) => ({
        name: u.first, phone: u.second, createdAt: u.third,
      })),
    };
  },
};

// --- Market insights --------------------------------------------------------

interface BackendObservation {
  id: string; neighborhood: string; propertyType?: string | null;
  priceEtb?: number | null; areaSqm?: number | null;
  observationDate: string; sourceDescription: string; isDemo?: boolean;
}

function mapObservation(b: BackendObservation): MarketObservation {
  const priceNote = b.priceEtb
    ? ` Observed asking price: ETB ${b.priceEtb.toLocaleString()}${b.areaSqm ? ` for ${b.areaSqm} m²` : ''}.`
    : '';
  return {
    id: b.id,
    neighborhood: b.neighborhood,
    title: `${b.neighborhood}${b.propertyType ? ` · ${b.propertyType.toLowerCase()}` : ''} observation`,
    body: `${b.sourceDescription}${priceNote}`,
    recordedAt: b.observationDate,
    isDemo: Boolean(b.isDemo),
  };
}

export const insightsApi = {
  async all(): Promise<MarketObservation[]> {
    const data = await apiFetch<{ items: BackendObservation[] }>('/market-insights');
    return itemsOf(data).map(mapObservation);
  },

  /** Admin-only on the backend. */
  async create(payload: { neighborhood: string; title: string; body: string }): Promise<MarketObservation> {
    const data = await apiFetch<BackendObservation>('/market-insights', {
      method: 'POST',
      body: JSON.stringify({
        neighborhood: payload.neighborhood,
        observationDate: new Date().toISOString().slice(0, 10),
        sourceDescription: payload.title ? `${payload.title} — ${payload.body}` : payload.body,
      }),
    });
    return mapObservation(data);
  },

  async remove(id: string): Promise<void> {
    await apiFetch(`/market-insights/${encodeURIComponent(id)}`, { method: 'DELETE' });
  },

  async neighborhoodStats(): Promise<
    { neighborhood: string; listings: number; avgPrice?: number; pricePerSqm?: number }[]
  > {
    const data = await apiFetch<{ items: never[] }>('/market-insights/neighborhood-stats');
    return itemsOf(data);
  },
};

// --- Price game -------------------------------------------------------------

export const gameApi = {
  async currentRound(): Promise<{ roundId: string; property: Property }> {
    const data = await apiFetch<{ roundId: string; property: BackendProperty }>('/game/round');
    return { roundId: data.roundId, property: mapProperty(data.property) };
  },

  async guess(roundId: string, propertyId: string, guessedEtb: number): Promise<GameGuess> {
    const d = await apiFetch<{
      id: string; propertyId: string; propertyTitle: string;
      guessedEtb: number; actualEtb: number; points: number; createdAt: string;
    }>('/game/guess', {
      method: 'POST',
      body: JSON.stringify({ roundId, propertyId, guessedEtb: Math.round(guessedEtb) }),
    });
    return { ...d };
  },

  async myGuesses(): Promise<GameGuess[]> {
    const data = await apiFetch<{ items: GameGuess[] }>('/game/history');
    return itemsOf(data);
  },

  async leaderboard(): Promise<LeaderboardEntry[]> {
    const data = await apiFetch<{ items: LeaderboardEntry[] }>('/game/leaderboard');
    return itemsOf(data).map((g) => ({ ...g, isDemo: Boolean(g.isDemo) }));
  },

  async myRank(): Promise<number> {
    const data = await apiFetch<{ rank: number }>('/game/rank');
    return data.rank;
  },
};

// --- Admin (SUPER_ADMIN) ------------------------------------------------------

export interface AdminUser {
  id: string; fullName: string; phone: string; email?: string;
  role: string; isActive?: boolean; createdAt: string;
}

export const adminApi = {
  async users(): Promise<AdminUser[]> {
    const data = await apiFetch<{ items: BackendUser[] }>('/admin/users');
    return itemsOf(data).map((u) => ({
      id: u.id, fullName: u.fullName, phone: u.phoneNumber,
      email: u.email ?? undefined, role: u.role, createdAt: u.createdAt,
    }));
  },

  async updateUserRole(id: string, role: 'CUSTOMER' | 'DELALA' | 'SUPER_ADMIN'): Promise<void> {
    await apiFetch(`/admin/users/${encodeURIComponent(id)}/role`, {
      method: 'PUT',
      body: JSON.stringify({ role }),
    });
  },

  async properties(): Promise<Property[]> {
    const data = await apiFetch<{ items: BackendProperty[] }>('/admin/properties?page=1&pageSize=100');
    return itemsOf(data).map(mapProperty);
  },

  async featureProperty(id: string): Promise<void> {
    await apiFetch(`/admin/properties/${encodeURIComponent(id)}/feature`, { method: 'PUT' });
  },

  async deleteProperty(id: string): Promise<void> {
    await apiFetch(`/admin/properties/${encodeURIComponent(id)}`, { method: 'DELETE' });
  },

  async auditLogs(): Promise<
    { id: string; action: string; entityType?: string; userId?: string; createdAt: string }[]
  > {
    const data = await apiFetch<{ items: never[] }>('/admin/audit-logs?page=1&pageSize=100');
    return itemsOf(data);
  },
};

// --- Misc -------------------------------------------------------------------

/** Addis Ababa neighborhoods offered in filters/forms (see lib/locations). */
export function listNeighborhoods(): string[] {
  return ADDIS_NEIGHBORHOODS.map((n) => n.name);
}

export function track(_type: TrackingEventType, _propertyId?: string): void {
  // Client-side demo tracking was removed; real events go through
  // contactApi.recordEvent and propertiesApi.incrementViews.
}

export async function trackPropertyView(propertyId: string): Promise<void> {
  await propertiesApi.incrementViews(propertyId);
}
