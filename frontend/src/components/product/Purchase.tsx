"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { MinusIcon, PlusIcon } from "@/components/icons";
import { useAddToCart } from "@/components/ProductActions";
import { cx, npr, savePercent } from "@/lib/format";
import type { ProductDetail } from "@/lib/types";

const MAX_QTY = 5;

export function Purchase({ p }: { p: ProductDetail }) {
  const router = useRouter();
  const [colour, setColour] = useState(p.colours[0]?.name ?? null);
  const [variantId, setVariantId] = useState(p.variants[0]?.id ?? null);
  const [qty, setQty] = useState(1);
  const { add, state, error } = useAddToCart();

  const variant = p.variants.find((v) => v.id === variantId);
  const price = variant?.priceNpr ?? p.priceNpr;
  const mrp = p.mrpNpr ? p.mrpNpr + (price - p.priceNpr) : null;
  const save = savePercent(price, mrp);
  const monthly = Math.round(price / 12);
  const maxQty = Math.max(1, Math.min(MAX_QTY, p.stock || MAX_QTY));

  return (
    <div>
      <div className="mt-7 flex flex-wrap items-center gap-x-3 gap-y-2">
        <p className="font-mono text-[40px] font-medium leading-none tracking-[-0.03em] sm:text-[44px]">Rs {npr(price)}</p>
        {mrp && mrp > price && <p className="font-mono text-[15px] text-muted line-through">{npr(mrp)}</p>}
        {save && (
          <span className="rounded-[5px] bg-ink px-2 py-1 font-mono text-[12px] tracking-[0.04em] text-white">SAVE {save}%</span>
        )}
      </div>
      <p className="mt-4 text-[15px] text-muted">
        {p.payOnDelivery ? "Pay on delivery" : `or Rs ${npr(monthly)}/mo over 12 months`} · VAT included
      </p>

      {p.colours.length > 0 && (
        <fieldset className="mt-8">
          <legend className="text-[15px] font-semibold">
            Colour <span className="font-normal text-muted">· {colour}</span>
          </legend>
          <div className="mt-3 flex gap-3">
            {p.colours.map((c) => (
              <button
                key={c.name}
                type="button"
                aria-pressed={colour === c.name}
                aria-label={c.name}
                onClick={() => setColour(c.name)}
                className={cx(
                  "grid size-11 place-items-center rounded-full border-2 transition-colors",
                  colour === c.name ? "border-ink" : "border-line hover:border-subtle",
                )}
              >
                <span className="size-8 rounded-full border border-black/10" style={{ background: c.hex }} />
              </button>
            ))}
          </div>
        </fieldset>
      )}

      {p.variants.length > 1 && (
        <fieldset className="mt-7">
          <legend className="text-[15px] font-semibold">Memory &amp; storage</legend>
          <div className="mt-3 grid gap-2.5 sm:grid-cols-3">
            {p.variants.map((v) => (
              <button
                key={v.id}
                type="button"
                aria-pressed={variantId === v.id}
                onClick={() => setVariantId(v.id)}
                className={cx(
                  "rounded-[10px] border bg-white px-3 py-3 text-left transition-colors",
                  variantId === v.id ? "border-2 border-ink px-[11px] py-[11px]" : "border-line hover:border-subtle",
                )}
              >
                <span className="block text-[15px] font-semibold">{v.label}</span>
                <span className="mt-1 block font-mono text-[12.5px] text-muted">Rs {npr(v.priceNpr)}</span>
              </button>
            ))}
          </div>
        </fieldset>
      )}

      <div className="mt-6 grid gap-2.5 sm:grid-cols-[120px_1fr_1fr]">
        <div className="flex h-[54px] items-center justify-between rounded-[10px] border border-line bg-white px-2">
          <button type="button" className="grid size-9 place-items-center rounded-md hover:bg-bg disabled:opacity-40" aria-label="Decrease quantity" disabled={qty <= 1} onClick={() => setQty((q) => Math.max(1, q - 1))}>
            <MinusIcon width={16} height={16} />
          </button>
          <output aria-live="polite" aria-label="Quantity" className="font-mono text-[16px]">
            {qty}
          </output>
          <button type="button" className="grid size-9 place-items-center rounded-md hover:bg-bg disabled:opacity-40" aria-label="Increase quantity" disabled={qty >= maxQty} onClick={() => setQty((q) => Math.min(maxQty, q + 1))}>
            <PlusIcon width={16} height={16} />
          </button>
        </div>
        <button
          type="button"
          className="btn btn-dark"
          disabled={state === "busy" || !p.inStock}
          onClick={() => add(p.id, variantId, qty)}
        >
          {state === "done" ? "Added ✓" : p.inStock ? "Add to cart" : "Out of stock"}
        </button>
        <button
          type="button"
          className="btn btn-green"
          disabled={state === "busy" || !p.inStock}
          onClick={async () => {
            if (await add(p.id, variantId, qty)) router.push("/cart");
          }}
        >
          Buy now
        </button>
      </div>
      {error && (
        <p role="alert" className="mt-3 text-[14px] text-[#b42318]">
          {error}
        </p>
      )}

      <dl className="mt-6 grid overflow-hidden rounded-[14px] border border-line bg-white sm:grid-cols-2">
        <Info title={`${p.warrantyMonths}-month warranty`} body="Claimed at our lab" />
        <Info title="Free delivery" body="Kathmandu Valley, 1–2 days" className="sm:border-l" />
        <Info title="7-day returns" body="Full refund, no questions" className="border-t" />
        <div className="border-t border-line px-4 py-4 sm:border-l">
          <dt className="text-[15px] font-semibold">Trade in your old one</dt>
          <dd className="mt-0.5 text-[15px]">
            <Link href="/sell" className="text-green-ink underline underline-offset-2 hover:text-green">
              Get a quote →
            </Link>
          </dd>
        </div>
      </dl>
    </div>
  );
}

function Info({ title, body, className = "" }: { title: string; body: string; className?: string }) {
  return (
    <div className={`border-line px-4 py-4 ${className}`}>
      <dt className="text-[15px] font-semibold">{title}</dt>
      <dd className="mt-0.5 text-[15px] text-muted">{body}</dd>
    </div>
  );
}
