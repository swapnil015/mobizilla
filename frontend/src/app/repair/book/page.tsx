import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { ApiNotice } from "@/components/ApiNotice";
import { ProductCard, ProductGridSkeleton } from "@/components/ProductCard";
import { BookingFlow } from "@/components/repair/BookingFlow";
import { api, safe } from "@/lib/api";

export const metadata: Metadata = {
  title: "Book a repair",
  description: "Tell us what's wrong and see the price before you come in. 90-day warranty, free diagnosis.",
};

export default function RepairBookingPage() {
  return (
    <>
      <section className="container-page pt-7">
        <div className="flex flex-col justify-between gap-8 rounded-[22px] bg-navy px-6 py-10 text-white sm:px-11 sm:py-12 lg:flex-row lg:items-end">
          <div>
            <p className="kicker text-mint-on-dark">Repair lab / Booking</p>
            <h1 className="display mt-5 max-w-[680px] text-[38px] sm:text-[56px]">
              Tell us what&apos;s wrong. See the price before you come in.
            </h1>
          </div>
          <p className="flex shrink-0 gap-7 font-mono text-[13px] tracking-[0.06em] text-white/85">
            <span>90-DAY WARRANTY</span>
            <span>FREE DIAGNOSIS</span>
          </p>
        </div>
      </section>

      <section className="container-page mt-7">
        <Suspense fallback={<div className="h-[900px] animate-pulse rounded-[20px] bg-white/60" />}>
          <Flow />
        </Suspense>
      </section>

      <section className="container-page mb-24 mt-20 lg:mb-[100px]" aria-labelledby="parts-title">
        <div className="flex items-end justify-between">
          <h2 id="parts-title" className="heading text-[32px] sm:text-[36px]">
            Fix it yourself? Parts we use
          </h2>
          <Link href="/shop?category=parts" className="link-arrow text-[17px]">
            All parts →
          </Link>
        </div>
        <div className="mt-8">
          <Suspense fallback={<ProductGridSkeleton />}>
            <Parts />
          </Suspense>
        </div>
      </section>
    </>
  );
}

async function Flow() {
  const catalog = await safe(api.repairCatalog());
  if (!catalog) return <ApiNotice className="h-[400px]" />;
  return <BookingFlow catalog={catalog} />;
}

async function Parts() {
  const data = await safe(
    Promise.all([api.products({ category: "parts", limit: 3 }), api.products({ category: "tools", limit: 1 })]),
  );
  if (!data) return <ApiNotice className="h-[372px]" />;
  const items = [...data[0].items, ...data[1].items].slice(0, 4);
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {items.map((p) => (
        <ProductCard key={p.id} product={p} />
      ))}
    </div>
  );
}
