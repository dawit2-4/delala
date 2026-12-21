# Deploying EpraHouses (Render backend + Vercel frontend)

EpraHouses is two deployables:

| Piece | Host | Why |
| --- | --- | --- |
| Next.js frontend (repo root) | **Vercel** | Vercel hosts the frontend only |
| Go API (`backend-go/`) + PostgreSQL | **Render** | Long-running Docker service + managed Postgres, declared in [`render.yaml`](render.yaml) |

Order matters: **backend first** (you need its URL for the frontend),
then frontend, then one env-var update on the backend to close the loop.

> Free-tier facts below were checked on **2026-12-18** against Render's
> docs ("Deploy for Free", "Your First Render Deploy", "Regions").
> Plans and limits change; re-check before relying on them.
> Sources: <https://render.com/docs/your-first-deploy>,
> <https://render.com/docs/regions>,
> <https://render.com/articles/platforms-with-a-real-free-tier-for-developers-in-2026>

## 0. Before you start

- [ ] This branch is merged to `main` (Render and Vercel both deploy `main`).
- [ ] Rotate the old database password that exists in this repo's git
      history if it was ever used anywhere real. It is not used by this
      deployment (Render generates fresh credentials), but going public
      is the moment to make sure it protects nothing.
- [ ] Optional but recommended accounts ready: Cloudinary (photo uploads)
      and an SMTP provider (verification/reset email). Both can be added
      after first deploy; see steps 3–4.

## 1. Backend + database on Render

1. Create a Render account (sign up with GitHub) at render.com.
2. Dashboard → **New** → **Blueprint**.
3. Connect the `dawit2-4/delala` GitHub repository. Render reads
   `render.yaml` from the repo root and shows the two resources it will
   create: web service `delala-api` (Docker, Frankfurt, free plan) and
   Postgres `delala-db` (PostgreSQL 16, Frankfurt, free plan).
   - Frankfurt is Render's closest region to Ethiopia. Service and
     database must share a region or the internal `DATABASE_URL` will
     not resolve. Region cannot be changed later.
   - If the service name `delala-api` is taken, Render appends a suffix;
     your URL becomes `https://delala-api-<suffix>.onrender.com`. Use
     your real URL everywhere below.
4. Render prompts for every `sync: false` environment variable. Fill in
   what you have; optional ones can be left blank and added later under
   the service's **Environment** tab. See the table below.
   `JWT_SECRET` is **not** prompted — Render generates it
   (`generateValue: true`). `DATABASE_URL` is wired automatically from
   the database. Do not set `PORT`; Render injects it and the backend
   binds it.
5. Click **Apply** / **Create**. First deploy builds the Docker image,
   runs the embedded migrations against the new database, seeds the
   admin account if `ADMIN_PHONE`/`ADMIN_PASSWORD` were set, and must
   pass the `/health` health check before going live.
6. Verify: open `https://delala-api.onrender.com/health` — expect
   `{"status":"ok"}`. (Free plan: if the service has spun down, the
   first request takes up to ~1 minute.)

### Environment variables Render prompts for

| Variable | Required? | Where to get it / format |
| --- | --- | --- |
| `FRONTEND_URL` | **Yes** (production refuses to start without it) | Exact Vercel origin for CORS, e.g. `https://eprahouses.vercel.app` — no trailing slash, no path. Vercel not set up yet? Enter `https://placeholder.invalid` now and fix it in step 3. Comma-separate multiple origins (e.g. add a custom domain later). |
| `PUBLIC_BASE_URL` | Later | `https://delala-api.onrender.com` once the real service URL is known. Only used to make local-upload URLs absolute; unneeded with Cloudinary. |
| `ADMIN_PHONE` | Recommended | Your phone, Ethiopian format (`+2519XXXXXXXX` or `09XXXXXXXX`). Creates the super-admin on first startup. |
| `ADMIN_PASSWORD` | With `ADMIN_PHONE` | At least 12 characters, unique to production. |
| `ADMIN_EMAIL` | Optional | Admin email address. |
| `CLOUDINARY_CLOUD_NAME` / `CLOUDINARY_API_KEY` / `CLOUDINARY_API_SECRET` | **Yes for real use** | Cloudinary dashboard → API Keys. Without these, uploads land on the container disk, which Render **wipes on every redeploy/restart** — listing photos would disappear. |
| `SMTP_HOST` / `SMTP_USER` / `SMTP_PASS` / `SMTP_FROM` | **Yes for real use** | Your email provider's SMTP settings (`SMTP_PORT` is preset to 587). Without SMTP, verification and password-reset emails fail in production (the backend logs a warning at startup). |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | Optional | Google Cloud Console OAuth web client (see README "Login with Google"). Empty = Google button hidden. |
| `GOOGLE_REDIRECT_URL` | With Google | `https://delala-api.onrender.com/api/v1/auth/google/callback` — must match a redirect URI registered on the Google OAuth client exactly. |
| `BROKER_DEFAULT_PHONE` / `BROKER_DEFAULT_WHATSAPP` | Optional | Platform contact number shown to users. |

Already set by `render.yaml` (do not override casually): `APP_ENV=production`,
`SEED_DEMO_DATA=false` (demo seed is refused in production by design — the
live site starts empty; create real listings through the app),
`DATABASE_POOL_SIZE=5`, JWT lifetimes, `UPLOAD_DIR=/app/uploads`.

Production guards already in the code: weak/placeholder `JWT_SECRET`,
missing database credentials, and missing/`*` `FRONTEND_URL` all refuse
startup with a clear log message instead of running insecurely.

## 2. Frontend on Vercel

1. Create a Vercel account (sign up with GitHub) at vercel.com.
2. **Add New → Project** → import `dawit2-4/delala`.
3. Framework preset: **Next.js** (auto-detected). Root Directory: `./`
   (repo root — do not point it at `backend-go/`). Build/output settings:
   leave defaults.
4. Before deploying, add the one environment variable the frontend needs
   (Production scope; add Preview too if you want PR previews to work):

   | Variable | Value |
   | --- | --- |
   | `NEXT_PUBLIC_API_URL` | `https://delala-api.onrender.com/api/v1` (your real Render URL + `/api/v1`) |

   `NEXT_PUBLIC_*` values are baked into the browser bundle **at build
   time**. Changing this later requires a redeploy; editing it in the
   dashboard alone changes nothing on the live site.
5. **Deploy**. Note the production URL, e.g. `https://eprahouses.vercel.app`.

## 3. Close the loop

1. Render → `delala-api` → **Environment** → set `FRONTEND_URL` to the
   exact Vercel URL from step 2 (replace the placeholder), and
   `PUBLIC_BASE_URL` to the Render service URL if you skipped it.
   Save — Render redeploys the backend automatically. Until this is
   done the browser blocks API calls with CORS errors.
2. Google login (if enabled): in Google Cloud Console, add
   `https://delala-api.onrender.com/api/v1/auth/google/callback` as an
   authorized redirect URI on the OAuth client, set
   `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` / `GOOGLE_REDIRECT_URL`
   on Render, and move the consent screen from Testing to Production
   when real users should sign in (testing mode only allows listed
   test users).
3. Cloudinary / SMTP: if skipped earlier, add the variables on Render
   now (Environment tab) — each save redeploys the backend.

## 4. Post-deploy smoke checklist

- [ ] `https://<render-service>/health` returns `{"status":"ok"}`
- [ ] Vercel site loads; browse page shows the empty state (no demo
      data in production — expected), map view loads
- [ ] Register a new account; verification email arrives (SMTP working)
- [ ] Log in / log out; logged-in homepage shows the welcome-back card,
      no login/create-account card; `/login` redirects away
- [ ] "Continue with Google" appears (if configured) and signs you in;
      signing in again reuses the same account
- [ ] Log in as admin (`ADMIN_PHONE` / `ADMIN_PASSWORD`); dashboard loads
- [ ] Create a broker + listing with a photo; photo still loads after a
      backend redeploy (proves Cloudinary, not container disk)
- [ ] Listing detail: map pin, mortgage calculator, contact reveal
- [ ] Guess game shows its empty state until at least one listing is
      published (expected without demo seed)
- [ ] Browser console has no CORS errors and no calls to `localhost`

## 5. Costs and free-tier caveats (checked 2026-12-18)

- **Free web service**: spins down after 15 minutes without traffic;
  the next request waits up to ~1 minute while it wakes. 750 free
  instance hours per workspace per month. Fine for a demo/portfolio;
  upgrade the service plan to `starter` in `render.yaml` (or the
  dashboard) for an always-on backend.
- **Free Postgres**: 1 GB storage, **expires 30 days after creation**,
  then a 14-day grace period to upgrade before the database and its
  data are deleted. One free database per workspace. Treat free as a
  trial: upgrade the database plan (e.g. `basic-256mb`) in
  `render.yaml` before real users/data depend on it, and set a calendar
  reminder for day ~25 either way.
- **Vercel**: the frontend fits the Hobby tier for a personal project;
  check Vercel's current plan terms before commercial use.
- Prices change — this guide deliberately avoids quoting amounts;
  confirm on each provider's pricing page when upgrading.

## 6. Custom domains, backups, updates

- **Frontend domain**: Vercel project → Settings → Domains → add domain,
  follow the DNS instructions. Then add the new origin to `FRONTEND_URL`
  on Render (comma-separated, keep the vercel.app origin if still used)
  and redeploy the backend.
- **Backend domain**: Render service → Settings → Custom Domains.
  Afterwards update `NEXT_PUBLIC_API_URL` on Vercel (+ redeploy),
  `PUBLIC_BASE_URL` and `GOOGLE_REDIRECT_URL` on Render, and the Google
  Console redirect URI.
- **Backups**: paid Render Postgres includes automated backups; the free
  database does not protect you from the 30-day expiry. Before upgrading
  or migrating, take a manual dump from your machine using the
  database's external connection string (Render dashboard → `delala-db`
  → Connect): `pg_dump "<external-connection-string>" > delala-backup.sql`.
  Never commit dumps or connection strings to git.
- **Updating**: merge to `main`. Vercel redeploys the frontend on every
  push; Render redeploys the backend only when `backend-go/**` or
  `render.yaml` changes (Blueprint `buildFilter`). Migrations run
  automatically at backend startup. Env-var changes on Render trigger a
  redeploy; on Vercel they need a manual redeploy to take effect.
- **Secrets**: production secrets live only in the Render/Vercel
  dashboards. If one leaks, rotate it at the provider, update the
  dashboard value, and redeploy. Rotating `JWT_SECRET` signs everyone out.

## 7. Troubleshooting

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Browser console: CORS error on API calls | `FRONTEND_URL` on Render doesn't exactly match the site origin (scheme/host, no trailing slash) | Fix `FRONTEND_URL`, let Render redeploy |
| Frontend calls `localhost:8080` | `NEXT_PUBLIC_API_URL` missing/wrong at build time | Set it in Vercel (Production scope) and **redeploy** |
| First request hangs ~1 minute, then works | Free web service waking from spin-down | Expected on free; upgrade plan to avoid |
| 502 / deploy fails health check | Backend crashed on startup — check Render logs for the guard message (weak `JWT_SECRET`, missing `FRONTEND_URL`, DB unreachable) | Fix the named env var; confirm DB and service are in the same region |
| "No open ports detected" in Render logs | Service not binding Render's `PORT` | Don't set `PORT`/`SERVER_PORT` on Render; backend binds injected `PORT` |
| Google button missing | `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` empty | Set both + `GOOGLE_REDIRECT_URL` on Render |
| Google `redirect_uri_mismatch` | Redirect URI in Google Console ≠ `GOOGLE_REDIRECT_URL` | Make them identical, including `https://` and path |
| Verification/reset emails never arrive | SMTP not configured (startup log warns) | Set `SMTP_*` on Render; check provider spam/quotas |
| Listing photos vanish after redeploy | Cloudinary not configured; uploads were on container disk | Set `CLOUDINARY_*`; re-upload affected photos |
| Site empty, game has no round | Production has no demo seed (by design) | Publish real listings; game needs ≥1 published listing |
| Database suddenly unreachable ~30 days in | Free Postgres expired | Upgrade the database plan within the 14-day grace period |
| Migration errors in startup logs | Schema conflict on existing DB | Read the failing migration in logs; restore from backup if needed — never edit applied migrations |

## 8. Local development is unchanged

Docker Compose and local runs keep using the discrete `DATABASE_*`
variables and `SERVER_PORT` (see README). `DATABASE_URL` and `PORT`
only take precedence when set, which is exactly what Render does.
