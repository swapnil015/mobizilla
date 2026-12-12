"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";

export function SortSelect({ value }: { value: string }) {
  const router = useRouter();
  const pathname = usePathname();
  const params = useSearchParams();
  return (
    <div className="flex items-center gap-3">
      <label htmlFor="sort" className="text-[15px] text-muted">
        Sort
      </label>
      <select
        id="sort"
        className="field h-10 w-[200px] bg-white"
        value={value}
        onChange={(e) => {
          const next = new URLSearchParams(params.toString());
          if (e.target.value === "featured") next.delete("sort");
          else next.set("sort", e.target.value);
          next.delete("page");
          const s = next.toString();
          router.push(s ? `${pathname}?${s}` : pathname);
        }}
      >
        <option value="featured">Featured</option>
        <option value="price_asc">Price: low to high</option>
        <option value="price_desc">Price: high to low</option>
        <option value="newest">Newest</option>
      </select>
    </div>
  );
}
