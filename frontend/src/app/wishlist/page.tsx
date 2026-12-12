"use client";

import Image from "next/image";
import Link from "next/link";
import { DeviceArt } from "@/components/DeviceArt";
import { useWishlist } from "@/components/providers";
import { npr } from "@/lib/format";

export default function WishlistPage() {
  const { items, toggle } = useWishlist();
  return (
    <section className="container-page mb-24 pt-14 lg:mb-[100px] lg:pt-16">
      <p className="kicker text-muted">Wishlist</p>
      <h1 className="display mt-5 text-[44px] sm:text-[56px]">Saved for later.</h1>
      {items.length === 0 ? (
        <div className="card mt-10 grid place-items-center rounded-[22px] px-6 py-20 text-center">
          <p className="text-[18px]">Tap the heart on any device to save it here.</p>
          <Link href="/shop" className="btn btn-dark mt-6 h-12">
            Browse devices
          </Link>
        </div>
      ) : (
        <ul className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {items.map((p) => (
            <li key={p.id} className="card flex flex-col p-3">
              <Link href={`/products/${p.slug}`} className="grid h-[180px] place-items-center rounded-[12px] bg-bg">
                {p.image ? <Image src={p.image} alt="" width={200} height={124} className="w-[70%]" /> : <DeviceArt art={p.art} className="h-[120px] w-auto" />}
              </Link>
              <div className="flex flex-1 flex-col px-1.5 pt-4">
                <Link href={`/products/${p.slug}`} className="text-[17px] font-semibold hover:underline">
                  {p.title}
                </Link>
                <p className="mt-1 font-mono text-[12.5px] text-muted">{p.specs.join(" · ")}</p>
                <div className="mt-auto flex items-center justify-between pt-4">
                  <span className="font-mono text-[18px]">Rs {npr(p.priceNpr)}</span>
                  <button type="button" onClick={() => toggle(p)} className="text-[14px] text-muted underline underline-offset-2 hover:text-ink">
                    Remove
                  </button>
                </div>
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
