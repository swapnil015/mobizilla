# Mobizilla website

Buy, sell and repair phones and laptops in the Kathmandu Valley.

| Part | Folder | Stack |
|---|---|---|
| Website | `frontend/` | Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS 4 |
| API | `backend/` | Go 1.27 (standard library HTTP), PostgreSQL 17 |
| API contract | `docs/API.md` | Every endpoint, request and response |
| Designs | `_design/` | The PNG screens the site is built from |

The browser only ever talks to the website. Next.js forwards `/api/*` to the Go API on `127.0.0.1:8080`, which is
not reachable from outside the machine.

## Run it locally

You need Docker Desktop, Go 1.27.5 or newer, and Node.js 20 or newer.

```powershell
# 1. Database (from this folder)
Copy-Item .env.example .env      # then set POSTGRES_PASSWORD and DATABASE_URL to the same long random password
docker compose up -d

# 2. API (creates the tables and sample data on first start)
go -C backend run ./cmd/server

# 3. Website, in a second terminal
npm --prefix frontend install
npm --prefix frontend run dev    # http://localhost:3000
```

Checks:

```powershell
go -C backend test ./...                      # unit tests
pwsh backend/scripts/smoke.ps1                 # 83 end-to-end checks, API must be running
npm --prefix frontend run lint
npm --prefix frontend run build
```

## Before going live

Deployment (Vercel + Render + Neon) is described step by step in [docs/DEPLOY.md](docs/DEPLOY.md).

1. **Fill in the shop details** in `frontend/src/lib/site.ts`: phone number, email, address, WhatsApp number, team
   names and the Academy course fee. They show as `[PHONE NUMBER]` etc. until you do. The course fee also appears
   in `backend/internal/seed/seed.go`.
2. **Replace the sample stock.** The products, prices and stock counts in the seed are examples made from the
   designs. Load your real inventory before launch.
3. **Online payments are not connected.** Cash on delivery works end to end. eSewa, Khalti and Fonepay orders are
   saved as `pending_payment`. Connecting them needs merchant accounts and their server-side verification APIs.
4. **Production settings** (see `.env.example`): `APP_ENV=production`, a random `CSRF_SECRET` of at least 32 bytes,
   `ALLOWED_ORIGINS=https://your-domain`, a database password that isn't the example one, HTTPS in front
   of Next.js, and a database user with only the rights the API needs.
5. **dAIno**: without `ANTHROPIC_API_KEY` it answers from a rule-based assistant using live stock and prices. With a
   key it uses Claude (read-only tools, capped calls and timeouts). The Claude path has only been tested against a
   fake server, so try it with a real key before relying on it.
6. **Check the trade-in prices.** Sell-page offers come from the formula in `backend/internal/tradein/engine.go`
   (method: `reports/Used phone depreciation and damage maths.md`). In `catalogue.go`, every launch price marked
   `ESTIMATE` should be replaced with the real Nepal launch price. Then tune the buy ratios, grade multipliers and
   repair costs against Mobizilla's own buying, selling and repair records. Change `PricingVersion` whenever the
   numbers change, so each locked quote records which formula priced it.
7. Keep Go and npm packages patched (`govulncheck ./...` and `npm audit` inside each folder).

## Security measures

No website is "hack-proof"; what matters is defence in depth and keeping it patched. This one has:

- **Passwords:** hashed with argon2id, with constant-time checks and a dummy hash so login timing doesn't reveal
  which emails exist.
- **Sessions:** random session tokens; only their SHA-256 hash is stored. The cookie is HttpOnly and SameSite=Lax,
  and Secure in production. The session is rotated on sign-in and sign-up.
- **CSRF:** every state-changing request needs an HMAC token bound to the session, plus an exact Origin/Referer
  match.
- **Input:** strict JSON parsing rejects unknown fields, trailing data, wrong content types and oversized bodies.
  Every field is validated server-side. All SQL is parameterised, and the database enforces CHECK constraints.
- **Business rules on the server:** prices, VAT, delivery fees, trade-in offers and stock are calculated by the API,
  never trusted from the browser.
- **Abuse:** rate limits on every request, plus tighter ones on sign-in, sign-up, bookings, trade-ins, orders,
  tracking and chat (`429` with `Retry-After`).
  Order tracking needs both the reference and the phone number.
- **Browser hardening:** Content-Security-Policy, X-Frame-Options DENY, nosniff, strict Referrer-Policy,
  Permissions-Policy, Cross-Origin-Opener-Policy, and HSTS in production. The `X-Powered-By` header is removed.
- **Exposure:** the API and the database listen on 127.0.0.1 only. Errors never leak stack traces or SQL.
- **Supply chain:** the Go API has two direct dependencies (pgx, x/crypto). `govulncheck` reports no known
  vulnerabilities on Go 1.27.5.

Full details: `backend/README.md` (Security section) and `docs/API.md`.
