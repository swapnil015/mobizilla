import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { ApiNotice } from "@/components/ApiNotice";
import { ProductCard, ProductGridSkeleton } from "@/components/ProductCard";
import { SortSelect } from "@/components/shop/SortSelect";
import { api } from "@/lib/api";
import { categoryTitle } from "@/lib/format";

export const metadata: Metadata = {
  title: "Shop refurbished phones, laptops and parts",
  description: "Checked, warrantied phones and laptops, accessories, spare parts and repair tools. Prices include VAT.",
};

const CATEGORIES = ["phones", "laptops", "audio", "accessories", "parts", "tools"] as const;
const SORTS = ["featured", "price_asc", "price_desc", "newest"] as const;
const PER_PAGE = 24;

type SP = Record<string, string | string[] | undefined>;
const one = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v) ?? "";

export default function ShopPage({ searchParams }: PageProps<"/shop">) {
  return (
    <>
      <section className="container-page pt-14 lg:pt-[72px]">
        <p className="kicker text-muted">Shop</p>
        <h1 className="display mt-5 text-[44px] sm:text-[64px]">Checked devices, fair prices.</h1>
      </section>
      <Suspense
        fallback={
          <div className="container-page mt-10">
            <ProductGridSkeleton count={8} />
          </div>
        }
      >
        <Results searchParams={searchParams as Promise<SP>} />
      </Suspense>
    </>
  );
}

async function Results({ searchParams }: { searchParams: Promise<SP> }) {
  const sp = await searchParams;
  const rawCat = one(sp.category);
  const category = (CATEGORIES as readonly string[]).includes(rawCat) ? rawCat : "";
  const q = one(sp.q).trim().slice(0, 100);
  const rawSort = one(sp.sort);
  const sort = (SORTS as readonly string[]).includes(rawSort) ? rawSort : "featured";
  const page = Math.min(50, Math.max(1, parseInt(one(sp.page), 10) || 1));

  const hrefWith = (patch: Record<string, string>) => {
    const next = new URLSearchParams();
    const merged = { category, q, sort: sort === "featured" ? "" : sort, page: "", ...patch };
    for (const [k, v] of Object.entries(merged)) if (v) next.set(k, v);
    const s = next.toString();
    return s ? `/shop?${s}` : "/shop";
  };

  let data;
  try {
    data = await api.products({ category, q, sort, limit: PER_PAGE, offset: (page - 1) * PER_PAGE });
  } catch {
    return (
      <div className="container-page mb-24 mt-10">
        <ApiNotice className="h-[372px]" />
      </div>
    );
  }
  const pages = Math.max(1, Math.ceil(data.total / PER_PAGE));

  return (
    <section className="container-page mb-24 mt-10 lg:mb-[100px]" aria-label="Products">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <nav aria-label="Categories" className="flex flex-wrap gap-2">
          <Link href={hrefWith({ category: "" })} className="pill h-10" aria-current={!category ? "true" : undefined}>
            All
          </Link>
          {CATEGORIES.map((c) => (
            <Link key={c} href={hrefWith({ category: c })} className="pill h-10" aria-current={category === c ? "true" : undefined}>
              {categoryTitle(c)}
            </Link>
          ))}
        </nav>
        <SortSelect value={sort} />
      </div>

      <p className="mt-6 text-[15px] text-muted" aria-live="polite">
        {data.total} {data.total === 1 ? "item" : "items"}
        {q && (
          <>
            {" "}
            for “<span className="text-ink">{q}</span>” ·{" "}
            <Link href={hrefWith({ q: "" })} className="underline underline-offset-2">
              clear search
            </Link>
          </>
        )}
      </p>

      {data.items.length === 0 ? (
        <div className="card mt-6 grid place-items-center px-6 py-16 text-center">
          <p className="text-[20px] font-semibold">Nothing matches that yet.</p>
          <p className="mt-2 max-w-md text-muted">
            Stock changes daily. Ask dAIno to watch for it, or browse everything we have right now.
          </p>
          <div className="mt-6 flex gap-3">
            <Link href="/daino" className="btn btn-green h-12">
              Ask dAIno
            </Link>
            <Link href="/shop" className="btn btn-outline h-12">
              See all stock
            </Link>
          </div>
        </div>
      ) : (
        <div className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {data.items.map((p) => (
            <ProductCard key={p.id} product={p} />
          ))}
        </div>
      )}

      {pages > 1 && (
        <nav aria-label="Pagination" className="mt-10 flex items-center justify-center gap-3">
          {page > 1 && (
            <Link className="pill h-11 px-5" href={hrefWith({ page: String(page - 1) })}>
              ← Previous
            </Link>
          )}
          <span className="font-mono text-[14px] text-muted">
            Page {page} of {pages}
          </span>
          {page < pages && (
            <Link className="pill h-11 px-5" href={hrefWith({ page: String(page + 1) })}>
              Next →
            </Link>
          )}
        </nav>
      )}
    </section>
  );
}
