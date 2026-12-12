"use client";

import Image from "next/image";
import { useState } from "react";
import { DeviceArt } from "@/components/DeviceArt";
import { cx } from "@/lib/format";
import type { ProductDetail } from "@/lib/types";

export function Gallery({ p }: { p: ProductDetail }) {
  const images = p.images.length ? p.images : p.image ? [p.image] : [];
  // The designs show five thumbnails; repeat what we have until real photos are uploaded.
  const thumbs = images.length ? Array.from({ length: 5 }, (_, i) => images[i % images.length]) : [];
  const [active, setActive] = useState(0);

  return (
    <div>
      <div className="relative grid aspect-[680/525] place-items-center overflow-hidden rounded-[20px] border border-line bg-white">
        <span className="absolute left-5 top-5 z-10 rounded-full bg-mint px-3 py-1.5 font-mono text-[12.5px] tracking-[0.06em] text-green-ink">
          {p.gradeLabel}
        </span>
        {thumbs.length ? (
          <Image
            src={thumbs[active]}
            alt={p.fullTitle}
            width={1100}
            height={680}
            priority
            className={cx("h-auto w-[82%] object-contain transition-opacity", active > 0 && "opacity-90")}
          />
        ) : (
          <DeviceArt art={p.art} className="h-[60%] w-auto" />
        )}
      </div>
      {thumbs.length > 0 && (
        <div className="mt-3 grid grid-cols-5 gap-3">
          {thumbs.map((src, i) => (
            <button
              key={i}
              type="button"
              aria-label={`Show photo ${i + 1}`}
              aria-pressed={active === i}
              onClick={() => setActive(i)}
              className={cx(
                "grid aspect-square place-items-center overflow-hidden rounded-[12px] border bg-white transition-colors",
                active === i ? "border-2 border-ink" : "border-line hover:border-subtle",
              )}
            >
              <Image src={src} alt="" width={220} height={136} className={cx("w-[72%]", active !== i && "opacity-70 saturate-50")} />
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
