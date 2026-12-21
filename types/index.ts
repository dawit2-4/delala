export type PropertyType = 'HOUSE' | 'APARTMENT' | 'VILLA' | 'CONDOMINIUM' | 'LAND' | 'COMMERCIAL';
export type PropertyStatus = 'AVAILABLE' | 'RESERVED' | 'SOLD' | 'DRAFT' | 'PENDING_APPROVAL' | 'RENTED' | 'EXPIRED' | 'REJECTED' | 'INACTIVE';
export type UserRole = 'CUSTOMER' | 'BROKER' | 'DELALA' | 'SUPER_ADMIN';
export type InquiryStatus =
  | 'NEW'
  | 'CONTACTED'
  | 'VIEWING_SCHEDULED'
  | 'NEGOTIATING'
  | 'COMPLETED'
  | 'CANCELLED'
  | 'PENDING'
  | 'RESPONDED'
  | 'CLOSED';

export interface User {
  id: string;
  fullName: string;
  phone: string;
  email?: string;
  role: UserRole;
  createdAt: string;
  isDemo?: boolean;
  /** False for Google-only accounts that have not set a password yet. */
  hasPassword?: boolean;
  googleLinked?: boolean;
}

export interface PropertyMedia {
  id: string;
  type: 'IMAGE' | 'VIDEO' | 'VIRTUAL_TOUR';
  url: string;
}

export interface Property {
  id: string;
  brokerId?: string;
  location?: string;
  parkingSpaces?: number;
  latitude?: number | null;
  longitude?: number | null;
  clearCoordinates?: boolean;
  title: string;
  description: string;
  priceEtb: number;
  city: string;
  neighborhood: string;
  propertyType: PropertyType;
  status: PropertyStatus;
  bedrooms: number;
  bathrooms: number;
  areaSqm: number;
  features: string[];
  media: PropertyMedia[];
  featured: boolean;
  views: number;
  listedAt: string;
  isDemo: boolean;
}

export interface PropertyFilters {
  q?: string;
  propertyType?: PropertyType | 'ALL';
  minPrice?: number;
  maxPrice?: number;
  bedrooms?: number;
  bathrooms?: number;
  neighborhood?: string;
  city?: string;
  sort?: 'newest' | 'price_asc' | 'price_desc';
  status?: PropertyStatus | 'ALL';
}

export interface Inquiry {
  id: string;
  propertyId: string;
  propertyTitle: string;
  customerId: string;
  customerName: string;
  customerPhone: string;
  message: string;
  status: InquiryStatus;
  createdAt: string;
  isDemo: boolean;
}

export interface MarketObservation {
  id: string;
  neighborhood: string;
  title: string;
  body: string;
  recordedAt: string;
  isDemo: boolean;
}

export interface GameGuess {
  id: string;
  roundId?: string;
  propertyId: string;
  propertyTitle: string;
  guessedEtb: number;
  actualEtb: number;
  points: number;
  createdAt: string;
}

export interface LeaderboardEntry {
  name: string;
  points: number;
  guesses: number;
  isDemo: boolean;
}

export interface BrokerContact {
  fullName: string;
  phone: string;
  whatsapp: string;
}

export interface PaginatedProperties {
  items: Property[];
  total: number;
  page: number;
  pageSize: number;
}

export type TrackingEventType = 'PROPERTY_VIEW' | 'CONTACT_REVEAL' | 'WHATSAPP_CLICK' | 'INQUIRY_SUBMITTED';

export interface TrackingEvent {
  id: string;
  type: TrackingEventType;
  propertyId?: string;
  userId?: string;
  createdAt: string;
  isDemo: boolean;
}