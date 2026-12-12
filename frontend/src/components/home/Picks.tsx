"use client";

import { useState } from "react";
import type { Product } from "@/lib/types";

const FILTERS = [
  { id: "all", label: "All" },
  { id: "phones", label: "Phones" },
  { id: "laptops", label: "Laptops" },
  { id: "audio", label: "Audio" },
] as const;

/** Client-side filter over server-rendered cards (cards are passed in as pre-rendered nodes). */
export function Picks({ heading, items }: { heading: React.ReactNode; items: { product: Product; node: React.ReactNode }[] }) {
  const [filter, setFilter] = useState<(typeof FILTERS)[number]["id"]>("all");
  const visible = items.filter((i) => filter === "all" || i.product.category === filter).slice(0, 4);

  return (
    <>
      <div className="flex flex-col gap-5 md:flex-row md:items-end md:justify-between">
        {heading}
        <div role="group" aria-label="Filter picks" className="flex flex-wrap gap-2">
          {FILTERS.map((f) => (
            <button key={f.id} type="button" className="pill h-10" aria-pressed={filter === f.id} onClick={() => setFilter(f.id)}>
              {f.label}
            </button>
          ))}
        </div>
      </div>
      <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4" aria-live="polite">
        {visible.map((i) => (
          <div key={i.product.id} className="flex [&>article]:flex-1">
            {i.node}
          </div>
        ))}
        {visible.length === 0 && <p className="text-muted">Nothing in this category this week. Check back soon.</p>}
      </div>
    </>
  );
}
