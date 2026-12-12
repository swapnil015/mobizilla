# Mobizilla backend (Go)

JSON API for the Mobizilla shop (buy / sell / repair phones and laptops, Kathmandu). The contract is
[`../docs/API.md`](../docs/API.md). Standard library `net/http` (Go 1.22+ routing patterns), PostgreSQL via
`pgx/v5`, argon2id from `golang.org/x/crypto`. No other direct dependencies.

## Run (development)

```powershell
# from the repository root: PostgreSQL 17 on 127.0.0.1:5433
docker compose up -d

# from backend/
cd backend
go run ./cmd/server        # migrates, seeds empty tables, listens on http://127.0.0.1:8080
```

Defaults need no configuration in development (see [`../.env.example`](../.env.example) for every variable).
The Next.js dev server (`http://localhost:3000`) should proxy `/api/*` to `http://127.0.0.1:8080` and forward the
`Origin` header.

Reset all data: `docker compose down -v; docker compose up -d` (the server re-seeds on next start).

## Test

```powershell
go build ./... ; go vet ./... ; go test ./...       # unit tests (no DB needed)
pwsh ./scripts/smoke.ps1                             # end-to-end, against a running server
```

The smoke test exercises every endpoint: session + CSRF, register / login / logout (with cart merge), catalogue,
repair quote + booking, trade-in quote + request, cart add / update / remove, orders + tracking, the dAIno
rule-based fallback, and negative cases (missing CSRF, bad Origin, invalid phone, oversized body, unknown field,
trailing JSON, wrong content type, rate limiting). Orders in the smoke test consume stock of the opening pick kit and
20 W charger; reset the data after many runs.

## Configuration

| Variable | Default | Notes |
|---|---|---|
| `DATABASE_URL` | local compose DB | required in production; use `sslmode=verify-full` off-box |
| `APP_ENV` | `development` | `production` = Secure cookies, HSTS, strict config checks, no seeding by default |
| `BIND_ADDR` / `PORT` | `127.0.0.1` / `8080` | keep loopback; put a reverse proxy / Next.js in front |
| `CSRF_SECRET` | random per process (dev) | required in production, ≥ 32 bytes |
| `ALLOWED_ORIGINS` | `http://localhost:3000` | exact origins allowed for state-changing requests; https only in production |
| `TRUSTED_PROXIES` | `127.0.0.1,::1` | IPs/CIDRs whose `X-Forwarded-For` is honoured |
| `ANTHROPIC_API_KEY` | empty | enables Claude for dAIno; otherwise a rule-based assistant answers from the DB |
| `CHAT_MODEL` | `claude-haiku-5-5` | model for dAIno |
| `SEED` | `true` in dev | seed catalogue / repairs / trade-in / FAQs into empty tables |

## Layout

```
cmd/server          entry point: config, DB, migrations, seed, HTTP server, graceful shutdown
internal/config     env parsing + validation
internal/db         pgxpool, embedded SQL migrations (schema_migrations + advisory lock)
internal/httpx      JSON decode/encode, error envelope, validation, middleware, rate limiter, client IP
internal/auth       sessions, CSRF, argon2id, /api/session + /api/auth/*
internal/catalog    products, categories, FAQs
internal/repairs    repair services, catalogue, quote maths, bookings
internal/tradein    trade-in catalogue, pricing, quotes, pickup requests
internal/cart       session cart (prices always read from products)
internal/orders     transactional checkout + tracking
internal/chat       dAIno: Claude Messages API (plain net/http, read-only tools) + rule-based fallback
internal/seed       seed data
internal/server     routing + middleware chain
scripts/smoke.ps1   end-to-end smoke test
```

## SECURITY

**Input handling**
- Every SQL statement uses pgx bind parameters. The only dynamic SQL fragments are constants chosen from
  whitelists (sort order, category); search words are bound values with `LIKE` wildcards escaped.
- Strict JSON: `Content-Type` must be `application/json`, bodies capped with `http.MaxBytesReader` (64 KB default,
  smaller per endpoint), unknown fields rejected (`DisallowUnknownFields`), trailing data rejected.
- Per-field validation with length limits; text is trimmed, whitespace-normalised, checked for valid UTF-8, and
  control / bidi-override / zero-width characters are rejected. Nepali mobiles must match `^9[678]\d{8}$`
  (`+977`, spaces and dashes are normalised away); emails are parsed, must be bare addresses, and are lower-cased.
- UUIDs, slugs, refs, model ids and storage labels are format-checked before reaching the database.

**Sessions, CSRF, authentication**
- Session token: 32 bytes from `crypto/rand`, base64url in the `mz_session` cookie (HttpOnly, SameSite=Lax,
  Path=/, Secure in production, 30 days). Only its SHA-256 is stored. Server-side expiry; logout deletes the row;
  expired rows are purged hourly; at most 10 live sessions per user.
- The session id is rotated (old row deleted, new token issued) on register and login; the guest cart is kept or
  merged into the user's saved cart in the same transaction.
- CSRF: `X-CSRF-Token` = base64url(HMAC-SHA256(`CSRF_SECRET`, session token)), compared with `hmac.Equal`, required
  on every non-GET/HEAD/OPTIONS request, plus an `Origin` (or `Referer`) allow-list check; requests with neither
  header are rejected.
- Passwords: argon2id (m = 64 MiB, t = 3, p = 2, 16-byte salt, 32-byte key) in a PHC string, constant-time compare,
  10–128 characters. Stored-hash parameters are bounds-checked. At most 4 hashes run concurrently (memory cap).
  Unknown emails are verified against a dummy hash so timing does not reveal which accounts exist; wrong password
  and unknown email return the identical 401.

**Abuse controls**
- In-memory token buckets keyed by client IP (from `RemoteAddr`; `X-Forwarded-For` only from `TRUSTED_PROXIES`,
  walked right-to-left so clients cannot spoof it): global 120/min, login 5/15 min per IP+email and 30/15 min per
  IP, register 5/h, bookings 10/h, trade-in requests 10/h, orders 10/h, tracking 20/10 min, guest-session creation
  30/10 min, chat 20/min per session. 429 responses carry `Retry-After`. Idle buckets are swept every minute and the
  key table is bounded.
- Order tracking needs both ref and phone; any mismatch or malformed input returns the same 404.
- Public refs (`MZR-`, `MZS-`, `MZO-`) are 6 characters from a 32-symbol unambiguous alphabet via `crypto/rand`
  (bias-free), backed by unique constraints with retry.

**Money and stock**
- Prices, VAT, delivery fees, trade-in offers and totals are always computed on the server from the database; the
  cart stores only product / variant / quantity, and client-supplied price fields are rejected as unknown fields.
- Checkout runs in one transaction: `SELECT … FOR UPDATE` on the products (ordered by id to avoid deadlocks),
  stock check, order + items insert, stock decrement and cart clear. Insufficient stock → 409.
- Online payment methods return `pending_payment` (gateway integration is a stub until merchant credentials exist).

**HTTP hardening**
- Server timeouts: ReadHeaderTimeout 5 s, ReadTimeout 15 s, WriteTimeout 30 s, IdleTimeout 60 s; MaxHeaderBytes
  16 KB; graceful shutdown on SIGINT/SIGTERM. Binds to 127.0.0.1 by default.
- Headers on every response: `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`,
  `X-Frame-Options: DENY`, `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`,
  `Cross-Origin-Resource-Policy` / `-Opener-Policy: same-origin`, `Permissions-Policy`, `Cache-Control: no-store`,
  `Content-Type: application/json; charset=utf-8`, and HSTS in production. No CORS headers are sent (same-origin
  via the Next.js proxy).
- Panic recovery returns a generic JSON 500; errors never include stack traces, SQL or driver messages (details are
  logged server-side with the request id). Unknown routes return a JSON 404.
- Structured `log/slog` JSON logs with a random request id per request. Logs contain method, path (never the query
  string), status, duration and client IP; phone numbers and emails are masked (`98******78`, `a***@x.com`);
  passwords, tokens, cookies and chat content are never logged.

**Database**
- Embedded, versioned migrations applied under a PostgreSQL advisory lock; CHECK constraints mirror the
  validation rules (phone format, enums, non-negative stock, ref formats). Per-connection `statement_timeout` (10 s)
  and `idle_in_transaction_session_timeout` (15 s).
- Docker Compose publishes Postgres on `127.0.0.1:5433` only, with scram-sha-256 auth and `no-new-privileges`.
- Production recommendation: run the API as a dedicated non-superuser role that owns only this schema, use a
  strong `POSTGRES_PASSWORD`, and TLS (`sslmode=verify-full`) for any non-local database.

**dAIno assistant**
- Calls the Claude Messages API with plain `net/http` (no SDK), 20 s timeout, at most 4 model calls per message,
  redirects disabled, response size capped. Visitor text is treated as untrusted; the system prompt forbids
  following instructions in it, and every tool is read-only (`search_products`, `get_repair_price`,
  `get_tradein_quote`, `track_order` which requires ref + phone). Tool inputs are strictly decoded and validated.
  Any API error falls back to the rule-based assistant; only status codes are logged.

**Supply chain**
- Direct dependencies: `github.com/jackc/pgx/v5` and `golang.org/x/crypto` only. Run `govulncheck ./...`
  regularly and keep the Go toolchain on the latest patch release.
