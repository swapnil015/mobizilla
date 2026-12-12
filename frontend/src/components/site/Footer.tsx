import Image from "next/image";
import Link from "next/link";
import { Logo } from "@/components/icons";
import { site, whatsappHref } from "@/lib/site";

const COLS = [
  {
    title: "Shop",
    links: [
      ["Phones", "/shop?category=phones"],
      ["Accessories", "/shop?category=accessories"],
      ["Parts", "/shop?category=parts"],
      ["Repair tools", "/shop?category=tools"],
      ["Brands", "/shop"],
    ],
  },
  {
    title: "Services",
    links: [
      ["Sell / exchange", "/sell"],
      ["Repair lab", "/repair"],
      ["Mobizilla Academy", "/repair#academy"],
      ["Track an order", "/track"],
    ],
  },
  {
    title: "Company",
    links: [
      ["About", "/about"],
      ["Blog", "/about"],
      ["Ask dAIno", "/daino"],
      ["FAQs", "/#faq"],
    ],
  },
] as const;

export function Footer() {
  return (
    <footer className="relative mt-auto bg-footer text-white">
      <div className="container-page relative pb-7 pt-20">
        {/* dAIno hanging from the section above */}
        <Image
          src="/images/mascot/rope.png"
          alt=""
          width={100}
          height={150}
          className="pointer-events-none absolute top-0 hidden select-none xl:block"
          style={{ left: "calc(80px + (100% - 160px) * 0.253)" }}
        />
        <div className="grid gap-12 lg:grid-cols-[1fr_1.55fr] xl:grid-cols-[502px_minmax(0,1fr)] xl:gap-0">
          <div className="max-w-[300px]">
            <Logo dark />
            <p className="mt-5 text-[16px] leading-[1.45] text-white/80">
              Buy, sell and repair phones and laptops across the Kathmandu Valley.
            </p>
          </div>
          <div className="grid grid-cols-2 gap-x-6 gap-y-10 sm:grid-cols-4">
            {COLS.map((c) => (
              <div key={c.title}>
                <h3 className="kicker text-mint-on-dark">{c.title}</h3>
                <ul className="mt-4 space-y-[11px] text-[16px]">
                  {c.links.map(([label, href]) => (
                    <li key={label}>
                      <Link href={href} className="text-white/95 hover:text-mint-on-dark">
                        {label}
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
            <div>
              <h3 className="kicker text-mint-on-dark">Reach us</h3>
              <ul className="mt-4 space-y-[11px] text-[16px] text-white/95">
                <li>{site.phone}</li>
                <li>{site.email}</li>
                <li>
                  <a href={whatsappHref()} className="hover:text-mint-on-dark">
                    WhatsApp
                  </a>
                </li>
                <li className="leading-snug">{site.address}</li>
              </ul>
            </div>
          </div>
        </div>

        <div className="mt-12 flex flex-col gap-5 border-t border-white/15 pt-6 sm:flex-row sm:items-center sm:justify-between">
          <p className="font-mono text-[12.5px] text-white/75">© {site.copyrightYear} Mobizilla. All rights reserved.</p>
          <ul className="flex flex-wrap gap-2" aria-label="Payment methods we accept">
            {["eSewa", "Khalti", "Fonepay", "Visa", "Mastercard"].map((p) => (
              <li key={p} className="rounded-md border border-white/40 px-2.5 py-1 font-mono text-[12px] font-semibold">
                {p}
              </li>
            ))}
          </ul>
        </div>
      </div>
    </footer>
  );
}
