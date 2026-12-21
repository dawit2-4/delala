# EpraHouses

EpraHouses is a real-estate marketplace for Ethiopia. Buyers ("customers") browse
and search property listings, save favorites, send inquiries to brokers, and
play a price-guessing game. Brokers ("delalas") publish and manage listings
and handle inquiries. Admins manage users, brokers, listings, transactions,
market insights, and audit logs.

Authentication is phone-number based (Ethiopian format: `+2519XXXXXXXX` or
`09XXXXXXXX`) with JWT access/refresh tokens. Prices are in Ethiopian birr
(ETB).

Location selection uses a searchable catalogue of Ethiopian cities and Addis
Ababa neighborhoods (`lib/locations.ts`); picking a known place prefills an
approximate map pin, and free-text custom locations are always allowed.
Price fields show thousands separators while typing (whole ETB). Listing
descriptions are optional. The mortgage calculator ships illustrative
Ethiopian bank presets (down payment / rate / term) — confirm current terms
with your bank.

## Architecture at a glance

| Piece | Where | Stack | Local URL |
|---|---|---|---|
| Frontend | repo **root** (`app/`, `components/`, `lib/`) | Next.js 13.5, React 18, TypeScript, Tailwind | http://localhost:3000 |
| Backend API | `backend-go/` | Go, Gin, pgx, JWT | http://localhost:8080 (`/api/v1`, health at `/health`) |
| Database | — | PostgreSQL 16 | `localhost:5437` (host) |
| Legacy backend | `backend/` | C++/Drogon + an old Go copy | **do not use** — see below |

The frontend is at the repository root, not in a `frontend/` subfolder. The
Go backend in `backend-go/` is the only supported backend. `backend/` is the
legacy implementation kept for reference only: do not build, run, or extend
it, and do not copy configuration from it.

Database migrations are defined in
`backend-go/internal/infrastructure/database/migrations.go` and run
automatically when the backend starts. There is no separate migration step,
and a fresh database starts empty unless you opt in to demo data with
`SEED_DEMO_DATA=true` (see "Demo data" below).

More detail: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Prerequisites

- **Docker option:** Docker Desktop (or Docker Engine + Compose v2).
- **Local option:** Node.js 20+ with npm, Go (see `backend-go/go.mod` for
  the exact version), and PostgreSQL 16 (local install or just the Postgres
  container from Compose).

## Option A — Docker Compose (full stack)

From the repo root:

```bash
cp .env.example .env
docker compose up --build
```

PowerShell:

```powershell
Copy-Item .env.example .env
docker compose up --build
```

Then open:

- Frontend: http://localhost:3000
- API health: http://localhost:8080/health
- API base: http://localhost:8080/api/v1

What the root `docker-compose.yml` runs:

- `postgres` — `postgres:16-alpine`, named volume `delala_postgres_data`,
  host port `5437` (override with `POSTGRES_PORT`), healthchecked with
  `pg_isready`.
- `backend` — built from `backend-go/Dockerfile`, wired to the `postgres`
  service, healthchecked against `GET /health`. It starts only after
  Postgres is healthy, and runs migrations on startup.
- `frontend` — built from `Dockerfile.frontend` (repo root), runs
  `npm start` on port 3000, starts after the backend is healthy.

Important details:

- **`.env` is required.** Compose refuses to start without `JWT_SECRET`
  (it uses a `${JWT_SECRET:?…}` guard). Copying `.env.example` provides a
  dev-only placeholder; replace it with a long random value for anything
  beyond your own machine. The Postgres credentials in `.env.example` are
  likewise local-dev defaults only.
- **`NEXT_PUBLIC_API_URL` is baked into the frontend at build time**
  (Next.js inlines `NEXT_PUBLIC_*` variables into the browser bundle). It
  must be an address the *browser* can reach — locally
  `http://localhost:8080/api/v1`, not the Compose service name. After
  changing it, rebuild: `docker compose build frontend && docker compose up -d frontend`.
- `backend-go/docker-compose.yml` is a backend-only stack (Postgres +
  backend). Do not run it at the same time as the root stack; ports and
  container names would clash. Prefer the root file.
- Stop with `docker compose down`. Add `-v` only if you also want to delete
  the database volume (`docker compose down -v` destroys all local data).

### Verifying the Docker stack (Windows)

Docker is not available in every dev environment, so verify on your machine:

```powershell
Copy-Item .env.example .env
docker compose up --build -d
docker compose ps            # all three services up; postgres/backend/frontend healthy
Invoke-RestMethod http://localhost:8080/health   # expect status = ok
# open http://localhost:3000 in a browser
docker compose logs -f backend   # migrations + "Server starting on port 8080"
docker compose down
```

Then run the smoke test against the running stack (see "Smoke test" below).

## Option B — Local development (no app containers)

You need Postgres reachable at `localhost:5437` with database `delala`,
user `delala_user`, password `delala_password` (the backend defaults), or
adjust the backend `.env` to match your Postgres. The easiest way to get
exactly that is to run only the Postgres service from Compose:

```bash
docker compose up -d postgres
```

(or create the database/user in a local PostgreSQL 16 install and set
`DATABASE_PORT=5432` in `backend-go/.env`.)

### 1. Backend

```bash
cd backend-go
cp .env.example .env   # edit if your Postgres/JWT settings differ
go run ./cmd/server
```

PowerShell:

```powershell
cd backend-go
Copy-Item .env.example .env
go run ./cmd/server
```

The API listens on http://localhost:8080; check http://localhost:8080/health.
Migrations run automatically on startup.

### 2. Frontend

From the repo root, in a second terminal:

```bash
cp .env.example .env   # provides NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
npm install
npm run dev
```

PowerShell:

```powershell
Copy-Item .env.example .env
npm install
npm run dev
```

Open http://localhost:3000. Note the backend's CORS allow-list currently
covers `localhost:3000`/`3001` (and `127.0.0.1` equivalents), so use one of
those origins for the frontend during development.

## Environment variables

### Frontend (root `.env`, also used by root Compose)

| Variable | Default / example | Notes |
|---|---|---|
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080/api/v1` | Browser-reachable API base, **must include `/api/v1`**. Baked in at build time. |

Root `.env` additionally carries the Compose-only variables
(`POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_PORT`,
`BACKEND_PORT`, `FRONTEND_PORT`) and passes the backend variables below
through to the backend container. See `.env.example` for the full list.

### Backend (`backend-go/.env`, or container environment)

| Variable | Default | Notes |
|---|---|---|
| `DATABASE_URL` | empty | Optional connection string (`postgres://user:pass@host:port/db?sslmode=…`). When set (e.g. Render) it takes precedence over the discrete `DATABASE_*` fields below. |
| `DATABASE_HOST` | `localhost` | `postgres` inside Compose. |
| `DATABASE_PORT` | `5437` | Host port of the Compose Postgres; `5432` inside Compose / for a local install. |
| `DATABASE_USER` | `delala_user` | |
| `DATABASE_PASSWORD` | *(none in code)* | Set in `.env`; Compose supplies the dev default. Required in production. |
| `APP_ENV` | `development` | `development` / `production` / `test`. Production enforces a strong `JWT_SECRET`, DB password, and non-`*` CORS origins. |
| `DATABASE_NAME` | `delala` | |
| `DATABASE_SSL_MODE` | `disable` | |
| `DATABASE_POOL_SIZE` | `10` | |
| `JWT_SECRET` | *(none)* | Required by root Compose. In development an unset/placeholder value makes the backend generate an ephemeral secret (tokens invalid after restart); production requires ≥32 random chars. |
| `JWT_ACCESS_TOKEN_EXPIRY_MINUTES` | `15` | |
| `JWT_REFRESH_TOKEN_EXPIRY_DAYS` | `7` | |
| `SERVER_HOST` | `0.0.0.0` | |
| `SERVER_PORT` | `8080` | Local/Compose listen port. |
| `PORT` | *(unset)* | When set (managed hosts such as Render inject it), takes precedence over `SERVER_PORT`. |
| `FRONTEND_URL` | `http://localhost:3000` | Frontend origin(s) for CORS; comma-separated list allowed. |
| `UPLOAD_DIR` | `uploads` | Local media upload directory, served under `/uploads/`. Compose sets `/app/uploads` on a named volume. |
| `PUBLIC_BASE_URL` | empty | Optional; makes uploaded-file URLs absolute (Compose: `http://localhost:8080`). |
| `CLOUDINARY_CLOUD_NAME` / `CLOUDINARY_API_KEY` / `CLOUDINARY_API_SECRET` | empty | Optional media hosting. Empty = local uploads. |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USER` / `SMTP_PASS` / `SMTP_FROM` | empty / `587` / empty / empty / empty | Optional; verification/reset emails. Empty = email not configured. |
| `BROKER_DEFAULT_PHONE` / `BROKER_DEFAULT_WHATSAPP` / `BROKER_DEFAULT_FULL_NAME` | empty / empty / `EpraHouses Support` | Optional default broker contact. |
| `ADMIN_PHONE` / `ADMIN_PASSWORD` / `ADMIN_FULL_NAME` / `ADMIN_EMAIL` | empty / empty / `Super Admin` / empty | Optional admin seed account — see below. |
| `SEED_DEMO_DATA` | `false` | Optional demo brokers/listings/insights — see "Demo data" below. Refused in production. |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | empty | Optional "Login with Google" — both required to enable. See "Login with Google" below. |
| `GOOGLE_REDIRECT_URL` | `http://localhost:8080/api/v1/auth/google/callback` | Must exactly match an authorized redirect URI on the Google OAuth client. |

Email and Cloudinary are optional: without `SMTP_*` no verification/reset
email is sent, and without `CLOUDINARY_*` uploaded media is stored locally
under `UPLOAD_DIR` and served by the backend at `/uploads/…`.

### Admin account

Public registration creates a **customer** account by default, or a
**broker** (delala) account when registering with `role: "DELALA"`. Only
brokers can create properties. Admins can also create brokers
(`POST /api/v1/admin/delalas`) and change user roles.

On startup the backend seeds a `SUPER_ADMIN` account from `ADMIN_PHONE`,
`ADMIN_PASSWORD`, `ADMIN_FULL_NAME`, and `ADMIN_EMAIL` — but only when both
`ADMIN_PHONE` and `ADMIN_PASSWORD` are set; there is no default admin.
`ADMIN_PASSWORD` must be at least 12 characters and `ADMIN_PHONE` must be
Ethiopian format (e.g. `+2519XXXXXXXX`), otherwise the backend refuses to
start. Set them in `.env` (Compose) or `backend-go/.env` (local), restart
the backend, and log in with that phone/password. Seeding never modifies an
existing account: if the phone already belongs to a non-admin user it logs
a warning and leaves it alone. Similarly, `BROKER_DEFAULT_PHONE` /
`BROKER_DEFAULT_WHATSAPP` seed the platform's primary broker contact when
set.

### Login with Google

Optional and off by default: without `GOOGLE_CLIENT_ID` and
`GOOGLE_CLIENT_SECRET` the "Continue with Google" button is hidden and
the Google endpoints report not-configured. Phone/password login is
unaffected either way.

How it works: the backend runs the OAuth 2.0 authorization-code flow
(state + PKCE), verifies Google's ID token (signature, issuer, audience,
expiry), and requires a Google-verified email. If that email belongs to
an existing EpraHouses account, Google is linked to it and the role is
preserved (a broker stays a broker); otherwise a new customer account is
created with no phone and no password (one can be set later from the
account page). New passwords everywhere must be strong: at least 10
characters with at least 3 of lowercase/uppercase/numbers/symbols, and
the register/reset/change-password forms include a strength meter and a
"Generate strong password" button.

One-time Google Cloud setup:

1. Go to <https://console.cloud.google.com/> and create (or pick) a
   project.
2. **APIs & Services → OAuth consent screen**: choose **External**, fill
   in the app name (EpraHouses) and your support email, save. While the app
   is in "Testing" status, add your own Google account under
   **Test users** or sign-in will be blocked for you.
3. **APIs & Services → Credentials → Create credentials → OAuth client
   ID**, application type **Web application**.
4. Under **Authorized redirect URIs** add exactly:
   `http://localhost:8080/api/v1/auth/google/callback`
   (for production, add your real backend URL the same way, e.g.
   `https://api.example.com/api/v1/auth/google/callback`, and set
   `GOOGLE_REDIRECT_URL` to match).
5. Copy the **Client ID** and **Client secret** into your real `.env`
   (root `.env` for Compose, `backend-go/.env` for a local backend) as
   `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET`. Never commit the secret.
6. Restart/recreate the backend (`docker compose up -d backend`) and
   reload the login page — the Google button appears.

### Demo data

A fresh database starts empty — no listings, so the homepage, insights
and the price-guessing game have nothing to show (the game needs at
least one **published** property to build a round). For local
development and demos, set `SEED_DEMO_DATA=true` in `.env` (Compose) or
`backend-go/.env` (local) and restart the backend. On startup it creates,
idempotently (restarting never duplicates rows or overwrites edits):

- 3 demo brokers and 1 demo customer (logins below),
- 10 Addis Ababa listings (9 published/`AVAILABLE`, 2 featured, 1
  reserved) with features, gradient-placeholder media and approximate
  neighborhood coordinates, so they appear on the browse map (listings
  seeded before coordinates existed get them backfilled on the next
  seeded startup, only where both coordinates are still empty),
- 8 market-insight observations.

Demo logins (phone / password `Demo1234!` for all):

| Role | Phone |
|---|---|
| Broker — Almaz Tesfaye | `0911000001` |
| Broker — Dawit Bekele | `0911000002` |
| Broker — Sara Alemu | `0911000003` |
| Customer — Hanna Girma | `0911000004` |

> ⚠️ Demo accounts share a documented password. Never enable
> `SEED_DEMO_DATA` on a shared or production deployment — the backend
> refuses to seed when `APP_ENV=production`, but a development-mode
> server reachable by others is still exposed. To remove demo data,
> wipe the database volume (`docker compose down -v`) and start again
> with the flag off.

## Ports and URLs

| Service | URL / address |
|---|---|
| Frontend | http://localhost:3000 |
| Backend health | http://localhost:8080/health |
| Backend API | http://localhost:8080/api/v1 (e.g. `GET /api/v1/properties`) |
| Postgres (host) | `localhost:5437`, db `delala` |
| Postgres (inside Compose) | `postgres:5432` |

## Smoke test

With the backend and database running (either option above):

```bash
./scripts/smoke-test.sh` and the deeper `scripts/journey-test.py
# with a seeded admin (also enables broker creation + audit-log checks):
ADMIN_PHONE=+2519XXXXXXXX ADMIN_PASSWORD='…' ./scripts/smoke-test.sh
```

The script registers a fresh buyer, logs in, refreshes the token, obtains a
broker account, creates a property (status `AVAILABLE` — there is no
separate publish endpoint), searches for it, favorites/unfavorites it,
submits an inquiry, lists inquiries as the broker, plays a game round, and
checks admin audit logs when admin credentials are provided. It prints a
PASS/FAIL/SKIP line per step and exits non-zero on any failure. Each run
uses unique phone numbers/emails, so it is safe to re-run.

Requirements: `bash`, `curl`, `python3`. On Windows, run it under Git Bash
or WSL, or use the reduced native version:

```powershell
.\scripts\smoke-test.ps1
$env:ADMIN_PHONE = "+2519XXXXXXXX"; $env:ADMIN_PASSWORD = "…"; .\scripts\smoke-test.ps1
```

(If PowerShell blocks the script, run
`Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass` first.)

## Tests and checks

Backend (from `backend-go/`):

```bash
go test ./...
go vet ./...
```

Frontend (from the repo root):

```bash
npm run typecheck   # tsc --noEmit
npm run lint        # next lint
npm run build       # production build
node scripts/verify-utils.mjs  # price/mortgage/location util checks
```

## Project structure

```
.
├── app/                  Next.js App Router pages (site + dashboard)
├── components/           React components (layout, property, dashboard, ui)
├── lib/                  API client, auth context, formatting, demo data
├── hooks/  types/        Shared hooks and TypeScript types
├── backend-go/           Go/Gin API (the supported backend)
│   ├── cmd/server/       Entry point
│   └── internal/         Clean Architecture: domain, application,
│                         infrastructure (config, database, repositories),
│                         presentation (handlers, middleware, router)
├── backend/              LEGACY C++/Drogon + old Go copy — do not use
├── scripts/              Smoke tests (bash + PowerShell)
├── docs/                 Architecture notes
├── docker-compose.yml    Full-stack local dev (postgres + backend + frontend)
├── Dockerfile.frontend   Frontend image
├── .env.example          Root env example (frontend + Compose)
└── netlify.toml          Netlify deploy config for the frontend
```

## Deployment

Production deployment is **Render** (Go API + PostgreSQL, declared in
[`render.yaml`](render.yaml)) + **Vercel** (Next.js frontend — Vercel hosts
the frontend only). The full click-by-click guide, including env vars,
free-tier caveats, smoke checklist and troubleshooting, is in
[`DEPLOYMENT.md`](DEPLOYMENT.md).

In short: apply the Render Blueprint (secrets are prompted in the
dashboard, never committed; `JWT_SECRET` is Render-generated and
`DATABASE_URL` is wired from the managed database), verify
`https://<service>.onrender.com/health`, import the repo into Vercel with
root directory `./` and `NEXT_PUBLIC_API_URL=https://<service>.onrender.com/api/v1`,
then set `FRONTEND_URL` on Render to the exact Vercel URL and redeploy
the backend. The backend binds Render's injected `PORT` and prefers
`DATABASE_URL` when set; local/Compose runs are unchanged
(`SERVER_PORT` + discrete `DATABASE_*`).

Notes:

- Cloudinary is required for real use (container disk is wiped on
  redeploy) and SMTP for verification/reset email in production.
- `netlify.toml` is a leftover alternative frontend config; the chosen
  deployment is Vercel. The root Compose file is a local-dev stack, not
  a production deployment.

## Known limitations

- Without `SMTP_*` configured, verification/reset emails are not sent
  (in development the code is logged server-side; in production the backend
  fails loudly instead of pretending). Accounts without an email cannot
  reset their password — there is no SMS provider yet.
- Without `CLOUDINARY_*`, media uploads are stored on local disk
  (`UPLOAD_DIR`) and served by the backend at `/uploads/...`; use a
  persistent volume in production or configure Cloudinary.
- Login is not blocked for unverified email (phone number is the primary
  identity); `emailVerified` is exposed for future enforcement.
- Auth rate limiting is per backend instance (in-memory).
- There is no endpoint to create a transaction record yet; admins can list
  transactions and update their status.
- A fresh database starts empty by default; listings appear only after a
  broker creates and publishes them. For local dev/demos, opt in to demo
  data with `SEED_DEMO_DATA=true` (see "Demo data" above), and seed the
  admin via `ADMIN_*` env vars.
- `backend/` is the legacy C++/Drogon implementation plus an older Go copy.
  It is kept for reference only — do not build or deploy it. The supported
  backend is `backend-go/`.
- Access/refresh tokens are stored in browser localStorage (standard for
  this SPA-style frontend); keep the frontend origin trusted and HTTPS in
  production.

## Verification performed for the completion release (2026-12-14)

- Backend: `go vet ./...`, `go build ./...`, `go test ./...` — all pass,
  including a skip-guarded repository integration test against a fresh
  PostgreSQL 16 (migrations applied from empty, idempotent on rerun).
- Frontend: `npm run typecheck`, `npm run lint`, `npm run build` — all pass.
- Live stack (local PostgreSQL 16 + backend + production frontend):
  `scripts/smoke-test.sh` 29/29 and `scripts/journey-test.py` 37/37 checks
  passed, covering auth/refresh/reuse-revocation, draft→publish, search and
  price filters, image upload + serving, favorites, inquiries, contact
  reveal, broker analytics, admin users/feature/insights/audit, and the
  price game. All frontend routes returned HTTP 200; CORS preflight from
  the frontend origin succeeded.
- Docker Compose was verified by inspection and YAML validation only (no
  Docker on the verification machine); follow the Windows steps above for
  the first Compose run.
