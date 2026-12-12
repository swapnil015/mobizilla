import type { Metadata } from "next";
import { CartView } from "./CartView";

export const metadata: Metadata = { title: "Your cart", robots: { index: false } };

export default function CartPage() {
  return (
    <section className="container-page mb-24 pt-14 lg:mb-[100px] lg:pt-16">
      <p className="kicker text-muted">Cart</p>
      <h1 className="display mt-5 text-[44px] sm:text-[60px]">Your cart.</h1>
      <div className="mt-10">
        <CartView />
      </div>
    </section>
  );
}
