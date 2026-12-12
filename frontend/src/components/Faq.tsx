import type { Faq as FaqItem } from "@/lib/types";

/** Native <details> accordion: accessible, keyboard friendly, no JavaScript needed. */
export function Faq({ items }: { items: FaqItem[] }) {
  return (
    <div className="border-b border-line">
      {items.map((f, i) => (
        <details key={f.q} name="faq" open={i === 0} className="group border-t border-line first:border-t-0">
          <summary className="flex cursor-pointer list-none items-center justify-between gap-6 py-[22px] text-[19px] font-semibold tracking-[-0.01em] [&::-webkit-details-marker]:hidden">
            {f.q}
            <span aria-hidden className="relative size-3 shrink-0">
              <span className="absolute left-0 top-1/2 h-[1.5px] w-3 -translate-y-1/2 bg-ink" />
              <span className="absolute left-1/2 top-0 h-3 w-[1.5px] -translate-x-1/2 bg-ink transition-transform group-open:scale-y-0" />
            </span>
          </summary>
          <p className="-mt-1 max-w-[640px] pb-6 text-[16px] leading-[1.55] text-muted">{f.a}</p>
        </details>
      ))}
    </div>
  );
}
