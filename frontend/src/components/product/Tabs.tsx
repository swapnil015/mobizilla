"use client";

import { useId, useState } from "react";
import { StarIcon } from "@/components/icons";
import type { ProductDetail } from "@/lib/types";

export function ProductTabs({ p }: { p: ProductDetail }) {
  const tabs = [
    { id: "desc", label: "Description" },
    { id: "specs", label: "Specifications" },
    { id: "box", label: "In the box" },
    { id: "reviews", label: `Reviews (${p.reviewCount})` },
  ];
  const [active, setActive] = useState("desc");
  const uid = useId();

  return (
    <div>
      <div
        role="tablist"
        aria-label="Product information"
        className="flex gap-2 overflow-x-auto border-b border-line"
        onKeyDown={(e) => {
          const i = tabs.findIndex((t) => t.id === active);
          if (e.key === "ArrowRight") setActive(tabs[(i + 1) % tabs.length].id);
          if (e.key === "ArrowLeft") setActive(tabs[(i - 1 + tabs.length) % tabs.length].id);
        }}
      >
        {tabs.map((t) => (
          <button
            key={t.id}
            role="tab"
            id={`${uid}-tab-${t.id}`}
            aria-selected={active === t.id}
            aria-controls={`${uid}-panel-${t.id}`}
            tabIndex={active === t.id ? 0 : -1}
            onClick={() => setActive(t.id)}
            className="-mb-px shrink-0 border-b-2 border-transparent px-[18px] pb-3 text-[16px] font-semibold text-muted transition-colors hover:text-ink aria-selected:border-ink aria-selected:text-ink"
          >
            {t.label}
          </button>
        ))}
      </div>

      <div role="tabpanel" id={`${uid}-panel-${active}`} aria-labelledby={`${uid}-tab-${active}`} className="pt-8">
        {active === "desc" && (
          <div className="max-w-[760px] space-y-4 text-[16.5px] leading-[1.6] text-[#3c433f]">
            {p.description.map((para, i) => (
              <p key={i}>{para}</p>
            ))}
          </div>
        )}
        {active === "specs" && (
          <dl className="max-w-[760px] divide-y divide-line border-y border-line">
            {p.specTable.map((s) => (
              <div key={s.label} className="grid grid-cols-[180px_1fr] gap-4 py-3 text-[15.5px]">
                <dt className="text-muted">{s.label}</dt>
                <dd>{s.value}</dd>
              </div>
            ))}
          </dl>
        )}
        {active === "box" && (
          <ul className="max-w-[760px] list-inside list-disc space-y-2 text-[16.5px] text-[#3c433f]">
            {p.inTheBox.map((x) => (
              <li key={x}>{x}</li>
            ))}
          </ul>
        )}
        {active === "reviews" && (
          <div className="max-w-[760px]">
            <div className="flex items-center gap-3">
              <span className="font-mono text-[40px] leading-none">{p.rating.toFixed(1)}</span>
              <div>
                <Stars rating={p.rating} />
                <p className="mt-1 text-[14px] text-muted">from {p.reviewCount} verified buyers</p>
              </div>
            </div>
            <p className="mt-5 text-[15px] text-muted">Written reviews will appear here once buyers start posting them.</p>
          </div>
        )}
      </div>
    </div>
  );
}

export function Stars({ rating }: { rating: number }) {
  return (
    <span className="inline-flex gap-0.5 text-ink" aria-label={`${rating} out of 5 stars`}>
      {[1, 2, 3, 4, 5].map((i) => (
        <StarIcon key={i} filled={rating >= i - 0.25} />
      ))}
    </span>
  );
}
