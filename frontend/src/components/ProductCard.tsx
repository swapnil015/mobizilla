import Link from "next/link";
import { DeviceArt } from "@/components/DeviceArt";
import { AddButton, WishButton } from "@/components/ProductActions";
import { monthlyRounded, npr } from "@/lib/format";
import type { BadgeTone, Product } from "@/lib/types";

const dot: Record<BadgeTone, string> = {
  green: "bg-green",
  amber: "bg-amber",
  ink: "bg-ink",
};

export function GradeBadge({ label, tone }: { label: string; tone: BadgeTone }) {
  return (
    <span className="inline-flex h-[26px] items-center gap-2 rounded-full bg-white px-2.5 font-mono text-[11.5px] tracking-[0.08em]">
      <span className={`size-1.5 rounded-full ${dot[tone]}`} aria-hidden />
      {label}
    </span>
  );
}

export function ProductCard({ product }: { product: Product }) {
  const href = `/products/${product.slug}`;
  return (
    <article className="card group relative flex flex-col p-3 transition-shadow hover:shadow-[0_10px_30px_-12px_rgba(14,21,18,0.18)]">
      <div className="relative grid h-[210px] place-items-center overflow-hidden rounded-[12px] bg-bg">
        {/* Cards use the flat illustrations from the design; real photos appear on the detail page. */}
        <DeviceArt
          art={product.art}
          className={
            product.art.kind === "phone"
              ? "h-[188px] w-auto"
              : product.art.kind === "laptop"
                ? "h-[128px] w-auto"
                : product.art.kind === "headphones"
                  ? "h-[150px] w-auto"
                  : "h-[118px] w-auto"
          }
        />
        <div className="absolute left-3 top-3">
          <GradeBadge {...product.badge} />
        </div>
        <WishButton product={product} className="absolute right-3 top-3 z-10" />
      </div>

      <div className="flex flex-1 flex-col px-1.5 pb-1 pt-4">
        <h3 className="text-[17px] font-semibold leading-snug tracking-[-0.01em]">
          <Link href={href} className="after:absolute after:inset-0 after:rounded-[18px] focus-visible:outline-none">
            {product.title}
          </Link>
        </h3>
        <p className="mt-1.5 font-mono text-[12.5px] text-muted">{product.specs.join(" · ")}</p>
        <p className="mt-1 text-[14px] text-green-ink">{product.highlight}</p>

        <div className="mt-auto flex items-end justify-between gap-3 pt-4">
          <div>
            <p className="flex items-baseline gap-2">
              <span className="font-mono text-[19px] font-medium">Rs {npr(product.priceNpr)}</span>
              {product.mrpNpr && product.mrpNpr > product.priceNpr && (
                <span className="font-mono text-[12px] text-muted line-through">{npr(product.mrpNpr)}</span>
              )}
            </p>
            <p className="mt-0.5 text-[13px] text-muted">
              {!product.payOnDelivery && product.monthlyNpr
                ? `or Rs ${monthlyRounded(product.monthlyNpr)}/mo`
                : "Pay on delivery"}
            </p>
          </div>
          <div className="relative z-10">
            <AddButton product={product} />
          </div>
        </div>
      </div>
    </article>
  );
}

export function ProductGridSkeleton({ count = 4 }: { count?: number }) {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {Array.from({ length: count }).map((_, i) => (
        <div key={i} className="card h-[372px] animate-pulse p-3">
          <div className="h-[210px] rounded-[12px] bg-bg" />
          <div className="mt-4 h-4 w-2/3 rounded bg-bg" />
          <div className="mt-3 h-3 w-1/2 rounded bg-bg" />
        </div>
      ))}
    </div>
  );
}
