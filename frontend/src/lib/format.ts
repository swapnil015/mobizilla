// Nepali/Indian digit grouping: 104000 -> "1,04,000"
const grouping = new Intl.NumberFormat("en-IN", { maximumFractionDigits: 0 });

export function npr(n: number): string {
  return grouping.format(n);
}

export function rs(n: number): string {
  return `Rs ${npr(n)}`;
}

/** Card-level monthly figure, rounded to the nearest Rs 10 like the design ("or Rs 4,790/mo"). */
export function monthlyRounded(n: number): string {
  return npr(Math.round(n / 10) * 10);
}

export function savePercent(price: number, mrp: number | null): number | null {
  if (!mrp || mrp <= price) return null;
  return Math.round(((mrp - price) / mrp) * 100);
}

export function categoryTitle(c: string): string {
  const map: Record<string, string> = {
    phones: "Phones",
    laptops: "Laptops",
    audio: "Audio",
    accessories: "Accessories",
    parts: "Spare parts",
    tools: "Repair tools",
  };
  return map[c] ?? c;
}

export function cx(...parts: (string | false | null | undefined)[]): string {
  return parts.filter(Boolean).join(" ");
}
