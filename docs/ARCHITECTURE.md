# EpraHouses architecture

Brief map of the system as it exists in this repo. For setup instructions
see the root [README.md](../README.md).

## Components

```
Browser
  │  http://localhost:3000 (pages, client-side API calls)
  ▼
Next.js frontend (repo root: app/, components/, lib/)
  │  JSON over HTTP, Authorization: Bearer <JWT>
  │  base URL = NEXT_PUBLIC_API_URL, e.g. http://localhost:8080/api/v1
  ▼
Go/Gin backend (backend-go/)  ── /health, /api/v1/*
  │  pgx connection pool
  ▼
PostgreSQL 16
```

- **Frontend** — Next.js 13.5 App Router at the repository root (there is
  no `frontend/` directory). Public site under `app/(site)/` (home,
  properties, game, insights, login/register, account) and a broker/admin
  dashboard under `app/dashboard/`. API access goes through `lib/api.ts`;
  auth state through `lib/auth-context.tsx`. `NEXT_PUBLIC_API_URL` is
  inlined at build time, so it must be browser-reachable and include
  `/api/v1`.
- **Backend** — Go/Gin service in `backend-go/`, Clean Architecture:
  `internal/domain` (entities, enums, value objects, errors),
  `internal/application` (DTOs, ports, services),
  `internal/infrastructure` (config, database + migrations, repositories,
  security/JWT, email, media storage), and
  `internal/presentation` (handlers, middleware, `router.go`).
  Entry point: `cmd/server/main.go`. It connects to Postgres, runs
  migrations, wires repositories → services → handlers → router, and
  serves on `SERVER_PORT` (default 8080) with graceful shutdown.
- **Database** — PostgreSQL 16. Schema is created by versioned migrations
  in `internal/infrastructure/database/migrations.go`, applied
  automatically at backend startup (tracked in `schema_migrations`).
- **Legacy `backend/`** — the original C++/Drogon implementation plus an
  older Go copy, with its own Docker/Nginx files. It is kept for reference
  only: not built by the root Compose stack, not the source of truth for
  the API, and not to be extended. All new work goes in `backend-go/` and
  the root frontend.

## Request flow

1. The browser loads pages from Next.js (port 3000). Data calls go
   directly from the browser to the Go API (`NEXT_PUBLIC_API_URL`), not
   through a Next.js proxy.
2. Gin middleware applies CORS (allow-list: `localhost:3000/3001` and
   `127.0.0.1` equivalents), recovery, and request logging.
3. Public routes (property list/detail/featured/similar, market insights,
   broker contact reveal, auth register/login/refresh, password reset,
   email verification) need no token. Everything else requires
   `Authorization: Bearer <access token>`; admin routes additionally
   require the `ADMIN` role.
4. Handlers bind/validate DTOs, call application services, which enforce
   business rules (e.g. only `DELALA` users create properties, only the
   owner edits a listing) and use repository ports implemented with pgx
   against Postgres.
5. Responses are bare DTO JSON (no envelope) on success, and
   `{success: false, message, errorCode}` on error. `GET /health`
   returns `{"status":"ok"}` outside the `/api/v1` prefix.

There is no separate "publish" step for listings: creating a property
with `status: "AVAILABLE"` makes it publicly listable (`RESERVED`, `SOLD`,
`INACTIVE` are the other statuses).

## Auth flow

- Identity is the **phone number** (Ethiopian format `+2519XXXXXXXX` or
  `09XXXXXXXX`, normalized to `+251…`); email is optional. Passwords are
  bcrypt-hashed.
- `POST /api/v1/auth/register` creates a `CUSTOMER` (or a `DELALA` broker
  when `role: "DELALA"` is supplied) and returns
  `{accessToken, refreshToken, user}`. `POST /api/v1/auth/login` does the
  same for existing users. Roles are `CUSTOMER`, `DELALA` (broker), and
  `ADMIN`/`SUPER_ADMIN`; admins can also create brokers (`POST /api/v1/admin/delalas`)
  and change user roles. `ADMIN` itself is never self-registered.
- Access tokens are HS256 JWTs signed with `JWT_SECRET` (default lifetime
  15 minutes, `JWT_ACCESS_TOKEN_EXPIRY_MINUTES`). Refresh tokens (default
  7 days, `JWT_REFRESH_TOKEN_EXPIRY_DAYS`) are exchanged at
  `POST /api/v1/auth/refresh`; `POST /api/v1/auth/logout` invalidates the
  refresh token. `GET /api/v1/auth/me` returns the current user.
- Forgot/reset-password and email-verification endpoints exist; codes are
  emailed only when `SMTP_*` is configured.
- On startup, `ADMIN_PHONE` + `ADMIN_PASSWORD` (≥12 chars) seed a
  `SUPER_ADMIN` account if none exists for that phone; without both, no
  admin is created. `BROKER_DEFAULT_*` similarly seeds the primary broker
  contact. See README "Admin account".

## Data model

Tables created by `migrations.go`:

| Table | Purpose |
|---|---|
| `users` | Accounts: phone (unique), optional email, password hash, role (`CUSTOMER`/`DELALA`/`ADMIN`), active flag. |
| `properties` | Listings: broker FK, title/description, type, `price_etb`, location/neighborhood/city, area, rooms, parking, status, featured flag, views. |
| `property_media` | Image/video URLs per property, thumbnail, display order, primary flag. |
| `property_features` | Feature strings per property. |
| `favorites` | User ↔ property saves. |
| `inquiries` | Buyer inquiries on properties, with workflow status. |
| `property_views` | View tracking per property/user. |
| `contact_events` | Phone-reveal / WhatsApp / phone-click tracking. |
| `delala_contacts` | Broker contact details (phone/WhatsApp) shown to buyers. |
| `market_observations` | Admin-entered market data behind neighborhood stats and price trends. |
| `transactions` | Payment/transaction records managed by admins. |
| `audit_logs` | Who did what: action, entity, old/new values, IP, user agent. |
| `game_rounds`, `game_guesses` | Price-guessing game rounds and user guesses/points. |
| `schema_migrations` | Applied migration versions. |

## External services

Both integrations are optional (`internal/infrastructure/email`,
`internal/infrastructure/cloudinary`):

- **Media storage / Cloudinary** — property media uploads go to Cloudinary
  when `CLOUDINARY_CLOUD_NAME` / `CLOUDINARY_API_KEY` /
  `CLOUDINARY_API_SECRET` are set; otherwise files are stored locally
  under `UPLOAD_DIR` (default `uploads`, `/app/uploads` on a named volume
  in Compose) and served by the backend under `/uploads/…`, with
  `PUBLIC_BASE_URL` making those URLs absolute. The frontend renders
  remote images unoptimized (`images.unoptimized` in `next.config.js`),
  with `remotePatterns` pre-listed for Cloudinary/Unsplash/localhost if
  optimization is enabled later.
- **Email (SMTP)** — verification/reset emails are sent via
  `SMTP_HOST` / `SMTP_PORT` / `SMTP_USER` / `SMTP_PASS` / `SMTP_FROM`
  when configured; without them, email delivery is disabled (the backend
  warns about this in production mode).

## Local topology

Root `docker-compose.yml` runs Postgres (`postgres:16-alpine`, host port
5437, named volume), the backend (built from `backend-go/Dockerfile`,
healthchecked on `/health`, starts after Postgres is healthy), and the
frontend (built from `Dockerfile.frontend`, `npm start` on 3000, starts
after the backend is healthy). `backend-go/docker-compose.yml` is a
backend-only variant; run one stack or the other, not both.
