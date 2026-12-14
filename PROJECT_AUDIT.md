# Delala — Ethiopian Real Estate Marketplace: Project Audit

## 1. Existing Architecture Overview

### Frontend Stack
- **Next.js 13.5.1** (App Router)
- **TypeScript** with strict mode
- **Tailwind CSS** with custom CSS variables for theming
- **shadcn/ui** components (Radix UI primitives)
- **React Hook Form + Zod** for validation
- **Recharts** for analytics visualizations
- **Sonner** for toast notifications
- **Lucide React** for icons

### Project Structure
```
project/
├── app/
│   ├── (site)/                 # Customer-facing pages
│   │   ├── page.tsx            # Homepage
│   │   ├── properties/         # Browse & detail pages
│   │   ├── login/page.tsx      # Login
│   │   ├── register/page.tsx   # Registration
│   │   ├── account/page.tsx    # Customer account (favorites, inquiries)
│   │   ├── insights/page.tsx   # Market insights
│   │   ├── game/page.tsx       # Guess the House Price game
│   │   ├── about/page.tsx      # About page
│   │   └── layout.tsx          # Site layout with Header/Footer/BottomNav
│   ├── dashboard/              # Broker admin dashboard
│   │   ├── layout.tsx          # Dashboard layout with auth guard
│   │   ├── overview/page.tsx   # Analytics overview
│   │   ├── properties/page.tsx # Property management (CRUD)
│   │   ├── inquiries/page.tsx  # Inquiry management
│   │   └── customers/page.tsx  # Customer list
│   ├── layout.tsx              # Root layout (AuthProvider, Toaster)
│   └── globals.css             # Tailwind + custom CSS variables
├── components/
│   ├── property/               # Property-specific components
│   │   ├── property-card.tsx   # Property card with favorite
│   │   ├── property-gallery.tsx # Image/video gallery
│   │   └── media-placeholder.tsx # Gradient placeholders
│   ├── dashboard/              # Dashboard charts
│   ├── layout/                 # Header, Footer, BottomNav
│   └── ui/                     # shadcn/ui components (40+)
├── lib/
│   ├── api.ts                  # API client with demo fallback
│   ├── auth-context.tsx        # React context for auth state
│   ├── demo-data.ts            # Seed data for demo mode
│   ├── format.ts               # Formatting utilities
│   ├── store.ts                # localStorage wrapper for demo
│   └── utils.ts                # cn() utility
├── types/index.ts              # TypeScript types
├── hooks/use-toast.ts          # Toast hook
└── Configuration files
```

---

## 2. Existing Frontend Pages & Components

### Customer-Facing Pages
| Page | Path | Status |
|------|------|--------|
| Homepage | `/` | ✅ Complete with hero, featured, recent, how-it-works, why-choose-us, insights preview, CTA |
| Browse Properties | `/properties` | ✅ Complete with search, filters (type, price, beds, baths, neighborhood), sort, infinite scroll |
| Property Details | `/properties/[id]` | ✅ Complete with gallery, contact protection, inquiry form, similar properties |
| Login | `/login` | ✅ Complete with validation, next-redirect, demo broker hint |
| Register | `/register` | ✅ Complete with validation, password confirmation, next-redirect |
| Account | `/account` | ✅ Complete with favorites grid, inquiry history |
| Market Insights | `/insights` | ✅ Complete with computed stats + broker observations (admin) |
| Guess the Price Game | `/game` | ✅ Complete with rounds, guessing, leaderboard |
| About | `/about` | ✅ Complete static page |

### Broker Dashboard Pages (protected by role check)
| Page | Path | Status |
|------|------|--------|
| Overview | `/dashboard/overview` | ✅ Complete with KPIs, charts, top properties, recent users |
| Properties | `/dashboard/properties` | ✅ Complete CRUD dialog, status management, featured toggle |
| Inquiries | `/dashboard/inquiries` | ✅ Complete with status dropdown, all inquiries |
| Customers | `/dashboard/customers` | ✅ Complete aggregated from inquiries |

### Key Components
- **PropertyCard**: Image, price, location, beds/baths/area, favorite, status badge, demo badge
- **PropertyGallery**: Carousel, full-screen dialog, video support, thumbnail strip
- **MediaPlaceholder**: Animated gradient placeholders for demo images
- **Header**: Navigation, auth dropdown with role-specific links
- **BottomNav**: Mobile bottom navigation (hidden on dashboard)
- **Charts**: AreaChartPane, BarChartPane using Recharts

---

## 3. Current Functionality Assessment

### ✅ Fully Implemented (Visual + Demo Data)
- Homepage with all sections
- Property browsing with search/filter/sort/pagination
- Property detail with image gallery and contact protection
- Authentication forms (login/register) with validation
- Customer account page (favorites, inquiries)
- Broker dashboard with full CRUD for properties
- Inquiry management with status updates
- Market insights with computed stats + admin observations
- Guess the House Price game with leaderboard
- Responsive design with mobile-first approach

### ⚠️ Implemented but Using Mock Data (localStorage)
All data operations currently use `lib/store.ts` (localStorage) and `lib/demo-data.ts`:
- Property listing, filtering, featured, details
- Property CRUD (create, update, delete/archive)
- Authentication (login, register, logout, me)
- Favorites (toggle, list)
- Inquiries (submit, mine, all, update status)
- Contact reveal (broker phone + WhatsApp)
- Analytics (overview with charts)
- Market insights (observations CRUD)
- Game (rounds, guesses, leaderboard)
- Event tracking (views, contact reveals, WhatsApp clicks, inquiries)

### 🔌 API Client Ready for Backend Integration
`lib/api.ts` already has:
- `API_BASE_URL` from `NEXT_PUBLIC_API_BASE_URL` env var
- Complete API method signatures matching backend requirements
- Automatic fallback to demo data when `API_BASE_URL` is unset
- Proper TypeScript types for all requests/responses
- Credentials: 'include' for cookie-based auth

### ❌ Missing / Requires Backend
- **No Go backend exists**
- **No PostgreSQL database**
- **No Cloudinary integration**
- **No real authentication (JWT, bcrypt)**
- **No real file uploads**
- **No server-side authorization**
- **No Docker setup**
- **No environment configuration**

---

## 4. Required Frontend Adjustments

### Minor Adjustments Needed
1. **Admin Login Page**: Create `/admin/login` page (currently broker logs in via `/login` with special phone)
2. **Admin Route Protection**: Add middleware or layout guard for `/admin/*` routes
3. **Environment Variables**: Add `.env.example` for frontend
4. **Error Boundaries**: Add error boundaries for better error handling
5. **Loading States**: Some pages could use more granular loading states

### No Major Redesign Needed
The frontend is well-structured, complete, and follows the design requirements. The API client in `lib/api.ts` is already designed to swap demo mode for real backend calls seamlessly.

---

## 5. Backend API Requirements

Based on the frontend's `lib/api.ts` and the project specification, the Go backend must implement:

### Authentication (`/api/v1/auth`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/register` | Register customer (name, phone, email?, password) |
| POST | `/login` | Login (phone, password) → JWT in HTTP-only cookie |
| POST | `/logout` | Clear cookie |
| GET | `/me` | Get current user from JWT |

### Properties (`/api/v1/properties`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | List with filters (q, type, minPrice, maxPrice, bedrooms, bathrooms, neighborhood, sort, status, page, pageSize, featured) |
| GET | `/:id` | Get property with media |
| POST | `/` | Create property (admin) |
| PUT | `/:id` | Update property (admin) |
| DELETE | `/:id` | Delete property (admin) |

### Media Uploads (`/api/v1/uploads`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/` | Upload media (Cloudinary), return metadata |
| DELETE | `/:id` | Delete media (admin) |

### Favorites (`/api/v1/favorites`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | List user's favorited properties |
| POST | `/:propertyId` | Add to favorites |
| DELETE | `/:propertyId` | Remove from favorites |

### Contact Protection (`/api/v1/contact`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/broker` | Get broker contact (auth required, records contact event) |
| POST | `/contact-events` | Track PHONE_REVEAL, WHATSAPP_CLICK, PHONE_CLICK |

### Inquiries (`/api/v1/inquiries`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/` | Submit inquiry (auth required) |
| GET | `/` | List (scope=mine for customer, all for admin) |
| PATCH | `/:id/status` | Update status (admin) |

### Analytics (`/api/v1/admin/analytics`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/overview` | Dashboard KPIs + chart data |
| GET | `/users` | User analytics |
| GET | `/properties` | Property analytics |
| GET | `/inquiries` | Inquiry analytics |

### Market Insights (`/api/v1/market-insights`, `/api/v1/admin/market-insights`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Public market observations |
| POST | `/` | Create observation (admin) |
| PUT | `/:id` | Update observation (admin) |
| DELETE | `/:id` | Delete observation (admin) |

### Game (`/api/v1/game`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/round` | Get current round property |
| POST | `/guess` | Submit guess |
| GET | `/leaderboard` | Get leaderboard |
| GET | `/guesses/mine` | Get user's guesses |

---

## 6. Proposed Integration Plan

### Phase 1: Backend Foundation (Week 1)
1. Create Go project structure
2. Set up PostgreSQL with migrations
3. Implement config, database, models
4. Implement JWT auth (register, login, logout, me)
5. Implement property CRUD with search/filter
6. Test with frontend (set `NEXT_PUBLIC_API_BASE_URL`)

### Phase 2: Media & Core Features (Week 2)
1. Cloudinary integration for uploads
2. Favorites API
3. Contact protection (broker phone reveal)
4. Inquiries API
5. Property view tracking

### Phase 3: Admin & Analytics (Week 3)
1. Admin authorization middleware
2. Dashboard analytics endpoints
3. Market insights CRUD (admin)
4. Transaction recording (admin only)

### Phase 4: Game & Polish (Week 4)
1. Game endpoints
2. Frontend integration testing
3. Docker Compose setup
4. Documentation & seed scripts

### Phase 5: Testing & Deployment Prep
1. Backend tests
2. E2E testing
3. Production Docker config
4. README with setup instructions

---

## 7. Database Schema (PostgreSQL)

```sql
-- Users
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(255),
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'CUSTOMER', -- CUSTOMER, ADMIN
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Properties
CREATE TABLE properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    property_type VARCHAR(20) NOT NULL, -- HOUSE, APARTMENT, VILLA, CONDOMINIUM, LAND
    price_etb NUMERIC(15,2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'ETB',
    location VARCHAR(255),
    neighborhood VARCHAR(100),
    city VARCHAR(100) NOT NULL DEFAULT 'Addis Ababa',
    area_sqm INTEGER,
    bedrooms INTEGER NOT NULL DEFAULT 0,
    bathrooms INTEGER NOT NULL DEFAULT 0,
    parking_spaces INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'AVAILABLE', -- AVAILABLE, RESERVED, SOLD, INACTIVE
    is_featured BOOLEAN NOT NULL DEFAULT false,
    broker_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Property Media
CREATE TABLE property_media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    media_type VARCHAR(10) NOT NULL, -- IMAGE, VIDEO
    media_url TEXT NOT NULL,
    thumbnail_url TEXT,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Favorites
CREATE TABLE favorites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, property_id)
);

-- Inquiries
CREATE TABLE inquiries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    message TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'NEW', -- NEW, CONTACTED, VIEWING_SCHEDULED, NEGOTIATING, COMPLETED, CANCELLED
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Property Views
CREATE TABLE property_views (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    session_identifier VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Contact Events
CREATE TABLE contact_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    property_id UUID REFERENCES properties(id) ON DELETE SET NULL,
    contact_type VARCHAR(20) NOT NULL, -- PHONE_REVEAL, WHATSAPP_CLICK, PHONE_CLICK
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Market Observations
CREATE TABLE market_observations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    neighborhood VARCHAR(100) NOT NULL,
    property_type VARCHAR(20),
    price_etb NUMERIC(15,2),
    area_sqm INTEGER,
    observation_date DATE NOT NULL DEFAULT CURRENT_DATE,
    source_description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Transactions (Admin only)
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE RESTRICT,
    buyer_id UUID REFERENCES users(id) ON DELETE SET NULL,
    seller_name VARCHAR(255) NOT NULL,
    final_sale_price_etb NUMERIC(15,2) NOT NULL,
    buyer_commission_rate NUMERIC(5,4) NOT NULL,
    seller_commission_rate NUMERIC(5,4) NOT NULL,
    buyer_commission_amount_etb NUMERIC(15,2) NOT NULL,
    seller_commission_amount_etb NUMERIC(15,2) NOT NULL,
    transaction_date DATE NOT NULL,
    payment_status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Game Rounds
CREATE TABLE game_rounds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    start_date DATE NOT NULL DEFAULT CURRENT_DATE,
    end_date DATE,
    is_active BOOLEAN NOT NULL DEFAULT true
);

-- Game Guesses
CREATE TABLE game_guesses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    round_id UUID NOT NULL REFERENCES game_rounds(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    guessed_etb NUMERIC(15,2) NOT NULL,
    actual_etb NUMERIC(15,2) NOT NULL,
    points INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(round_id, user_id)
);

-- Indexes
CREATE INDEX idx_properties_status ON properties(status);
CREATE INDEX idx_properties_city_neighborhood ON properties(city, neighborhood);
CREATE INDEX idx_properties_price ON properties(price_etb);
CREATE INDEX idx_properties_type ON properties(property_type);
CREATE INDEX idx_properties_featured ON properties(is_featured) WHERE is_featured = true;
CREATE INDEX idx_property_media_property ON property_media(property_id, display_order);
CREATE INDEX idx_favorites_user ON favorites(user_id);
CREATE INDEX idx_inquiries_user ON inquiries(user_id);
CREATE INDEX idx_inquiries_property ON inquiries(property_id);
CREATE INDEX idx_property_views_property ON property_views(property_id);
CREATE INDEX idx_contact_events_user ON contact_events(user_id);
CREATE INDEX idx_market_obs_neighborhood ON market_observations(neighborhood);
```

---

## 8. Next Steps

1. **Create Go backend project structure** in `/backend`
2. **Initialize Go module** and dependencies (gin, gorm, jwt, bcrypt, etc.)
3. **Create database migrations** using the schema above
4. **Implement configuration** with environment variables
5. **Build authentication system** first (register, login, JWT middleware)
6. **Implement property endpoints** with full search/filter
7. **Test frontend integration** by setting `NEXT_PUBLIC_API_BASE_URL=http://localhost:8080`

The frontend is production-ready and only needs the backend to be connected. All API contracts are defined in `lib/api.ts` and match the requirements specification.