# EpraHouses Backend - Go/Gin Implementation

Go/Gin backend for the EpraHouses real-estate marketplace, following Clean
Architecture (domain / application / infrastructure / presentation).

## Conventions that matter

- **Money is whole ETB on the wire.** `priceEtb`, `guessedEtb`, `actualEtb`,
  `minPrice`/`maxPrice`, market prices and transaction amounts are whole
  Ethiopian birr in requests and responses. The database stores cents;
  conversion happens in the DTO/repository layer.
- **Roles:** `CUSTOMER`, `DELALA` (broker), `SUPER_ADMIN`. Registration accepts
  an optional `role` of `CUSTOMER` or `DELALA` (default `CUSTOMER`);
  `SUPER_ADMIN` can never be self-registered.
- **Property status:** `AVAILABLE`, `RESERVED`, `SOLD`, `INACTIVE`.
  `INACTIVE` is a draft/unpublished listing. New properties default to draft;
  publish with `PUT /api/v1/properties/:id/status`. Public lists default to
  `AVAILABLE` and never expose drafts.
- **Pagination:** list endpoints return `{items, total, page, pageSize}`;
  featured/similar/market lists return `{items: [...]}`. Lists serialize as
  `[]`, never `null`.
- **Errors:** `{success: false, message, errorCode, details?}` with no
  internal details leaked.

## Auth

- bcrypt password hashing; HS256 JWT access tokens (short-lived) with a
  `typ` claim so access and refresh tokens are not interchangeable.
- Refresh tokens are stored server-side as SHA-256 hashes, **rotated on every
  refresh**, and revocable: logout, password change/reset and admin
  deactivation revoke sessions. Reusing a rotated token revokes all of the
  user's sessions.
- Email verification and password reset use cryptographically random 6-digit
  codes stored only as HMAC hashes, single-use, with expiry (30 / 15 minutes)
  and a 5-attempt limit. Forgot-password always returns a generic success so
  it does not reveal whether an account exists. Accounts without an email
  address cannot receive reset codes (no SMS provider is integrated).
- Email is sent over real SMTP when `SMTP_HOST`/`SMTP_PORT`/`SMTP_USER`/
  `SMTP_PASS`/`SMTP_FROM` are configured. In `APP_ENV=development` without
  SMTP, verification/reset codes are logged server-side so local flows work.
  In production without SMTP, sending fails loudly instead of pretending.
- Login is not blocked for unverified email; `emailVerified` is exposed on
  the user/`/auth/me` response for the frontend to nudge verification.
- Auth endpoints are rate-limited per IP (in-memory token bucket, per
  instance): login/register/refresh/verify 20/min; forgot/reset/resend
  5 per 5 minutes.

## Media

- `POST /api/v1/properties/media` attaches an existing URL
  (`http(s)://...` or a previously uploaded `/uploads/...` path).
- `POST /api/v1/properties/media/upload` accepts multipart form data
  (`file` + `propertyId`), max 10 MiB, content-sniffed allowlist
  (JPEG/PNG/WebP/GIF/MP4/WebM, extension must match content).
- Storage: if all Cloudinary credentials are configured, uploads go to
  Cloudinary via its signed HTTP API; otherwise files are stored on local
  disk under `UPLOAD_DIR` (default `uploads`) with random filenames and
  served at `/uploads/<file>`. Set `PUBLIC_BASE_URL` to return absolute URLs.
- Media create/delete/set-primary enforce property ownership in the service
  layer. Deleting media/property removes managed stored files.

## Prerequisites

- Go 1.26+ (see `go.mod`)
- PostgreSQL 16+
- Docker & Docker Compose (optional, for containerized deployment)

## Getting Started

```bash
cd backend-go
cp .env.example .env   # fill in real values; never commit .env
docker compose up -d postgres   # or use your own PostgreSQL
go run ./cmd/server
```

API at http://localhost:8080, health at `/health` and `/api/v1/health`.

Production (`APP_ENV=production`) refuses to start with a missing/weak/
placeholder `JWT_SECRET` (< 32 chars), missing `DATABASE_PASSWORD`, or a
missing/`*` `FRONTEND_URL`. In development a missing JWT secret generates an
ephemeral one (sessions reset on restart) and localhost CORS origins are
allowed in addition to `FRONTEND_URL`.

### Seeding

- Super admin: set `ADMIN_PHONE` and `ADMIN_PASSWORD` (≥ 12 chars); the
  account is created once on startup. There is no default admin. An existing
  non-admin account with that phone is never escalated.
- Platform primary contact: set `BROKER_DEFAULT_PHONE` (and optionally
  `BROKER_DEFAULT_WHATSAPP`, `BROKER_DEFAULT_FULL_NAME`).

### Docker

`docker-compose.yml` runs backend + PostgreSQL only (secrets via environment
substitution; `DATABASE_PASSWORD` and `JWT_SECRET` are required). The
Dockerfile is multi-stage, runs as a non-root user, and health-checks
`/health` with BusyBox `wget`.

```bash
DATABASE_PASSWORD=... JWT_SECRET=... docker compose up -d --build
```

## API Endpoints

All under `/api/v1` unless noted. (A) = authenticated, (B) = DELALA or
SUPER_ADMIN, (S) = SUPER_ADMIN.

### Authentication
- `POST /auth/register` — optional `role: CUSTOMER|DELALA`
- `POST /auth/login`, `POST /auth/refresh` (rotates), `POST /auth/logout` (A)
- `GET /auth/me` (A), `POST /auth/change-password` (A)
- `POST /auth/forgot-password`, `POST /auth/reset-password`
- `POST /auth/verify-email`, `POST /auth/resend-verification`

### Properties
- `GET /properties` — public; filters `q`, `propertyType`, `minPrice`,
  `maxPrice` (whole ETB), `bedrooms`, `bathrooms`, `neighborhood`, `city`,
  `status`, `featured`, `sort`, `page`, `pageSize`
- `GET /properties/featured`, `GET /properties/:id`,
  `GET /properties/:id/similar`, `POST /properties/:id/views`
- `GET /properties/my` (B) — own listings, all statuses
- `POST /properties` (B), `PUT /properties/:id` (B), `DELETE /properties/:id` (B)
- `PUT /properties/:id/status` (B) — publish/unpublish/reserve/sell
- `POST /properties/media` (B) — attach by URL
- `POST /properties/media/upload` (B) — multipart file upload
- `DELETE /properties/:id/media/:mediaId` (B)
- `PUT /properties/:id/media/:mediaId/primary` (B)
- `GET /uploads/:filename` — locally stored uploads (root path, no `/api/v1`)

### Favorites
- `POST /favorites` (A), `GET /favorites` (A, real property items),
  `GET /favorites/:propertyId/check` (A), `DELETE /favorites/:propertyId` (A)

### Inquiries
- `POST /inquiries` (A), `GET /inquiries/my` (A)
- `GET /inquiries/broker` (B) — all inquiries across the broker's properties
- `GET /inquiries/property/:propertyId` (B, owner/admin)
- `PUT /inquiries/:id/status` (B, owner/admin)

### Contacts
- `GET /contacts/delalas/:delalaId` (A) — reveals broker phone/WhatsApp and
  records a `PHONE_REVEAL` event server-side
- `POST /contacts/events` (A), `GET /contacts/events` (B),
  `GET /contacts/analytics` (B)

### Analytics
- `GET /analytics/me` (B), `GET /analytics/properties` (B)
- `GET /analytics/overview` (S), `GET /analytics/delalas/:delalaId` (S),
  `GET /analytics/top-properties` (S) — day/location pairs are `{key, value}`

### Market Insights
- `GET /market-insights`, `GET /market-insights/neighborhood-stats`,
  `GET /market-insights/price-trends` (whole ETB)
- `POST /market-insights` (S), `PUT /market-insights/:id` (S),
  `DELETE /market-insights/:id` (S)

### Game
- `GET /game/round` (A) — real persisted round UUID; the property's
  `priceEtb` is `0` so the answer never leaks
- `POST /game/guess` (A) — `guessedEtb` in whole ETB, one guess per round
- `GET /game/leaderboard` (A), `GET /game/history` (A), `GET /game/rank` (A)

### Admin (S)
- `POST /admin/delalas`, `GET /admin/delalas`,
  `PUT /admin/delalas/:id/activate`, `PUT /admin/delalas/:id/deactivate`
- `GET /admin/customers`, `GET /admin/users`, `PUT /admin/users/:id/role`
- `GET /admin/properties`, `PUT /admin/properties/:id/feature`
  (body `{isFeatured: bool}`, omitted = feature), `DELETE /admin/properties/:id`
- `GET /admin/transactions`, `PUT /admin/transactions/:id/status`
- `GET /admin/analytics`, `GET /admin/stats`, `GET /admin/audit-logs`
- Admin mutations write audit logs with actor, action and old/new values.

## Database Migrations

Embedded migrations in `internal/infrastructure/database/migrations.go` run
automatically on startup under an advisory lock and are idempotent on
restart. They include `auth_codes` / `refresh_tokens` tables, the
`delala_contacts.user_id` link, corrected indexes (including the former
`idx_transactions_broker`, which indexed the wrong column), role
normalization (`ADMIN` → `SUPER_ADMIN`) and check constraints.

## Environment Variables

See `.env.example` for the full list with safe placeholders: `APP_ENV`,
`DATABASE_*`, `JWT_*`, `FRONTEND_URL`, `SERVER_HOST`/`SERVER_PORT`,
`UPLOAD_DIR`, `PUBLIC_BASE_URL`, `CLOUDINARY_*`, `SMTP_*`,
`BROKER_DEFAULT_*`, `ADMIN_*`.

## Testing

```bash
go vet ./...
go build ./...
go test ./...
```

Repository integration tests are skip-guarded; point them at a throwaway
database (it is wiped):

```bash
DELALA_TEST_DATABASE_URL="postgres://user:pass@127.0.0.1:5432/delala_test?sslmode=disable" \
  go test ./internal/infrastructure/repositories/ -run Integration -v
```

## License

This project is part of the EpraHouses real estate platform.
