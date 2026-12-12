import type { Metadata } from "next";
import { Suspense } from "react";
import { ApiNotice } from "@/components/ApiNotice";
import { SellFlow } from "@/components/sell/SellFlow";
import { api, safe } from "@/lib/api";

export const metadata: Metadata = {
  title: "Sell or exchange your phone",
  description: "A few questions, one fair price. Free doorstep pickup in the Kathmandu Valley and same-day payment.",
};

export default function SellPage() {
  return (
    <section className="container-page mb-24 pt-14 lg:mb-[100px] lg:pt-[80px]">
      <p className="kicker text-muted">Sell / Exchange</p>
      <h1 className="display mt-5 max-w-[700px] text-[44px] sm:text-[64px] xl:text-[72px]">A few questions. One fair price.</h1>
      <div className="mt-9">
        <Suspense fallback={<div className="h-[440px] animate-pulse rounded-[22px] bg-white/60" />}>
          <Flow />
        </Suspense>
      </div>
    </section>
  );
}

async function Flow() {
  const catalog = await safe(api.tradeInCatalog());
  if (!catalog) return <ApiNotice className="h-[440px]" />;
  return <SellFlow catalog={catalog} />;
}
