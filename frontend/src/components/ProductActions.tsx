"use client";

import { useState } from "react";
import { HeartIcon, PlusIcon, CheckIcon } from "@/components/icons";
import { useSession, useWishlist } from "@/components/providers";
import { apiSend, errorMessage } from "@/lib/client";
import type { Cart, Product } from "@/lib/types";
import { cx } from "@/lib/format";

export function WishButton({ product, className = "" }: { product: Product; className?: string }) {
  const { has, toggle } = useWishlist();
  const on = has(product.id);
  return (
    <button
      type="button"
      aria-pressed={on}
      aria-label={on ? `Remove ${product.title} from wishlist` : `Save ${product.title} to wishlist`}
      onClick={() =>
        toggle({
          id: product.id,
          slug: product.slug,
          title: product.title,
          priceNpr: product.priceNpr,
          mrpNpr: product.mrpNpr,
          art: product.art,
          image: product.image,
          specs: product.specs,
          badge: product.badge,
        })
      }
      className={cx(
        "grid size-9 place-items-center rounded-full bg-white transition-colors hover:text-green-ink",
        on && "text-green",
        className,
      )}
    >
      <HeartIcon width={16} height={16} filled={on} />
    </button>
  );
}

export function useAddToCart() {
  const { setCartCount } = useSession();
  const [state, setState] = useState<"idle" | "busy" | "done" | "error">("idle");
  const [error, setError] = useState<string | null>(null);

  async function add(productId: string, variantId: string | null = null, qty = 1) {
    setState("busy");
    setError(null);
    try {
      const cart = await apiSend<Cart>("POST", "/api/cart/items", { productId, variantId, qty });
      setCartCount(cart.count);
      setState("done");
      setTimeout(() => setState("idle"), 1600);
      return true;
    } catch (e) {
      setError(errorMessage(e));
      setState("error");
      return false;
    }
  }
  return { add, state, error };
}

export function AddButton({ product }: { product: Product }) {
  const { add, state, error } = useAddToCart();
  return (
    <div className="relative">
      <button
        type="button"
        disabled={state === "busy" || !product.inStock}
        onClick={() => add(product.id)}
        aria-label={product.inStock ? `Add ${product.title} to cart` : `${product.title} is out of stock`}
        className={cx(
          "grid size-11 place-items-center rounded-full text-white transition-colors disabled:opacity-50",
          state === "done" ? "bg-green" : "bg-ink hover:bg-[#26302b]",
        )}
      >
        {state === "done" ? <CheckIcon /> : <PlusIcon width={18} height={18} />}
      </button>
      {state === "error" && error && (
        <p role="alert" className="absolute bottom-full right-0 mb-2 w-52 rounded-lg bg-ink px-3 py-2 text-[12.5px] text-white shadow-lg">
          {error}
        </p>
      )}
      <span className="sr-only" aria-live="polite">
        {state === "done" ? "Added to cart" : ""}
      </span>
    </div>
  );
}
