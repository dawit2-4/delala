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
import { DEMO_PROPERTIES, DEMO_INQUIRIES, DEMO_MARKET_OBSERVATIONS, DEMO_LEADERBOARD } from './demo-data';
import { readStore, writeStore, uid } from './store';

// API contract: backend runs at NEXT_PUBLIC_API_URL (default: http://localhost:8080/api)
// When unset, the app runs on demo data with localStorage persistence
export const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? '';

const DEMO_USER_KEY = 'user';
const DEMO_FAVORITES_KEY = 'favorites';
const DEMO_INQUIRIES_KEY = 'inquiries';
const DEMO_EVENTS_KEY = 'events';
const DEMO_GUESSES_KEY = 'guesses';
const TOKEN_KEY = 'access_token';
const REFRESH_TOKEN_KEY = 'refresh_token';

// Token management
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

// Authenticated fetch with automatic token refresh
async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const accessToken = getAccessToken();

  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...init?.headers,
  };

  if (accessToken) {
    (headers as Record<string, string>)['Authorization'] = `Bearer ${accessToken}`;
  }

  const res = await fetch(`${API_BASE_URL}${path}`, {
    headers,
    credentials: 'include',
    ...init,
  });

  // Handle token refresh on 401
  if (res.status === 401 && accessToken && getRefreshToken() && !path.includes('/auth/')) {
    const refreshed = await refreshAccessToken();
    if (refreshed) {
      // Retry with new token
      const newAccessToken = getAccessToken();
      const retryHeaders: HeadersInit = {
        'Content-Type': 'application/json',
        ...init?.headers,
      };
      if (newAccessToken) {
        (retryHeaders as Record<string, string>)['Authorization'] = `Bearer ${newAccessToken}`;
      }

      const retryRes = await fetch(`${API_BASE_URL}${path}`, {
        headers: retryHeaders,
        credentials: 'include',
        ...init,
      });

      if (retryRes.ok) {
        return (await retryRes.json()) as T;
      }
    }
    // If refresh failed, clear tokens and throw
    clearTokens();
    if (typeof window !== 'undefined') {
      window.location.href = '/login';
    }
    throw new Error('Session expired. Please log in again.');
  }

  if (!res.ok) {
    const error = await res.json().catch(() => ({ message: `Request failed (${res.status})` }));
    throw new Error(error.message || `Request failed (${res.status})`);
  }

  // Handle 204 No Content
  if (res.status === 204) {
    return undefined as T;
  }

  return (await res.json()) as T;
}

async function refreshAccessToken(): Promise<boolean> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) return false;

  try {
    const res = await fetch(`${API_BASE_URL}/auth/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refreshToken }),
    });

    if (res.ok) {
      const data = await res.json();
      setTokens(data.accessToken, data.refreshToken);
      return true;
    }
    return false;
  } catch {
    return false;
  }
}

function applyFilters(props: Property[], f: PropertyFilters): Property[] {
  let out = props.filter((p) => p.status !== 'SOLD' || f.status === 'SOLD');
  if (f.status && f.status !== 'ALL') out = out.filter((p) => p.status === f.status);
  if (f.q) {
    const q = f.q.toLowerCase();
    out = out.filter(
      (p) =>
        p.title.toLowerCase().includes(q) ||
        p.neighborhood.toLowerCase().includes(q) ||
        p.city.toLowerCase().includes(q) ||
        p.description.toLowerCase().includes(q),
    );
  }
  if (f.propertyType && f.propertyType !== 'ALL') out = out.filter((p) => p.propertyType === f.propertyType);
  if (f.minPrice) out = out.filter((p) => p.priceEtb >= f.minPrice!);
  if (f.maxPrice) out = out.filter((p) => p.priceEtb <= f.maxPrice!);
  if (f.bedrooms !== undefined) out = out.filter((p) => p.bedrooms >= f.bedrooms!);
  if (f.bathrooms !== undefined) out = out.filter((p) => p.bathrooms >= f.bathrooms!);
  if (f.neighborhood) out = out.filter((p) => p.neighborhood === f.neighborhood);
  switch (f.sort) {
    case 'price_asc':
      out.sort((a, b) => a.priceEtb - b.priceEtb);
      break;
    case 'price_desc':
      out.sort((a, b) => b.priceEtb - a.priceEtb);
      break;
    default:
      out.sort((a, b) => +new Date(b.listedAt) - +new Date(a.listedAt));
  }
  return out;
}

function cloneDemoProperties(): Property[] {
  return DEMO_PROPERTIES.map((p) => ({ ...p, media: [...p.media], features: [...p.features] }));
}

function mapBackendPropertyToFrontend(b: any): Property {
  return {
    id: b.id,
    title: b.title,
    description: b.description,
    priceEtb: Math.round(b.priceEtb / 100), // Convert cents to ETB
    city: b.city,
    neighborhood: b.neighborhood,
    propertyType: b.propertyType,
    status: b.status === 'ACTIVE' ? 'AVAILABLE' : b.status === 'DRAFT' ? 'AVAILABLE' : b.status,
    bedrooms: b.bedrooms ?? 0,
    bathrooms: b.bathrooms ?? 0,
    areaSqm: b.areaSqm ?? 0,
    features: b.features ?? [],
    media: (b.media ?? []).map((m: any) => ({
      id: m.id,
      type: m.mediaType,
      url: m.url,
    })),
    featured: b.isFeatured,
    views: b.viewsCount ?? 0,
    listedAt: b.createdAt,
    isDemo: false,
  };
}

function mapBackendUserToFrontend(b: any): User {
  return {
    id: b.id,
    fullName: b.fullName,
    phone: b.phoneNumber,
    email: b.email,
    role: b.role === 'DELALA' ? 'BROKER' : b.role,
    createdAt: b.createdAt,
    isDemo: false,
  };
}

function mapBackendInquiryToFrontend(b: any): Inquiry {
  return {
    id: b.id,
    propertyId: b.propertyId,
    propertyTitle: b.propertyTitle,
    customerId: b.customerId,
    customerName: b.customerName,
    customerPhone: b.customerPhone,
    message: b.message,
    status: b.status,
    createdAt: b.createdAt,
    isDemo: false,
  };
}

export const propertiesApi = {
  async list(filters: PropertyFilters = {}, page = 1, pageSize = 6): Promise<PaginatedProperties> {
    if (API_BASE_URL) {
      const params = new URLSearchParams();
      Object.entries(filters).forEach(([k, v]) => {
        if (v !== undefined && v !== null && v !== '' && v !== 'ALL') {
          // Map frontend filter names to backend
          const keyMap: Record<string, string> = {
            propertyType: 'propertyType',
            minPrice: 'minPrice',
            maxPrice: 'maxPrice',
            bedrooms: 'bedrooms',
            bathrooms: 'bathrooms',
            neighborhood: 'neighborhood',
            sort: 'sort',
            status: 'status',
            q: 'q',
          };
          const backendKey = keyMap[k] || k;
          params.set(backendKey, String(v));
        }
      });
      // Convert prices to cents for backend
      if (filters.minPrice) params.set('minPrice', String(filters.minPrice * 100));
      if (filters.maxPrice) params.set('maxPrice', String(filters.maxPrice * 100));
      params.set('page', String(page));
      params.set('pageSize', String(pageSize));

      const data = await apiFetch<any>(`/properties?${params.toString()}`);
      return {
        items: data.items.map(mapBackendPropertyToFrontend),
        total: data.total,
        page: data.page,
        pageSize: data.pageSize,
      };
    }
    await new Promise((r) => setTimeout(r, 250));
    const filtered = applyFilters(cloneDemoProperties(), filters);
    const start = (page - 1) * pageSize;
    return {
      items: filtered.slice(start, start + pageSize),
      total: filtered.length,
      page,
      pageSize,
    };
  },

  async featured(): Promise<Property[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/properties/featured');
      return data.items.map(mapBackendPropertyToFrontend);
    }
    await new Promise((r) => setTimeout(r, 200));
    return cloneDemoProperties().filter((p) => p.featured);
  },

  async get(id: string): Promise<Property> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>(`/properties/${id}`);
      return mapBackendPropertyToFrontend(data);
    }
    await new Promise((r) => setTimeout(r, 150));
    const found = DEMO_PROPERTIES.find((p) => p.id === id);
    if (!found) throw new Error('Property not found');
    return { ...found, media: [...found.media], features: [...found.features] };
  },

  async create(payload: Partial<Property>): Promise<Property> {
    if (API_BASE_URL) {
      const backendPayload = {
        title: payload.title ?? 'Untitled property',
        description: payload.description ?? '',
        propertyType: payload.propertyType ?? 'HOUSE',
        priceEtb: Math.round((payload.priceEtb ?? 0) * 100), // Convert to cents
        currency: 'ETB',
        location: payload.city ?? 'Addis Ababa',
        neighborhood: payload.neighborhood ?? '',
        city: payload.city ?? 'Addis Ababa',
        areaSqm: payload.areaSqm ?? 0,
        bedrooms: payload.bedrooms ?? 0,
        bathrooms: payload.bathrooms ?? 0,
        parkingSpaces: 0, // Not in frontend type
        status: payload.status ?? 'DRAFT',
        isFeatured: payload.featured ?? false,
        features: payload.features ?? [],
      };
      const data = await apiFetch<any>('/properties', { method: 'POST', body: JSON.stringify(backendPayload) });
      return mapBackendPropertyToFrontend(data);
    }
    const now = new Date().toISOString();
    const created: Property = {
      id: uid('prop'),
      title: payload.title ?? 'Untitled property',
      description: payload.description ?? '',
      priceEtb: payload.priceEtb ?? 0,
      city: payload.city ?? 'Addis Ababa',
      neighborhood: payload.neighborhood ?? '',
      propertyType: payload.propertyType ?? 'HOUSE',
      status: payload.status ?? 'AVAILABLE',
      bedrooms: payload.bedrooms ?? 0,
      bathrooms: payload.bathrooms ?? 0,
      areaSqm: payload.areaSqm ?? 0,
      features: payload.features ?? [],
      media: (payload.media ?? []).map((m) => ({ ...m, id: uid('media') })),
      featured: payload.featured ?? false,
      views: 0,
      listedAt: now,
      isDemo: false,
    };
    const customs = readStore<Property[]>('custom_properties', []);
    customs.unshift(created);
    writeStore('custom_properties', customs);
    return created;
  },

  async update(id: string, payload: Partial<Property>): Promise<Property> {
    if (API_BASE_URL) {
      const backendPayload: any = {};
      if (payload.title !== undefined) backendPayload.title = payload.title;
      if (payload.description !== undefined) backendPayload.description = payload.description;
      if (payload.priceEtb !== undefined) backendPayload.priceEtb = Math.round(payload.priceEtb * 100);
      if (payload.propertyType !== undefined) backendPayload.propertyType = payload.propertyType;
      if (payload.status !== undefined) backendPayload.status = payload.status;
      if (payload.featured !== undefined) backendPayload.isFeatured = payload.featured;
      if (payload.features !== undefined) backendPayload.features = payload.features;
      if (payload.bedrooms !== undefined) backendPayload.bedrooms = payload.bedrooms;
      if (payload.bathrooms !== undefined) backendPayload.bathrooms = payload.bathrooms;
      if (payload.areaSqm !== undefined) backendPayload.areaSqm = payload.areaSqm;
      if (payload.city !== undefined) backendPayload.city = payload.city;
      if (payload.neighborhood !== undefined) backendPayload.neighborhood = payload.neighborhood;

      const data = await apiFetch<any>(`/properties/${id}`, { method: 'PUT', body: JSON.stringify(backendPayload) });
      return mapBackendPropertyToFrontend(data);
    }
    const customs = readStore<Property[]>('custom_properties', []);
    const idx = customs.findIndex((p) => p.id === id);
    if (idx >= 0) {
      customs[idx] = { ...customs[idx], ...payload };
      writeStore('custom_properties', customs);
      return customs[idx];
    }
    const demo = DEMO_PROPERTIES.find((p) => p.id === id);
    if (demo) {
      const updated: Property = { ...demo, ...payload };
      const edited = readStore<Property[]>('edited_properties', []);
      const eIdx = edited.findIndex((p) => p.id === id);
      if (eIdx >= 0) edited[eIdx] = updated;
      else edited.push(updated);
      writeStore('edited_properties', edited);
      return updated;
    }
    throw new Error('Property not found');
  },

  async remove(id: string): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>(`/properties/${id}`, { method: 'DELETE' });
      return;
    }
    const customs = readStore<Property[]>('custom_properties', []);
    writeStore('custom_properties', customs.filter((p) => p.id !== id));
  },

  // Broker-specific: get my properties
  async myProperties(): Promise<Property[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/properties/broker/me');
      return data.items.map(mapBackendPropertyToFrontend);
    }
    return [];
  },

  // Increment views
  async incrementViews(id: string): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>(`/properties/${id}/view`, { method: 'POST' }).catch(() => undefined);
      return;
    }
  },

  // Media management
  async uploadMedia(propertyId: string, media: { type: 'IMAGE' | 'VIDEO'; url: string; isPrimary?: boolean }): Promise<any> {
    if (API_BASE_URL) {
      return apiFetch<any>(`/properties/${propertyId}/media`, {
        method: 'POST',
        body: JSON.stringify({
          mediaType: media.type,
          url: media.url,
          isPrimary: media.isPrimary ?? false,
        }),
      });
    }
    return { id: uid('media'), ...media };
  },

  async deleteMedia(propertyId: string, mediaId: string): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>(`/properties/${propertyId}/media/${mediaId}`, { method: 'DELETE' });
      return;
    }
  },
};

export const authApi = {
  async me(): Promise<User | null> {
    if (API_BASE_URL) {
      try {
        const data = await apiFetch<any>('/auth/me');
        return mapBackendUserToFrontend(data);
      } catch {
        return null;
      }
    }
    return readStore<User | null>(DEMO_USER_KEY, null);
  },

  async login(phone: string, password: string): Promise<User> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ phoneNumber: phone, password })
      });
      setTokens(data.accessToken, data.refreshToken);
      return mapBackendUserToFrontend(data.user);
    }
    await new Promise((r) => setTimeout(r, 350));
    const brokerPhone = '+251911000111';
    const user: User =
      phone.replace(/\s/g, '') === brokerPhone
        ? {
            id: 'demo-user-1',
            fullName: 'Ato Samuel (Delala)',
            phone: brokerPhone,
            email: 'demo@delala.et',
            role: 'BROKER',
            createdAt: '2026-10-01T00:00:00Z',
            isDemo: true,
          }
        : {
            id: uid('user'),
            fullName: readStore('pending_name', 'Guest'),
            phone,
            role: 'CUSTOMER',
            createdAt: new Date().toISOString(),
            isDemo: true,
          };
    writeStore(DEMO_USER_KEY, user);
    return user;
  },

  async register(payload: { fullName: string; phone: string; email?: string; password: string }): Promise<User> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/auth/register', {
        method: 'POST',
        body: JSON.stringify({
          fullName: payload.fullName,
          phoneNumber: payload.phone,
          email: payload.email,
          password: payload.password
        })
      });
      setTokens(data.accessToken, data.refreshToken);
      return mapBackendUserToFrontend(data.user);
    }
    await new Promise((r) => setTimeout(r, 350));
    writeStore('pending_name', payload.fullName);
    const user: User = {
      id: uid('user'),
      fullName: payload.fullName,
      phone: payload.phone,
      email: payload.email,
      role: 'CUSTOMER',
      createdAt: new Date().toISOString(),
      isDemo: true,
    };
    writeStore(DEMO_USER_KEY, user);
    return user;
  },

  async logout(): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>('/auth/logout', { method: 'POST' }).catch(() => undefined);
    }
    clearTokens();
    writeStore(DEMO_USER_KEY, null);
  },

  async changePassword(currentPassword: string, newPassword: string): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>('/auth/change-password', {
        method: 'POST',
        body: JSON.stringify({ currentPassword, newPassword }),
      });
      return;
    }
  },
};

export const contactApi = {
  async revealBroker(propertyId: string): Promise<BrokerContact> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>(`/contacts/property/${propertyId}`);
      return {
        fullName: data.fullName,
        phone: data.phone,
        whatsapp: data.whatsapp,
      };
    }
    await new Promise((r) => setTimeout(r, 200));
    track('CONTACT_REVEAL', propertyId);
    return {
      fullName: 'Ato Samuel (Delala)',
      phone: '+251911000111',
      whatsapp: '251911000111',
    };
  },

  async whatsappClick(propertyId: string): Promise<void> {
    track('WHATSAPP_CLICK', propertyId);
    if (API_BASE_URL) {
      await apiFetch<void>('/contacts/log', {
        method: 'POST',
        body: JSON.stringify({ type: 'WHATSAPP_CLICK', propertyId }),
      }).catch(() => undefined);
    }
  },

  async phoneClick(propertyId: string): Promise<void> {
    track('CONTACT_REVEAL', propertyId);
    if (API_BASE_URL) {
      await apiFetch<void>('/contacts/log', {
        method: 'POST',
        body: JSON.stringify({ type: 'PHONE_CLICK', propertyId }),
      }).catch(() => undefined);
    }
  },
};

export const favoritesApi = {
  list(): string[] {
    return readStore<string[]>(DEMO_FAVORITES_KEY, []);
  },
  toggle(propertyId: string): string[] {
    const current = favoritesApi.list();
    const next = current.includes(propertyId)
      ? current.filter((id) => id !== propertyId)
      : [...current, propertyId];
    writeStore(DEMO_FAVORITES_KEY, next);
    return next;
  },
  async all(): Promise<Property[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/favorites');
      return data.items.map(mapBackendPropertyToFrontend);
    }
    await new Promise((r) => setTimeout(r, 150));
    const ids = favoritesApi.list();
    return cloneDemoProperties().filter((p) => ids.includes(p.id));
  },
  async add(propertyId: string): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>('/favorites', {
        method: 'POST',
        body: JSON.stringify({ propertyId }),
      });
      return;
    }
    favoritesApi.toggle(propertyId);
  },
  async remove(propertyId: string): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>(`/favorites/${propertyId}`, { method: 'DELETE' });
      return;
    }
    favoritesApi.toggle(propertyId);
  },
  async check(propertyId: string): Promise<boolean> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>(`/favorites/${propertyId}/check`);
      return data.isFavorite;
    }
    return favoritesApi.list().includes(propertyId);
  },
};

export const inquiriesApi = {
  async submit(payload: { propertyId: string; message: string }): Promise<Inquiry> {
    track('INQUIRY_SUBMITTED', payload.propertyId);
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/inquiries', {
        method: 'POST',
        body: JSON.stringify({ propertyId: payload.propertyId, message: payload.message })
      });
      return mapBackendInquiryToFrontend(data);
    }
    await new Promise((r) => setTimeout(r, 250));
    const user = readStore<User | null>(DEMO_USER_KEY, null);
    const property = DEMO_PROPERTIES.find((p) => p.id === payload.propertyId);
    const inquiry: Inquiry = {
      id: uid('inq'),
      propertyId: payload.propertyId,
      propertyTitle: property?.title ?? 'Property',
      customerId: user?.id ?? 'guest',
      customerName: user?.fullName ?? 'Guest',
      customerPhone: user?.phone ?? '',
      message: payload.message,
      status: 'NEW',
      createdAt: new Date().toISOString(),
      isDemo: true,
    };
    const mine = readStore<Inquiry[]>(DEMO_INQUIRIES_KEY, []);
    mine.unshift(inquiry);
    writeStore(DEMO_INQUIRIES_KEY, mine);
    return inquiry;
  },

  async mine(): Promise<Inquiry[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/inquiries/user/me');
      return data.items.map(mapBackendInquiryToFrontend);
    }
    await new Promise((r) => setTimeout(r, 150));
    return readStore<Inquiry[]>(DEMO_INQUIRIES_KEY, []);
  },

  async all(): Promise<Inquiry[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/inquiries/broker/me');
      return data.items.map(mapBackendInquiryToFrontend);
    }
    await new Promise((r) => setTimeout(r, 150));
    const submitted = readStore<Inquiry[]>(DEMO_INQUIRIES_KEY, []);
    return [...submitted, ...DEMO_INQUIRIES];
  },

  async updateStatus(id: string, status: InquiryStatus): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>(`/inquiries/${id}/respond`, {
        method: 'PUT',
        body: JSON.stringify({ status })
      });
      return;
    }
    const submitted = readStore<Inquiry[]>(DEMO_INQUIRIES_KEY, []);
    const idx = submitted.findIndex((i) => i.id === id);
    if (idx >= 0) {
      submitted[idx].status = status;
      writeStore(DEMO_INQUIRIES_KEY, submitted);
      return;
    }
    const edited = readStore<Inquiry[]>('demo_inquiry_status', []);
    const found = edited.find((i) => i.id === id);
    if (found) found.status = status;
    else edited.push({ id, status } as Inquiry);
    writeStore('demo_inquiry_status', edited);
  },
};

export const analyticsApi = {
  async overview(): Promise<{
    totalUsers: number;
    totalProperties: number;
    availableProperties: number;
    soldProperties: number;
    totalViews: number;
    totalInquiries: number;
    phoneReveals: number;
    whatsappClicks: number;
    registrationsByDay: { date: string; count: number }[];
    viewsByDay: { date: string; count: number }[];
    inquiriesByDay: { date: string; count: number }[];
    popularityByLocation: { location: string; count: number }[];
    topProperties: { id: string; title: string; views: number }[];
    recentUsers: { name: string; phone: string; createdAt: string }[];
  }> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/analytics/platform');
      return {
        totalUsers: data.totalUsers,
        totalProperties: data.totalProperties,
        availableProperties: data.availableProperties,
        soldProperties: data.soldProperties,
        totalViews: data.totalViews,
        totalInquiries: data.totalInquiries,
        phoneReveals: data.phoneReveals,
        whatsappClicks: data.whatsappClicks,
        registrationsByDay: data.registrationsByDay.map(([date, count]: [string, number]) => ({ date, count })),
        viewsByDay: data.viewsByDay.map(([date, count]: [string, number]) => ({ date, count })),
        inquiriesByDay: data.inquiriesByDay.map(([date, count]: [string, number]) => ({ date, count })),
        popularityByLocation: data.popularityByLocation.map(([location, count]: [string, number]) => ({ location, count })),
        topProperties: data.topProperties.map(([id, title, views]: [string, string, number]) => ({ id, title, views })),
        recentUsers: data.recentUsers.map(([name, phone, createdAt]: [string, string, string]) => ({ name, phone, createdAt })),
      };
    }
    await new Promise((r) => setTimeout(r, 300));
    const events = readStore<{ type: TrackingEventType; createdAt: string }[]>(DEMO_EVENTS_KEY, []);
    const props = cloneDemoProperties();
    const days = [...Array(14)].map((_, i) => {
      const d = new Date();
      d.setDate(d.getDate() - (13 - i));
      return d.toISOString().slice(0, 10);
    });
    const byDay = (type: TrackingEventType) =>
      days.map((date) => ({
        date,
        count: events.filter((e) => e.type === type && e.createdAt.slice(0, 10) === date).length,
      }));
    const locMap = new Map<string, number>();
    props.forEach((p) => locMap.set(p.neighborhood, (locMap.get(p.neighborhood) ?? 0) + p.views));
    return {
      totalUsers: readStore<User | null>(DEMO_USER_KEY, null) ? 1 : 0,
      totalProperties: props.length,
      availableProperties: props.filter((p) => p.status === 'AVAILABLE').length,
      soldProperties: props.filter((p) => p.status === 'SOLD').length,
      totalViews: props.reduce((s, p) => s + p.views, 0),
      totalInquiries: DEMO_INQUIRIES.length + readStore<Inquiry[]>(DEMO_INQUIRIES_KEY, []).length,
      phoneReveals: events.filter((e) => e.type === 'CONTACT_REVEAL').length,
      whatsappClicks: events.filter((e) => e.type === 'WHATSAPP_CLICK').length,
      registrationsByDay: days.map((date) => ({ date, count: 0 })),
      viewsByDay: byDay('PROPERTY_VIEW'),
      inquiriesByDay: byDay('INQUIRY_SUBMITTED'),
      popularityByLocation: Array.from(locMap.entries())
        .map(([location, count]) => ({ location, count }))
        .sort((a, b) => b.count - a.count),
      topProperties: [...props]
        .sort((a, b) => b.views - a.views)
        .slice(0, 4)
        .map((p) => ({ id: p.id, title: p.title, views: p.views })),
      recentUsers: [],
    };
  },

  async brokerOverview(): Promise<any> {
    if (API_BASE_URL) {
      return apiFetch<any>('/analytics/broker/me');
    }
    return {};
  },

  async propertyAnalytics(propertyId: string): Promise<any> {
    if (API_BASE_URL) {
      return apiFetch<any>(`/analytics/property/${propertyId}`);
    }
    return {};
  },
};

export const insightsApi = {
  async all(): Promise<MarketObservation[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/market-insights');
      return data.items.map((b: any) => ({
        id: b.id,
        neighborhood: b.neighborhood,
        title: b.title,
        body: b.body,
        recordedAt: b.observationDate,
        isDemo: false,
      }));
    }
    await new Promise((r) => setTimeout(r, 200));
    return DEMO_MARKET_OBSERVATIONS;
  },

  async create(payload: { neighborhood: string; title: string; body: string }): Promise<MarketObservation> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/market-insights/observations', {
        method: 'POST',
        body: JSON.stringify(payload),
      });
      return {
        id: data.id,
        neighborhood: data.neighborhood,
        title: data.title,
        body: data.body,
        recordedAt: data.observationDate,
        isDemo: false,
      };
    }
    const created: MarketObservation = { ...payload, id: uid('obs'), recordedAt: new Date().toISOString(), isDemo: false };
    const custom = readStore<MarketObservation[]>('custom_observations', []);
    custom.unshift(created);
    writeStore('custom_observations', custom);
    return created;
  },

  async remove(id: string): Promise<void> {
    if (API_BASE_URL) {
      await apiFetch<void>(`/market-insights/observations/${id}`, { method: 'DELETE' });
      return;
    }
    writeStore(
      'custom_observations',
      readStore<MarketObservation[]>('custom_observations', []).filter((o) => o.id !== id),
    );
  },

  async neighborhoodStats(): Promise<any[]> {
    if (API_BASE_URL) {
      return apiFetch<any>('/market-insights/neighborhood');
    }
    return [];
  },

  async priceTrends(): Promise<any[]> {
    if (API_BASE_URL) {
      return apiFetch<any>('/market-insights/price-trends');
    }
    return [];
  },
};

export const gameApi = {
  async currentRound(): Promise<{ roundId: string; property: Property }> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/game/start', { method: 'POST' });
      return {
        roundId: data.roundId,
        property: mapBackendPropertyToFrontend(data.property),
      };
    }
    await new Promise((r) => setTimeout(r, 200));
    const candidates = DEMO_PROPERTIES.filter((p) => p.status !== 'SOLD' && p.propertyType !== 'LAND');
    const playedRounds = readStore<string[]>('played_rounds', []);
    const unplayed = candidates.filter((p) => !playedRounds.includes(p.id));
    const property = (unplayed.length ? unplayed : candidates)[new Date().getDate() % (unplayed.length || candidates.length)];
    return { roundId: `round-${property.id}`, property };
  },

  async guess(roundId: string, propertyId: string, guessedEtb: number): Promise<GameGuess> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>(`/game/${roundId}/guess`, {
        method: 'POST',
        body: JSON.stringify({ roundId, propertyId, guessedEtb: Math.round(guessedEtb * 100) }),
      });
      return {
        id: data.id,
        propertyId: data.propertyId,
        propertyTitle: data.propertyTitle,
        guessedEtb: Math.round(data.guessedEtb / 100),
        actualEtb: Math.round(data.actualEtb / 100),
        points: data.points,
        createdAt: data.createdAt,
      };
    }
    await new Promise((r) => setTimeout(r, 250));
    const property = DEMO_PROPERTIES.find((p) => p.id === propertyId);
    const actual = property?.priceEtb ?? 0;
    const deviation = Math.abs(guessedEtb - actual) / actual;
    const points = Math.max(0, Math.round(100 * Math.exp(-deviation * 4)));
    const guess: GameGuess = {
      id: uid('guess'),
      propertyId,
      propertyTitle: property?.title ?? '',
      guessedEtb,
      actualEtb: actual,
      points,
      createdAt: new Date().toISOString(),
    };
    const guesses = readStore<GameGuess[]>(DEMO_GUESSES_KEY, []);
    guesses.unshift(guess);
    writeStore(DEMO_GUESSES_KEY, guesses);
    const played = readStore<string[]>('played_rounds', []);
    if (!played.includes(propertyId)) played.push(propertyId);
    writeStore('played_rounds', played);
    return guess;
  },

  async myGuesses(): Promise<GameGuess[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/game/history/me');
      return data.items.map((g: any) => ({
        id: g.id,
        propertyId: g.propertyId,
        propertyTitle: g.propertyTitle,
        guessedEtb: Math.round(g.guessedEtb / 100),
        actualEtb: Math.round(g.actualEtb / 100),
        points: g.points,
        createdAt: g.createdAt,
      }));
    }
    return readStore<GameGuess[]>(DEMO_GUESSES_KEY, []);
  },

  async leaderboard(): Promise<LeaderboardEntry[]> {
    if (API_BASE_URL) {
      const data = await apiFetch<any>('/game/leaderboard');
      return data.items.map((g: any) => ({
        name: g.name,
        points: g.points,
        guesses: g.guesses,
        isDemo: g.isDemo ?? false,
      }));
    }
    await new Promise((r) => setTimeout(r, 150));
    const user = readStore<User | null>(DEMO_USER_KEY, null);
    const guesses = readStore<GameGuess[]>(DEMO_GUESSES_KEY, []);
    const mine = guesses.length
      ? [
          {
            name: user?.fullName ?? 'You',
            points: guesses.reduce((s, g) => s + g.points, 0),
            guesses: guesses.length,
            isDemo: false,
          },
        ]
      : [];
    return [...mine, ...DEMO_LEADERBOARD].sort((a, b) => b.points - a.points).slice(0, 10);
  },
};

// List of neighborhoods from demo data
export function listNeighborhoods(): string[] {
  const neighborhoods = new Set<string>();
  DEMO_PROPERTIES.forEach((p) => neighborhoods.add(p.neighborhood));
  return Array.from(neighborhoods).sort();
}

export function track(type: TrackingEventType, propertyId?: string): void {
  const events = readStore<{ type: TrackingEventType; propertyId?: string; createdAt: string }[]>(DEMO_EVENTS_KEY, []);
  events.unshift({ type, propertyId, createdAt: new Date().toISOString() });
  writeStore(DEMO_EVENTS_KEY, events.slice(0, 500));
}

export async function trackPropertyView(propertyId: string): Promise<void> {
  track('PROPERTY_VIEW', propertyId);
  if (API_BASE_URL) {
    await apiFetch<void>('/properties/${propertyId}/view', { method: 'POST' }).catch(() => undefined);
  }
}