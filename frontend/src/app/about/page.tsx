import type { Metadata } from "next";
import Image from "next/image";
import { site } from "@/lib/site";

export const metadata: Metadata = {
  title: "About us",
  description: "Buy, sell and repair, under one roof in Kathmandu. Nepal's advanced mobile repair lab.",
};

export default function AboutPage() {
  return (
    <>
      <section className="container-page pb-16 pt-14 lg:pb-[88px] lg:pt-[88px]">
        <p className="kicker text-muted">About Mobizilla</p>
        <div className="mt-7 grid gap-8 lg:grid-cols-[minmax(0,1fr)_438px] lg:items-end lg:gap-16">
          <h1 className="display max-w-[720px] text-[44px] sm:text-[64px] xl:text-[76px]">
            Buy, sell and repair, under one roof in Kathmandu.
          </h1>
          <p className="text-[18px] leading-[1.55] text-muted lg:pb-2">
            We started as a repair bench and grew into Nepal&apos;s first advanced mobile repair lab. Today you can buy a
            checked device, sell your old one, or get it fixed, all at a fair price.
          </p>
        </div>
        <dl className="mt-16 grid gap-10 border-t border-ink pt-10 sm:grid-cols-3">
          {[
            ["20,000+", "customers served"],
            ["4.5 / 5", "average rating from 1,000+ reviews"],
            ["10", "repair and trade services"],
          ].map(([n, l]) => (
            <div key={l}>
              <dt className="sr-only">{l}</dt>
              <dd className="font-mono text-[44px] font-medium leading-none tracking-[-0.03em] sm:text-[52px]">{n}</dd>
              <dd className="mt-4 text-[16px] text-muted">{l}</dd>
            </div>
          ))}
        </dl>
      </section>

      <section className="border-y border-line bg-white py-20 lg:py-[88px]" aria-labelledby="lab-title">
        <div className="container-page grid gap-12 lg:grid-cols-[510px_minmax(0,1fr)] lg:items-center lg:gap-14">
          <div className="overflow-hidden rounded-[22px] bg-bg">
            <Image src="/images/mascot/lab.png" alt="dAIno leaning on the lab wall, arms crossed" width={510} height={420} className="h-auto w-full" />
          </div>
          <div>
            <p className="kicker text-green-ink">The repair lab</p>
            <h2 id="lab-title" className="heading mt-4 text-[36px] sm:text-[44px]">
              Fixes other shops send back.
            </h2>
            <p className="mt-6 text-[17px] leading-[1.6] text-[#3c433f]">
              Our lab is built for high-precision diagnostics: shattered front and back glass, chip-level motherboard
              work, water damage and more. Our technicians train on the latest tools and techniques, so your phone comes
              back working like it should.
            </p>
            <p className="mt-4 text-[17px] leading-[1.6] text-[#3c433f]">
              We use quality parts, publish our prices, and give you a warranty on every repair.
            </p>
            <ul className="mt-7 flex flex-wrap gap-2">
              {["Laser back-glass removal", "IC-level board repair", "Face ID & LiDAR diagnostics"].map((t) => (
                <li key={t} className="rounded-full bg-mint px-3.5 py-2 text-[14.5px] font-medium text-green-ink">
                  {t}
                </li>
              ))}
            </ul>
          </div>
        </div>
      </section>

      <section className="container-page py-20 lg:py-[88px]" aria-labelledby="team-title">
        <h2 id="team-title" className="heading text-[36px] sm:text-[44px]">
          The people behind the bench
        </h2>
        <ul className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {site.team.map((m, i) => (
            <li key={i}>
              <div className="relative grid aspect-[308/385] place-items-center overflow-hidden rounded-[18px] bg-placeholder">
                {m.photo ? (
                  <Image src={m.photo} alt={m.name} fill sizes="(min-width:1024px) 25vw, 50vw" className="object-cover" />
                ) : (
                  <span className="text-[14px] text-muted">Team photo</span>
                )}
              </div>
              <p className="mt-4 text-[17px] font-semibold">{m.name}</p>
              <p className="text-[15px] text-muted">{m.role}</p>
            </li>
          ))}
        </ul>

        <h2 className="heading mt-20 text-[36px] sm:text-[44px] lg:mt-[88px]">Why people choose us</h2>
        <ol className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {[
            ["Speed", "Most screen and battery jobs are done in under an hour."],
            ["Transparent pricing", "You see the price before we open the device. No surprise add-ons."],
            ["Certified technicians", "Advanced diagnostic tools and quality parts on every job."],
            ["Guaranteed results", "If a repair fails within warranty, we fix it again for free."],
          ].map(([t, d], i) => (
            <li key={t} className={`rounded-[18px] p-7 ${i === 3 ? "bg-navy text-white" : "border border-line bg-white"}`}>
              <span className={`font-mono text-[15px] ${i === 3 ? "text-mint-on-dark" : "text-green-ink"}`}>0{i + 1}</span>
              <h3 className="mt-3 text-[21px] font-semibold tracking-[-0.02em]">{t}</h3>
              <p className={`mt-3 text-[16px] leading-[1.5] ${i === 3 ? "text-white/80" : "text-muted"}`}>{d}</p>
            </li>
          ))}
        </ol>
      </section>
    </>
  );
}
