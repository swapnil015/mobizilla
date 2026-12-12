"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { apiSend, errorMessage } from "@/lib/client";
import { npr } from "@/lib/format";
import type { TradeInCatalog, TradeInQuote } from "@/lib/types";

export function InstantQuote({ catalog }: { catalog: TradeInCatalog }) {
  const initialBrand = catalog.brands.includes("Apple") ? "Apple" : catalog.brands[0];
  const [brand, setBrand] = useState(initialBrand);

  const options = useMemo(
    () =>
      (catalog.models[brand] ?? []).flatMap((m) =>
        m.storages.map((s) => ({ key: `${m.id}|${s}`, modelId: m.id, storage: s, label: `${m.name} · ${s}` })),
      ),
    [catalog, brand],
  );
  const [optKey, setOptKey] = useState(() => {
    const pref = options.find((o) => o.modelId === "iphone-13" && o.storage === "128 GB");
    return (pref ?? options[0])?.key ?? "";
  });
  const [condition, setCondition] = useState("good");
  const [quote, setQuote] = useState<TradeInQuote | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const selected = options.find((o) => o.key === optKey) ?? options[0];

  useEffect(() => {
    if (!selected) return;
    let cancelled = false;
    const t = setTimeout(async () => {
      setLoading(true);
      setError(null);
      try {
        const q = await apiSend<TradeInQuote>("POST", "/api/tradein/quote", {
          modelId: selected.modelId,
          storage: selected.storage,
          condition,
        });
        if (!cancelled) setQuote(q);
      } catch (e) {
        if (!cancelled) {
          setQuote(null);
          setError(errorMessage(e));
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    }, 150);
    return () => {
      cancelled = true;
      clearTimeout(t);
    };
  }, [selected, condition]);

  const sellHref = selected
    ? `/sell?model=${encodeURIComponent(selected.modelId)}&storage=${encodeURIComponent(selected.storage)}&condition=${encodeURIComponent(condition)}`
    : "/sell";

  return (
    <section
      aria-labelledby="iq-title"
      className="rounded-[22px] border border-line bg-white p-6 shadow-[0_24px_60px_-30px_rgba(14,21,18,0.25)] sm:p-7"
    >
      <div className="flex items-center justify-between">
        <h2 id="iq-title" className="text-[22px] font-semibold tracking-[-0.02em]">
          Instant quote
        </h2>
        <span className="font-mono text-[12px] tracking-[0.12em] text-muted">STEP 2 / 3</span>
      </div>

      <div className="mt-4 grid grid-cols-2 gap-3">
        <div>
          <label htmlFor="iq-brand" className="label">
            Brand
          </label>
          <select
            id="iq-brand"
            className="field"
            value={brand}
            onChange={(e) => {
              const b = e.target.value;
              setBrand(b);
              const first = (catalog.models[b] ?? [])[0];
              setOptKey(first ? `${first.id}|${first.storages[0]}` : "");
            }}
          >
            {catalog.brands
              .filter((b) => (catalog.models[b] ?? []).length > 0)
              .map((b) => (
                <option key={b}>{b}</option>
              ))}
          </select>
        </div>
        <div>
          <label htmlFor="iq-model" className="label">
            Model
          </label>
          <select id="iq-model" className="field" value={selected?.key ?? ""} onChange={(e) => setOptKey(e.target.value)}>
            {options.map((o) => (
              <option key={o.key} value={o.key}>
                {o.label}
              </option>
            ))}
          </select>
        </div>
      </div>

      <fieldset className="mt-4">
        <legend className="label">Condition</legend>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {catalog.conditions.map((c) => (
            <button
              key={c.id}
              type="button"
              aria-pressed={condition === c.id}
              onClick={() => setCondition(c.id)}
              className="pill h-10 w-full"
            >
              {c.label}
            </button>
          ))}
        </div>
      </fieldset>

      <div className="mt-4 rounded-[12px] bg-mint px-[18px] py-3.5" aria-live="polite">
        <p className="kicker text-[12px] text-green-ink">Estimated offer</p>
        <p className={`mt-2 font-mono text-[28px] font-medium leading-none tracking-[-0.02em] sm:text-[30px] ${loading ? "opacity-60" : ""}`}>
          {quote?.status === "ok" ? `Rs ${npr(quote.minNpr)} - ${npr(quote.maxNpr)}` : quote ? "Shop quote" : error ? "—" : "Rs …"}
        </p>
        <p className="mt-2.5 text-[13.5px] text-muted">
          {error ??
            (quote && quote.status !== "ok"
              ? quote.reason
              : "Depends on battery, box and bill. Answer a few questions for your exact price.")}
        </p>
      </div>

      <Link href={sellHref} className="btn btn-green mt-[18px] h-[50px] w-full">
        Get my exact price
      </Link>
    </section>
  );
}
