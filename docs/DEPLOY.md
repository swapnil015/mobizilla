# Deploying Mobizilla

| Part | Runs on | Address |
|---|---|---|
| Website (Next.js, `frontend/`) | Vercel | `https://<project>.vercel.app` |
| API (Go, `backend/`) | Render, from `render.yaml` | `https://mobizilla-api.onrender.com` |
| Database (PostgreSQL) | Neon | private connection string |

The browser only talks to the Vercel site. Vercel forwards `/api/*` to the Render API, adding the
shared `PROXY_SECRET` and the visitor's address, so the API's rate limits apply per visitor.

All three have free plans. The free Render API **sleeps after 15 minutes without visitors**, and the next
visit then takes up to a minute to wake it (pages show "can't reach the API" meanwhile). Render's paid
Starter plan (about $7 a month) keeps it awake.

## 1. Database: Neon

1. Sign up at [neon.tech](https://neon.tech) and create a project called `mobizilla`. Pick the
   **AWS Asia Pacific (Singapore)** region, the closest to Nepal.
2. Click **Connect**, switch **Connection pooling off**, and copy the connection string. It looks like
   `postgresql://…@….neon.tech/neondb?sslmode=require`. It contains the database password: keep it private.

The API creates its tables itself on first start.

## 2. API: Render

1. Sign up at [render.com](https://render.com) with your GitHub account.
2. **New → Blueprint**, pick the `swapnil015/mobizilla` repository, branch `main`. Render reads `render.yaml`.
3. Render asks for two values:
   - `DATABASE_URL`: the Neon connection string.
   - `ALLOWED_ORIGINS`: the website's address. If you don't know the Vercel address yet, enter
     `https://mobizilla.vercel.app` and correct it after step 3.
4. Click **Apply**. When the service shows **Live**, open `https://<your-service>.onrender.com/healthz`;
   it should show `{"status":"ok"}`.
5. In the service's **Environment** tab, copy the value of `PROXY_SECRET` (Render generated it). The website
   needs the same value.

`SEED=true` loads the sample products, repair prices and FAQs into the empty database. Set it to `false`
once the real stock is loaded.

## 3. Website: Vercel

In `frontend/`:

```powershell
vercel login
vercel link          # create the project; root directory is this folder
vercel env add API_INTERNAL_URL production      # https://<your-service>.onrender.com
vercel env add NEXT_PUBLIC_SITE_URL production  # https://<project>.vercel.app
vercel env add PROXY_SECRET production          # paste the value from Render
vercel deploy --prod
```

Or, in the Vercel dashboard: **Add New → Project → Import** `swapnil015/mobizilla`, set **Root Directory** to
`frontend`, add the same three environment variables, and deploy. Importing from GitHub redeploys the site
on every push to `main`.

Finally, make sure Render's `ALLOWED_ORIGINS` is exactly the Vercel address (no trailing slash). If it is
wrong, sign-in, cart, bookings and sell requests fail with "origin not allowed".

## Checks after deploying

- `https://<project>.vercel.app` shows products and the instant quote.
- The sell page gives a price and can lock it.
- Sign up, add to cart and place a cash-on-delivery order.
- dAIno answers (without `ANTHROPIC_API_KEY` it uses the rule-based assistant).

## Optional

- **dAIno with Claude:** add `ANTHROPIC_API_KEY` in Render's Environment tab.
- **Own domain:** add it in Vercel (Settings → Domains), then update `ALLOWED_ORIGINS` on Render and
  `NEXT_PUBLIC_SITE_URL` on Vercel.
