"use client";

import Link from "next/link";
import { useState } from "react";
import { npr } from "@/lib/format";
import { site } from "@/lib/site";
import type { RepairService } from "@/lib/types";

const FILTERS = [
  { id: "all", label: "All" },
  { id: "screens", label: "Screens" },
  { id: "power", label: "Power" },
  { id: "board", label: "Board" },
  { id: "training", label: "Training" },
] as const;

/** Maps a service card to the most relevant issue on the booking form. */
const ISSUE_FOR: Record<string, string> = {
  "broken-glass": "cracked-screen",
  "screen-replacement": "cracked-screen",
  "battery-replacement": "battery",
  "water-damage": "water-damage",
  "camera-replacement": "camera",
};

export function ServicesGrid({ services }: { services: RepairService[] }) {
  const [filter, setFilter] = useState<(typeof FILTERS)[number]["id"]>("all");
  const visible = services.filter((s) => filter === "all" || s.group === filter);

  return (
    <>
      <div role="group" aria-label="Filter services" className="mt-12 flex flex-wrap gap-2">
        {FILTERS.map((f) => (
          <button key={f.id} type="button" aria-pressed={filter === f.id} onClick={() => setFilter(f.id)} className="pill h-10">
            {f.label}
          </button>
        ))}
      </div>

      <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4" aria-live="polite">
        {visible.map((s) => {
          const featured = s.featured;
          const price =
            s.priceFromNpr != null
              ? `from Rs ${npr(s.priceFromNpr)}`
              : s.group === "training"
                ? site.courseFee
                : (s.priceLabel ?? "");
          const issue = ISSUE_FOR[s.slug];
          const href = featured ? "/repair#academy" : `/repair/book${issue ? `?issue=${issue}` : ""}`;
          return (
            <article
              key={s.slug}
              id={featured ? "academy" : undefined}
              className={`flex min-h-[322px] scroll-mt-28 flex-col rounded-[18px] p-[26px] ${
                featured ? "bg-green text-white" : "border border-line bg-white"
              }`}
            >
              <div className={`flex justify-between font-mono text-[12.5px] tracking-[0.06em] ${featured ? "text-white/85" : "text-muted"}`}>
                <span className="uppercase">{s.kicker}</span>
                <span>{s.duration}</span>
              </div>
              <h2 className="heading mt-4 text-[25px] tracking-[-0.03em]">{s.title}</h2>
              <p className={`mt-4 text-[15.5px] leading-[1.45] ${featured ? "text-white/90" : "text-[#3c433f]"}`}>{s.summary}</p>
              <div className={`mt-auto flex items-center justify-between border-t pt-5 ${featured ? "border-white/35" : "border-line"}`}>
                <span className="font-mono text-[16px] font-medium">{price}</span>
                <Link href={href} className="text-[15px] font-semibold hover:underline hover:underline-offset-4">
                  {featured ? "Join" : "Book"} →
                </Link>
              </div>
            </article>
          );
        })}
      </div>
    </>
  );
}
