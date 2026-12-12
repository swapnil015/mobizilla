import Link from "next/link";
import { Suspense } from "react";
import { Faq } from "@/components/Faq";
import { AskDaino } from "@/components/home/AskDaino";
import { InstantQuote } from "@/components/home/InstantQuote";
import { Picks } from "@/components/home/Picks";
import { ArrowRight } from "@/components/icons";
import { ProductCard, ProductGridSkeleton } from "@/components/ProductCard";
import { ApiNotice } from "@/components/ApiNotice";
import { api, safe } from "@/lib/api";
import { npr } from "@/lib/format";
import { whatsappHref } from "@/lib/site";

export default function HomePage() {
  return (
    <>
      {/* HERO */}
      <section className="container-page grid gap-12 pb-14 pt-12 lg:grid-cols-[minmax(0,1fr)_517px] lg:gap-16 lg:pt-[64px]">
        <div className="pt-2">
          <p className="kicker flex items-center gap-3 text-muted">
            <span className="size-2 rounded-full bg-green" aria-hidden />
            Trade-in / Refurbished / Repair
          </p>
          <h1 className="display mt-7 text-[46px] sm:text-[64px] xl:text-[74px]">
            Your old phone is <br className="hidden sm:block" />
            <span className="text-green-ink">worth real money.</span>
          </h1>
          <p className="mt-9 max-w-[560px] text-[18px] leading-[1.5] text-muted sm:text-[19px]">
            Get an instant price for your phone or laptop, and we&apos;ll collect it from your door. You&apos;re paid the
            same day. Or pick up a checked, warrantied device for much less than new.
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <Link href="/sell" className="btn btn-dark">
              Get my price <ArrowRight />
            </Link>
            <Link href="/shop" className="btn btn-outline">
              Shop refurbished
            </Link>
          </div>
          <ul className="mt-7 flex flex-wrap gap-x-6 gap-y-2 text-[15px] text-muted">
            <li>✓ 40-point check</li>
            <li>✓ 6–12 month warranty</li>
            <li>✓ Data wiped &amp; certified</li>
          </ul>
        </div>
        <Suspense fallback={<div className="h-[445px] animate-pulse rounded-[22px] border border-line bg-white" />}>
          <QuoteWidget />
        </Suspense>
      </section>

      {/* THREE PATHS */}
      <section className="container-page grid gap-4 md:grid-cols-3" aria-label="What we do">
        <PathCard
          n="01"
          className="bg-green text-white"
          title="Sell or exchange"
          body="Instant quote, free pickup, paid the same day. Trade up and the value comes off your next device."
          cta="Get a quote"
          href="/sell"
        />
        <PathCard
          n="02"
          className="border border-line bg-white"
          title="Buy refurbished"
          body="Every device passes a 40-point check and comes with a warranty."
          cta="Browse devices"
          href="/shop"
          muted
        />
        <PathCard
          n="03"
          className="bg-navy text-white"
          title="Repair lab"
          body="Screens, batteries, ports, water damage. Most fixes done while you wait."
          cta="Book a slot"
          href="/repair/book"
        />
      </section>

      {/* CATEGORIES */}
      <section className="container-page mt-20 lg:mt-[88px]" aria-labelledby="cat-title">
        <div className="flex items-end justify-between gap-4">
          <h2 id="cat-title" className="heading text-[34px] sm:text-[44px]">
            Shop by category
          </h2>
          <Link href="/shop" className="link-arrow text-[17px]">
            All categories →
          </Link>
        </div>
        <Suspense fallback={<div className="mt-9 h-[132px] animate-pulse rounded-[18px] bg-white/60" />}>
          <Categories />
        </Suspense>
      </section>

      {/* PICKS */}
      <section className="container-page mt-20 lg:mt-[76px]" aria-labelledby="picks-title">
        <Suspense
          fallback={
            <>
              <PicksHeading />
              <div className="mt-8">
                <ProductGridSkeleton />
              </div>
            </>
          }
        >
          <PicksSection />
        </Suspense>
      </section>

      {/* REPAIR LAB */}
      <section className="mt-[88px] bg-navy py-20 text-white lg:py-[88px]" aria-labelledby="lab-title">
        <div className="container-page grid gap-12 lg:grid-cols-[minmax(0,1fr)_720px] lg:gap-16">
          <div className="pt-1">
            <p className="kicker text-mint-on-dark">Mobizilla repair lab</p>
            <h2 id="lab-title" className="display mt-6 text-[40px] sm:text-[48px]">
              Fixed while you wait. <br />
              Mostly.
            </h2>
            <p className="mt-7 max-w-[500px] text-[17px] leading-[1.5] text-white/80">
              Front and back glass, batteries, boards and water damage, with original or high-grade parts. Every repair
              carries a 90-day warranty, and we never touch your data.
            </p>
            <Link href="/repair/book" className="btn btn-green mt-8 h-[52px]">
              Book a repair slot →
            </Link>
            <p className="mt-6 font-mono text-[12.5px] text-white/70">Walk-ins welcome. Diagnosis is free.</p>
          </div>
          <Suspense fallback={<div className="h-[414px] animate-pulse rounded-[18px] bg-navy-2" />}>
            <RepairTable />
          </Suspense>
        </div>
      </section>

      {/* DAINO + PROMISES */}
      <section className="container-page mt-[88px] grid gap-4 lg:grid-cols-2 lg:items-start">
        <AskDaino />
        <section aria-labelledby="count-title" className="card rounded-[22px] p-6 sm:p-8">
          <h2 id="count-title" className="heading text-[30px] sm:text-[32px]">
            What you can count on
          </h2>
          <ol className="mt-6">
            {[
              ["40-point check", "Screen, battery health, cameras, Face ID, ports, IMEI. Logged for every device."],
              ["Paid the same day", "eSewa, Khalti or bank transfer before we leave your door."],
              ["Real warranty", "6–12 months on refurbished devices, 90 days on repairs, claimed at our lab."],
              ["Data wiped, certified", "Factory reset plus a certified wipe. You get the report."],
            ].map(([t, d], i) => (
              <li key={t} className="flex gap-5 border-t border-line py-[15px]">
                <span className="pt-0.5 font-mono text-[13px] text-green-ink">0{i + 1}</span>
                <div>
                  <h3 className="text-[17px] font-semibold">{t}</h3>
                  <p className="mt-1 text-[15px] text-muted">{d}</p>
                </div>
              </li>
            ))}
          </ol>
        </section>
      </section>

      {/* FAQ */}
      <section id="faq" className="container-page mb-24 mt-24 grid scroll-mt-28 gap-10 lg:mb-[120px] lg:grid-cols-[480px_minmax(0,1fr)] lg:gap-10" aria-labelledby="faq-title">
        <div>
          <h2 id="faq-title" className="heading text-[40px] sm:text-[48px]">
            Questions, <br className="hidden lg:block" />
            answered.
          </h2>
          <p className="mt-6 max-w-[410px] text-[17px] leading-[1.5] text-muted">
            Still stuck? Message us on WhatsApp. We usually reply within 10 minutes.
          </p>
          <a href={whatsappHref("Hi Mobizilla!")} className="link-arrow mt-4 inline-block text-[17px] text-green-ink">
            Chat on WhatsApp →
          </a>
        </div>
        <Suspense fallback={<div className="h-[400px] animate-pulse rounded-xl bg-white/50" />}>
          <FaqSection />
        </Suspense>
      </section>
    </>
  );
}

function PathCard(props: {
  n: string;
  title: string;
  body: string;
  cta: string;
  href: string;
  className: string;
  muted?: boolean;
}) {
  return (
    <Link
      href={props.href}
      className={`group flex min-h-[300px] flex-col justify-between rounded-[22px] p-8 transition-transform hover:-translate-y-0.5 lg:min-h-[338px] ${props.className}`}
    >
      <span className="font-mono text-[13px] opacity-80">{props.n}</span>
      <div>
        <h2 className="heading text-[32px] sm:text-[36px]">{props.title}</h2>
        <p className={`mt-3 max-w-[340px] text-[16.5px] leading-[1.45] ${props.muted ? "text-muted" : "text-white/85"}`}>
          {props.body}
        </p>
        <p className="mt-4 text-[17px] font-semibold group-hover:underline group-hover:underline-offset-4">{props.cta} →</p>
      </div>
    </Link>
  );
}

async function QuoteWidget() {
  const catalog = await safe(api.tradeInCatalog());
  if (!catalog) return <ApiNotice className="h-[445px]" />;
  return <InstantQuote catalog={catalog} />;
}

async function Categories() {
  const cats = await safe(api.categories());
  if (!cats) return <ApiNotice className="mt-9 h-[132px]" />;
  return (
    <div className="mt-9 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {cats.map((c) => (
        <Link
          key={c.slug}
          href={`/shop?category=${c.slug}`}
          className="card group flex h-[132px] flex-col justify-between p-[22px] transition-colors hover:border-ink"
        >
          <span className="font-mono text-[12.5px] text-muted">{c.label}</span>
          <span className="flex items-end justify-between">
            <span className="text-[26px] font-semibold tracking-[-0.025em]">{c.title}</span>
            <span className="pb-1 transition-transform group-hover:translate-x-1" aria-hidden>
              →
            </span>
          </span>
        </Link>
      ))}
    </div>
  );
}

function PicksHeading() {
  return (
    <div>
      <h2 id="picks-title" className="heading text-[34px] sm:text-[44px]">
        This week&apos;s picks
      </h2>
      <p className="mt-3 text-[17px] text-muted">Checked by our technicians. Prices include VAT.</p>
    </div>
  );
}

async function PicksSection() {
  const data = await safe(api.products({ category: "picks", limit: 12 }));
  if (!data) {
    return (
      <>
        <PicksHeading />
        <ApiNotice className="mt-8 h-[372px]" />
      </>
    );
  }
  return <Picks heading={<PicksHeading />} items={data.items.map((p) => ({ product: p, node: <ProductCard product={p} /> }))} />;
}

const minutesLabel = (m: number | null | undefined) =>
  m == null ? "" : m >= 60 && m % 60 === 0 ? `${m / 60} h` : `${m} min`;

async function RepairTable() {
  const data = await safe(Promise.all([api.repairServices(), api.repairCatalog()]));
  if (!data) return <ApiNotice dark className="h-[414px]" />;
  const [services, catalog] = data;
  const issue = (id: string) => catalog.issues.find((i) => i.id === id);
  const service = (slug: string) => services.find((s) => s.slug === slug);

  // Home table mixes the most common issues (booking form prices) with two lab services.
  const rows = [
    { name: "Screen replacement", i: issue("cracked-screen") },
    { name: "Battery replacement", i: issue("battery") },
    { name: "Back glass", s: service("back-glass") },
    { name: "Charging port", i: issue("charging-port") },
    { name: "Water damage", i: issue("water-damage"), s: service("water-damage") },
    { name: "Motherboard / IC", s: service("motherboard") },
  ].map((r) => {
    const priceFrom = r.i?.priceFromNpr ?? r.s?.priceFromNpr ?? null;
    return {
      name: r.name,
      price: priceFrom != null ? `Rs ${npr(priceFrom)}` : (r.s?.priceLabel ?? r.i?.label ?? "Free diagnosis"),
      time: r.s?.duration ?? minutesLabel(r.i?.minutes),
    };
  });

  return (
    <div className="rounded-[20px] border border-navy-line bg-navy-2 px-7 pb-2 pt-5">
      <table className="w-full text-left">
        <thead>
          <tr className="font-mono text-[12px] tracking-[0.1em] text-white/70">
            <th className="pb-4 font-normal">SERVICE</th>
            <th className="pb-4 text-right font-normal">FROM</th>
            <th className="w-[110px] pb-4 text-right font-normal">TIME</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.name} className="border-t border-navy-line">
              <td className="py-[17px] text-[17px] font-medium">{r.name}</td>
              <td className="py-[17px] text-right font-mono text-[16px] text-mint-on-dark">{r.price}</td>
              <td className="py-[17px] text-right font-mono text-[15px] text-white/85">{r.time}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

async function FaqSection() {
  const faqs = await safe(api.faqs());
  if (!faqs) return <ApiNotice className="h-[300px]" />;
  return <Faq items={faqs} />;
}
