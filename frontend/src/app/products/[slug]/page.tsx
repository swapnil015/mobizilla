import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { ApiNotice } from "@/components/ApiNotice";
import { ProductCard, ProductGridSkeleton } from "@/components/ProductCard";
import { Gallery } from "@/components/product/Gallery";
import { Purchase } from "@/components/product/Purchase";
import { ProductTabs, Stars } from "@/components/product/Tabs";
import { api, safe } from "@/lib/api";
import { categoryTitle } from "@/lib/format";

const SLUG = /^[a-z0-9-]{1,80}$/;

export async function generateMetadata({ params }: PageProps<"/products/[slug]">): Promise<Metadata> {
  const { slug } = await params;
  if (!SLUG.test(slug)) return { title: "Product not found" };
  try {
    const p = await api.product(slug);
    return p ? { title: p.fullTitle, description: `${p.fullTitle}. ${p.highlight}. ${p.gradeLabel}.` } : { title: "Product not found" };
  } catch {
    return { title: "Product" };
  }
}

export default function ProductPage({ params }: PageProps<"/products/[slug]">) {
  return (
    <Suspense fallback={<DetailSkeleton />}>
      <ProductDetailView params={params} />
    </Suspense>
  );
}

async function ProductDetailView({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  if (!SLUG.test(slug)) notFound();

  const result = await safe(api.product(slug).then((v) => ({ v })));
  if (!result) {
    return (
      <div className="container-page py-16">
        <ApiNotice className="h-[400px]" />
      </div>
    );
  }
  const p = result.v;
  if (!p) notFound();

  const crumbCategory = p.category === "parts" ? "parts" : p.category;

  return (
    <>
      <nav aria-label="Breadcrumb" className="container-page pt-8">
        <ol className="flex flex-wrap items-center gap-2 font-mono text-[13px] text-muted">
          <li>
            <Link href="/" className="underline underline-offset-2 hover:text-ink">
              Home
            </Link>
          </li>
          <li aria-hidden>/</li>
          <li>
            <Link href={`/shop?category=${crumbCategory}`} className="underline underline-offset-2 hover:text-ink">
              {categoryTitle(p.category)}
            </Link>
          </li>
          <li aria-hidden>/</li>
          <li aria-current="page">{p.title}</li>
        </ol>
      </nav>

      <section className="container-page mt-8 grid gap-10 lg:grid-cols-[minmax(0,680px)_minmax(0,1fr)] lg:gap-12">
        <Gallery p={p} />
        <div>
          <h1 className="heading text-[32px] sm:text-[40px]">{p.fullTitle}</h1>
          <div className="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-[15px]">
            <span className="flex items-center gap-3 text-muted">
              <Stars rating={p.rating} />
              {p.rating.toFixed(1)} · {p.reviewCount} reviews
            </span>
            <span className="hidden h-4 w-px bg-line sm:block" aria-hidden />
            <span className={p.inStock ? "text-green-ink" : "text-[#b42318]"}>
              ● {p.inStock ? "In stock, ready to ship" : "Out of stock"}
            </span>
          </div>
          <Purchase p={p} />
        </div>
      </section>

      <section className="container-page mt-16 grid gap-10 lg:grid-cols-[minmax(0,1fr)_480px] lg:gap-14">
        <ProductTabs p={p} />
        <aside aria-labelledby="delivery-title" className="card h-fit self-start rounded-[18px] px-6 py-6 lg:mt-[66px]">
          <h2 id="delivery-title" className="kicker text-[12px] text-muted">
            Delivery
          </h2>
          <dl className="mt-4 space-y-3 text-[15px]">
            {[
              ["Kathmandu Valley", "Free · 1-2 days"],
              ["Pokhara, Butwal, Biratnagar", "Rs 300 · 3-4 days"],
              ["Rest of Nepal", "Rs 500 · 4-6 days"],
              ["Store pickup", "Today"],
            ].map(([k, v]) => (
              <div key={k} className="flex justify-between gap-4">
                <dt>{k}</dt>
                <dd className="font-mono text-[14px]">{v}</dd>
              </div>
            ))}
          </dl>
        </aside>
      </section>

      <section className="container-page mb-24 mt-20 lg:mb-[100px]" aria-labelledby="related-title">
        <div className="flex items-end justify-between">
          <h2 id="related-title" className="heading text-[32px] sm:text-[36px]">
            You might also like
          </h2>
          <Link href={`/shop?category=${p.category}`} className="link-arrow text-[17px]">
            View all →
          </Link>
        </div>
        <div className="mt-8">
          <Suspense fallback={<ProductGridSkeleton />}>
            <Related slug={p.slug} />
          </Suspense>
        </div>
      </section>
    </>
  );
}

async function Related({ slug }: { slug: string }) {
  const items = await safe(api.related(slug));
  if (!items) return <ApiNotice className="h-[372px]" />;
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {items.slice(0, 4).map((r) => (
        <ProductCard key={r.id} product={r} />
      ))}
    </div>
  );
}

function DetailSkeleton() {
  return (
    <div className="container-page grid animate-pulse gap-12 pt-[72px] lg:grid-cols-[680px_1fr]">
      <div className="aspect-[680/525] rounded-[20px] bg-white" />
      <div className="space-y-5">
        <div className="h-10 w-3/4 rounded bg-white" />
        <div className="h-5 w-1/2 rounded bg-white" />
        <div className="h-12 w-1/3 rounded bg-white" />
      </div>
    </div>
  );
}
