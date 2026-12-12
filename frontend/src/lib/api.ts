// Server-side data access. Only import from Server Components.
// The browser never calls this: it goes through /api (proxied by next.config rewrites).

const BASE = (process.env.API_INTERNAL_URL ?? "http://127.0.0.1:8080").replace(/\/$/, "");
// Shared with the API when it runs on another host (see src/proxy.ts); marks these as our own server-side calls.
const PROXY_SECRET = process.env.PROXY_SECRET ?? "";

export class ApiUnavailableError extends Error {}

async function get<T>(path: string): Promise<T | null> {
  let res: Response;
  try {
    res = await fetch(`${BASE}${path}`, {
      headers: { accept: "application/json", ...(PROXY_SECRET ? { "x-mobizilla-proxy": PROXY_SECRET } : {}) },
      signal: AbortSignal.timeout(8000),
    });
  } catch {
    throw new ApiUnavailableError("The Mobizilla API is not reachable");
  }
  if (res.status === 404) return null;
  if (!res.ok) throw new ApiUnavailableError(`API ${path} failed with ${res.status}`);
  return (await res.json()) as T;
}

/** Resolve to null instead of throwing, so pages can render a fallback without JSX inside try/catch. */
export async function safe<T>(p: Promise<T>): Promise<T | null> {
  try {
    return await p;
  } catch (e) {
    if (!(e instanceof ApiUnavailableError)) console.error(e);
    return null;
  }
}

async function must<T>(path: string): Promise<T> {
  const v = await get<T>(path);
  if (v === null) throw new ApiUnavailableError(`API ${path} returned 404`);
  return v;
}

import type {
  CategorySummary,
  Faq,
  Product,
  ProductDetail,
  RepairCatalog,
  RepairService,
  TradeInCatalog,
} from "./types";

export const api = {
  categories: () => must<CategorySummary[]>("/api/categories"),
  products: (params: Record<string, string | number | undefined>) => {
    const qs = new URLSearchParams();
    for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== "") qs.set(k, String(v));
    return must<{ items: Product[]; total: number }>(`/api/products?${qs.toString()}`);
  },
  product: (slug: string) => get<ProductDetail>(`/api/products/${encodeURIComponent(slug)}`),
  related: (slug: string) => must<Product[]>(`/api/products/${encodeURIComponent(slug)}/related`),
  faqs: () => must<Faq[]>("/api/faqs"),
  repairServices: () => must<RepairService[]>("/api/repairs/services"),
  repairCatalog: () => must<RepairCatalog>("/api/repairs/catalog"),
  tradeInCatalog: () => must<TradeInCatalog>("/api/tradein/catalog"),
};
