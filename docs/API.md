# Mobizilla API contract (v1)

The Go backend serves everything under `/api`. The Next.js frontend proxies `/api/*` to it, so the
browser only ever talks to one origin. Server components call the backend directly via `API_INTERNAL_URL`.

All JSON uses camelCase. All money is **integer NPR** (`priceNpr: 92000`). The client never sends a price
that the server trusts: every total is recomputed on the server.

Errors always look like:

```json
{ "error": { "code": "validation_failed", "message": "Phone must be a 10-digit Nepali mobile number", "fields": { "phone": "invalid" } } }
```

Status codes: 400 validation, 401 not signed in, 403 CSRF/origin failure, 404, 409 conflict, 413 body too large,
415 body is not `application/json`, 429 rate limited (with `Retry-After`), 500 (never leaks internals).

---

## Session, CSRF and auth

Every visitor gets a session (guest or signed in). The cart hangs off the session.

| Cookie | Flags | Purpose |
|---|---|---|
| `mz_session` | HttpOnly, SameSite=Lax, Path=/, Secure in production, 30 days | random 32-byte token; DB stores only its SHA-256 |

CSRF: every non-GET request must send header `X-CSRF-Token`, equal to `HMAC-SHA256(CSRF_SECRET, sessionID)`
(base64url). The token is returned by `GET /api/session`. The backend also rejects state-changing requests whose
`Origin` (or `Referer`) is not in `ALLOWED_ORIGINS`.

### `GET /api/session`
Creates a guest session if none exists (sets cookie).
```json
{ "csrfToken": "…", "user": null | { "id": "uuid", "name": "Asha", "email": "a@x.com", "phone": "98XXXXXXXX" }, "cartCount": 2 }
```

### `POST /api/auth/register`
`{ "name": "Asha Shrestha", "email": "a@x.com", "phone": "9812345678", "password": "≥10 chars" }` → `201 { "user": {…}, "csrfToken": "…" }`
Rotates the session id (keeps cart). Password hashed with argon2id. Because the session id changes, the old CSRF
token stops working: use the `csrfToken` returned here (or call `GET /api/session` again). Duplicate email → `409 email_taken`.

### `POST /api/auth/login`
`{ "email": "…", "password": "…" }` → `200 { "user": {…}, "csrfToken": "…" }` or `401 invalid_credentials` (same message for unknown
email and wrong password). Rotates session id, merges guest cart. 5 attempts / 15 min per IP+email.

### `POST /api/auth/logout` → `204`

---

## Catalogue

### Product (list item)
```json
{
  "id": "uuid",
  "slug": "macbook-pro-13-m1",
  "title": "MacBook Pro 13\" M1",
  "category": "phones | laptops | audio | accessories | parts | tools",
  "brand": "Apple",
  "badge": { "label": "GRADE A", "tone": "green | amber | ink" },
  "specs": ["8 GB", "256 GB", "Space Grey"],
  "highlight": "212 battery cycles · 6-month warranty",
  "priceNpr": 92000,
  "mrpNpr": 124000,
  "monthlyNpr": 7667,
  "payOnDelivery": false,
  "art": { "kind": "phone | laptop | headphones | part", "screen": "#3E7F5E", "frame": "#1C2420", "body": "#ECEAE3" },
  "image": "/images/products/macbook-pro-m1.png" ,
  "inStock": true
}
```
`payOnDelivery` is `true` for categories `parts`, `tools` and `accessories`, and then `monthlyNpr` is `null` (frontend
shows "Pay on delivery"). For every other product `payOnDelivery` is `false` and `monthlyNpr` is `round(priceNpr / 12)`
regardless of price.
For `art.kind = "part"` the module colour is in `art.body` (light `#ECEBE6`, dark `#1F2A24`, amber `#D4920A`,
blue `#2D4E8A`); the frontend derives the line colour itself.
`image` is optional; when absent the frontend draws the `art` illustration.

### Product (detail) = list item plus
```json
{
  "fullTitle": "MacBook Pro 13\" with M1 chip",
  "gradeLabel": "GRADE A · LIKE NEW",
  "rating": 4.6, "reviewCount": 150, "stock": 3,
  "colours": [ { "name": "Space Grey", "hex": "#6B6E70" }, { "name": "Silver", "hex": "#D9DADB" } ],
  "variants": [ { "id": "8-256", "label": "8 GB · 256 GB", "priceNpr": 92000 }, { "id": "8-512", "label": "8 GB · 512 GB", "priceNpr": 104000 } ],
  "description": ["paragraph", "paragraph"],
  "specTable": [ { "label": "Chip", "value": "Apple M1, 8-core CPU" } ],
  "inTheBox": ["MacBook Pro 13\"", "61 W USB-C charger"],
  "warrantyMonths": 12,
  "images": ["/images/products/macbook-pro-m1.png"]
}
```

### `GET /api/categories`
`[ { "slug": "phones", "title": "Phones", "label": "38 in stock" }, … ]` — Phones, Accessories, Spare parts ("120+ models"), Repair tools.

### `GET /api/products?category=phones&q=iphone&sort=featured|price_asc|price_desc|newest&limit=24&offset=0`
`{ "items": [Product], "total": 42 }`. `q` searches title/brand/specs (ILIKE, parameterised). `limit` ≤ 48.
`category` also accepts the virtual value `picks` (featured items for "This week's picks").

### `GET /api/products/{slug}` → ProductDetail or 404
### `GET /api/products/{slug}/related` → `[Product]` (4 items, same or adjacent category)

### `GET /api/faqs` → `[ { "q": "How is my phone's price worked out?", "a": "…" } ]`

---

## Repairs

### `GET /api/repairs/services`
```json
[ { "slug": "broken-glass", "group": "screens | power | board | training", "kicker": "GLASS", "title": "Broken glass",
    "summary": "…", "duration": "45 min", "priceFromNpr": 3500, "priceLabel": null, "featured": false } ]
```
`priceFromNpr: null` + `priceLabel: "Free diagnosis"` / `"[COURSE FEE]"`. The Academy entry has `featured: true`.

### `GET /api/repairs/catalog`
```json
{
  "brands": ["Apple","Samsung","Xiaomi","OnePlus","Vivo","Oppo","Realme","Google","Nokia","Motorola","Huawei","Other"],
  "models": { "Apple": ["iPhone 15 Pro Max", "…"], "Samsung": ["…"] },
  "issues": [ { "id": "cracked-screen", "title": "Cracked screen", "priceFromNpr": 3500, "minutes": 45, "label": null } ],
  "timeSlots": ["10:00 – 11:00", "…", "18:00 – 19:00"],
  "vatRate": 0.13, "warrantyDays": 90
}
```

### `POST /api/repairs/quote`
`{ "brand": "Apple", "model": "iPhone 13", "issues": ["cracked-screen"] }` →
```json
{ "lines": [ { "id": "cracked-screen", "title": "Cracked screen", "priceNpr": 3500 } ],
  "partsLabourNpr": 3500, "vatNpr": 455, "totalNpr": 3955, "estimatedMinutes": 45, "estimatedLabel": "45 min",
  "warrantyDays": 90, "needsDiagnosis": false }
```
Issues with no fixed price (water damage, something else) add 0 and set `needsDiagnosis: true`.

### `POST /api/repairs/bookings`
```json
{ "brand": "Apple", "model": "iPhone 13", "issues": ["cracked-screen"], "notes": "≤ 1000 chars",
  "mode": "visit | pickup", "date": "2026-12-12", "timeSlot": "10:00 – 11:00",
  "name": "Full name", "phone": "98XXXXXXXX", "address": "required when mode = pickup" }
```
→ `201 { "ref": "MZR-7KQ2X9", "quote": {…same as /quote…} }`. Date must be today..+30 days and not a Saturday
(lab is open Sun–Fri). Also accepts the short form from the Services page: `{ brand, model, issue, date, phone }`
where `issue` is a single issue id and name/timeSlot are optional (mode defaults to visit).

---

## Sell / exchange (trade-in)

Prices come from the depreciation formula in `backend/internal/tradein` (`engine.go`, `catalogue.go`), built from
`reports/Used phone depreciation and damage maths.md`. Nothing is stored per price: every quote is computed from the
phone's Nepal launch price, its age today, storage, condition answers and repair costs.

### `GET /api/tradein/catalog`
```json
{ "brands": ["Apple","Samsung","Xiaomi","OnePlus","Vivo","Oppo","Realme","Other"],
  "models": { "Apple": [ { "id": "iphone-13", "name": "iPhone 13", "storages": ["128 GB","256 GB","512 GB"], "platform": "ios" } ] },
  "conditions": [ { "id": "like_new", "label": "Like new" }, { "id": "good", "label": "Good" }, { "id": "fair", "label": "Fair" }, { "id": "cracked", "label": "Cracked" } ],
  "questions": [ { "id": "battery", "group": "Battery and features", "platform": "ios", "label": "Battery health",
                   "hint": "Settings › Battery › Battery Health.", "options": [{"id":"90","label":"90% or more"}, …] } ],
  "pricingVersion": "2026-12-research-v1" }
```
Questions (`platform` set = only for that platform; `multi` = any number of options, including none, and
`noneLabel` names the sell page's "none of these" choice, e.g. "Everything works"):

| id | options |
|---|---|
| `powersOn` | yes, no |
| `account` | yes, no (still locked to iCloud/Google) |
| `registered` | yes, unsure, no (NTA/MDMS) |
| `liquid` | no, yes |
| `screen` | flawless, light, visible, cracked, faulty |
| `back` | intact, cracked |
| `body` | flawless, light, visible, heavy, bent |
| `battery` (ios) | 90, 85, 80, below, unknown |
| `battery` (android) | normal, weak, swollen, unknown |
| `biometrics` | yes, no (Face ID / Touch ID on iOS, fingerprint on Android) |
| `faults` (multi) | rear_camera, front_camera, speaker, earpiece, microphone, charging, buttons |
| `repairs` (multi) | screen_non_genuine, battery_non_genuine, genuine_parts, board |
| `extras` (multi) | box, bill, charger |

### `GET /api/tradein/estimate?model=iphone-13&storage=128+GB`
`{ "modelId": "iphone-13", "name": "iPhone 13 · 128 GB", "upToNpr": 36500, "status": "ok" }` — the "Up to" headline:
the like-new offer with box, bill and a healthy battery. `status` is `manual` (with `reason`) when the phone is
worth too little for an online quote.

### `POST /api/tradein/quote`
Home widget: `{ "modelId": "iphone-13", "storage": "128 GB", "condition": "good" }`
→ `{ "name", "status": "ok", "minNpr": 28000, "maxNpr": 33500, "condition": "good", "review": false, "pricingVersion" }`.
The top of the range assumes box, bill and a healthy battery; the bottom assumes neither box nor bill and a worn
battery (iPhone 80–84 %, Android unknown).

Sell flow: `{ "modelId", "storage", "answers": { "powersOn": "yes", …, "faults": [], "repairs": [], "extras": ["box","bill"] } }`
→ one price (`minNpr == maxNpr`) with the grade and a breakdown whose lines add up to it exactly:
```json
{ "name": "iPhone 13 · 128 GB", "status": "ok", "minNpr": 22000, "maxNpr": 22000, "grade": "B", "review": true,
  "lines": [ { "label": "Like-new price for a 63-month-old iPhone 13 · 128 GB", "amountNpr": 36512 },
             { "label": "Condition grade B (light wear)", "amountNpr": -2556 }, … ],
  "pricingVersion": "2026-12-research-v1" }
```
`status` is `rejected` (account-locked, unregistered) or `manual` (doesn't power on, liquid damage, bent, swollen
battery, foldable screen damage, value too low) with a customer-facing `reason` and no price. `review: true` means a
technician double-checks before pickup (repairs over 40 % of the value, board repair, parts-floor offers, phones over
5 years old).

### `POST /api/tradein/requests`
`{ "modelId", "storage", "answers", "name", "phone", "address", "pickupDate", "exchange": false }` (answers required)
→ `201 { "ref": "MZS-4HD8P2", "minNpr": 22000, "maxNpr": 22000, "grade": "B", "review": true, "lockedUntil": "RFC3339 (now + 48 h)" }`.
The server re-computes the quote and stores the grade, answers, breakdown (`quote`), `pricing_version` and
`needs_review`; the client's numbers are never stored. A phone that is not `ok` → `422 not_quotable`.

---

## Cart and orders

### `GET /api/cart`
`{ "items": [ { "id": "uuid", "product": Product, "variantId": "8-256", "variantLabel": "8 GB · 256 GB", "unitPriceNpr": 92000, "qty": 1, "lineNpr": 92000 } ], "subtotalNpr": 92000, "count": 1 }`

### `POST /api/cart/items` `{ "productId": "uuid", "variantId": "8-256" | null, "qty": 1..5 }` → Cart
### `PATCH /api/cart/items/{id}` `{ "qty": 0..5 }` (0 removes) → Cart
### `DELETE /api/cart/items/{id}` → Cart

### `POST /api/orders`
`{ "name", "phone", "email"?, "address", "city": "Kathmandu Valley | Pokhara, Butwal, Biratnagar | Rest of Nepal | Store pickup", "paymentMethod": "cod | esewa | khalti | fonepay" }`
→ `201 { "ref": "MZO-…", "totalNpr": 92300, "deliveryNpr": 300, "status": "pending_payment | confirmed" }`.
Delivery: valley 0, Pokhara/Butwal/Biratnagar 300, rest of Nepal 500, pickup 0. Stock is decremented in the
same transaction; insufficient stock → 409. Online gateways return `"status": "pending_payment"` and are
integration stubs until merchant credentials exist.

### `GET /api/orders/track?ref=MZO-…&phone=98…` → `{ "ref", "status", "createdAt", "totalNpr" }` (both must match; 404 otherwise)

---

## dAIno assistant

### `POST /api/chat`
`{ "messages": [ { "role": "user | assistant", "content": "≤ 1000 chars" } ] }` (≤ 20 messages) →
`{ "reply": "Yes: 3 in stock. Grade A from Rs 57,500…", "suggestions": ["Hold one for 24 hours"] }`

Uses Claude (when `ANTHROPIC_API_KEY` is set) with read-only tools over the catalogue, repair prices,
trade-in quotes and order tracking; otherwise a rule-based fallback answers stock / price / repair questions from the DB.
20 requests / minute per session.

---

## Backend implementation notes (added by the backend)

These refine the contract above; nothing here removes or renames a field.

- **Error codes** (`error.code`): `validation_failed` (with `fields`), `invalid_json`, `unknown_field` (any JSON field the
  endpoint does not define is rejected, e.g. a client-sent `priceNpr`), `unsupported_media_type` (415),
  `payload_too_large` (413, default limit 64 KB), `csrf_failed` / `origin_not_allowed` (403), `invalid_credentials`
  (401), `not_found` (404, also for unknown routes and wrong methods), `email_taken`, `out_of_stock`, `cart_full`,
  `cart_changed` (409), `cart_empty` (400), `rate_limited` (429), `internal_error` (500).
- **Origin check**: every non-GET/HEAD/OPTIONS request needs `Origin` (or, if absent, `Referer`) matching
  `ALLOWED_ORIGINS` exactly. A request with neither header is rejected. The Next.js proxy must forward `Origin`.
- **Sessions** are only created by `GET /api/session`; call it before any state-changing request.
  `GET /api/cart` without a session returns an empty cart.
- **Rate limits** (per client IP unless noted): all requests 120/min; login 5/15 min per IP+email and 30/15 min per
  IP; register 5/h; repair bookings 10/h; trade-in requests 10/h; orders 10/h; order tracking 20/10 min; new guest
  sessions 30/10 min; chat 20/min per session.
- **Repairs**: a time slot for today must not have started yet. Issue `label` values are `"free diagnosis"`
  (water damage) and `"we'll quote"` (something else); services use `priceLabel` `"Free diagnosis"` / `"[COURSE FEE]"`.
  Multiple issues sum their prices and minutes; `estimatedLabel` is e.g. `"45 min"`, `"1 h 15 min"`, `"24 h"`, or
  `"After diagnosis"` when no issue has a duration.
- **Trade-in**: offer = max(b × G × V′ − 1.10 × repairs − flat charges, f × b × V), rounded down to Rs 500, where
  V = launch price × retention(age) × storage factor × new-price index (capped at 90 % of today's new price),
  V′ = V after value penalties (non-original screen, genuine-part repair, board repair, Face ID, box, bill),
  b = buy ratio, G = cosmetic grade multiplier, f = parts floor. A Rs 2,500 minimum margin is kept. Tables and
  constants are in `engine.go`; launch prices (and which are estimates) in `catalogue.go`. Send either `condition` or
  `answers`, not both. `pickupDate` must be today..+14 days and not a Saturday.
- **Cart**: `qty` per line is capped at 5 (adding more clamps to 5); at most 20 lines; quantity is checked against
  stock (409 `out_of_stock`). Products with `variants` require a `variantId`; products without must send `null`.
- **Orders**: `address` may be empty only for `"Store pickup"`. `email` is optional (`null`/omitted).
- **Tracking**: malformed ref/phone and mismatches all return the identical 404.
- **Chat**: `messages` must end with a `user` message; leading `assistant` messages are ignored for Claude.
- `GET /healthz` → `{ "status": "ok" }` (not under `/api`).
