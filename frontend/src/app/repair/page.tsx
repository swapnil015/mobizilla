import type { Metadata } from "next";
import { Suspense } from "react";
import { ApiNotice } from "@/components/ApiNotice";
import { QuickBook } from "@/components/repair/QuickBook";
import { ServicesGrid } from "@/components/repair/ServicesGrid";
import { api, safe } from "@/lib/api";

export const metadata: Metadata = {
  title: "Phone repair services in Kathmandu",
  description:
    "Screens, batteries, back glass, charging ports, water damage and chip-level board repair. Most fixes done the same day with a 90-day warranty.",
};

export default function ServicesPage() {
  return (
    <>
      <section className="container-page pt-14 lg:pt-[88px]">
        <p className="kicker text-muted">Services</p>
        <div className="mt-6 grid gap-8 lg:grid-cols-[minmax(0,1fr)_432px] lg:items-end lg:gap-10">
          <h1 className="display text-[44px] sm:text-[64px] xl:text-[74px]">
            Whatever broke, we can probably fix it today.
          </h1>
          <p className="text-[18px] leading-[1.55] text-muted lg:pb-2">
            Professional repairs for every kind of phone problem, from cracked screens to chip-level board work. Pick a
            service to see the price.
          </p>
        </div>
        <Suspense fallback={<div className="mt-24 h-[660px] animate-pulse rounded-[18px] bg-white/60" />}>
          <Services />
        </Suspense>
      </section>

      <section className="mt-24 bg-navy py-20 text-white lg:py-[88px]" aria-labelledby="slot-title">
        <div className="container-page grid gap-12 lg:grid-cols-[minmax(0,1fr)_696px] lg:items-center lg:gap-16">
          <div>
            <p className="kicker text-mint-on-dark">Book a slot</p>
            <h2 id="slot-title" className="display mt-5 text-[40px] sm:text-[48px]">
              Skip the queue. Book a repair slot.
            </h2>
            <p className="mt-6 max-w-[480px] text-[17px] leading-[1.55] text-white/80">
              Tell us the device and the problem. We&apos;ll confirm the price on WhatsApp before you come in.
            </p>
            <ol className="mt-7 space-y-3 text-[16px]">
              {["Pick device and issue", "Choose a time, or ask for pickup", "Pay after it's fixed"].map((s, i) => (
                <li key={s} className="flex gap-3">
                  <span className="font-mono text-mint-on-dark">{i + 1}</span>
                  {s}
                </li>
              ))}
            </ol>
          </div>
          <Suspense fallback={<div className="h-[364px] animate-pulse rounded-[20px] bg-white/90" />}>
            <QuickBookSection />
          </Suspense>
        </div>
      </section>
    </>
  );
}

async function Services() {
  const services = await safe(api.repairServices());
  if (!services) return <ApiNotice className="mt-12 h-[322px]" />;
  return <ServicesGrid services={services} />;
}

async function QuickBookSection() {
  const catalog = await safe(api.repairCatalog());
  if (!catalog) return <ApiNotice dark className="h-[364px]" />;
  return <QuickBook catalog={catalog} />;
}
