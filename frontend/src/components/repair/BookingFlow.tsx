"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { CheckIcon } from "@/components/icons";
import { Field } from "@/components/repair/QuickBook";
import { useSession } from "@/components/providers";
import { apiSend, errorMessage, fieldError } from "@/lib/client";
import { cx, npr } from "@/lib/format";
import type { RepairCatalog, RepairQuote } from "@/lib/types";
import { PHONE_RE, isSaturday, useDateBounds } from "@/lib/validation";

export function BookingFlow({ catalog }: { catalog: RepairCatalog }) {
  const params = useSearchParams();
  const { user } = useSession();
  const preIssue = params.get("issue");

  const [brand, setBrand] = useState("Apple");
  const [model, setModel] = useState("");
  const [issues, setIssues] = useState<string[]>(() =>
    preIssue && catalog.issues.some((i) => i.id === preIssue) ? [preIssue] : ["cracked-screen"].filter((id) => catalog.issues.some((i) => i.id === id)),
  );
  const [notes, setNotes] = useState("");
  const [mode, setMode] = useState<"visit" | "pickup">("visit");
  const [date, setDate] = useState("");
  const [timeSlot, setTimeSlot] = useState(catalog.timeSlots[0] ?? "");
  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [address, setAddress] = useState("");
  const [rawQuote, setQuote] = useState<RepairQuote | null>(null);
  const quote = issues.length ? rawQuote : null;
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<unknown>(null);
  const [localErr, setLocalErr] = useState<Record<string, string>>({});
  const [booked, setBooked] = useState<{ ref: string; quote: RepairQuote } | null>(null);
  const bounds = useDateBounds();

  // Pre-fill contact details once when a signed-in user becomes known (adjusting state during render).
  const [filledFor, setFilledFor] = useState<string | null>(null);
  if (user && filledFor !== user.id) {
    setFilledFor(user.id);
    setName((n) => n || user.name);
    setPhone((p) => p || user.phone);
  }

  // Server-side quote: the browser never decides the price.
  useEffect(() => {
    if (!issues.length) return;
    let cancelled = false;
    const t = setTimeout(() => {
      apiSend<RepairQuote>("POST", "/api/repairs/quote", { brand, model: model || "Unknown", issues })
        .then((q) => !cancelled && setQuote(q))
        .catch(() => !cancelled && setQuote(null));
    }, 200);
    return () => {
      cancelled = true;
      clearTimeout(t);
    };
  }, [brand, model, issues]);

  const models = catalog.models[brand] ?? [];
  const toggleIssue = (id: string) => setIssues((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]));

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const le: Record<string, string> = {};
    if (!model) le.model = "Pick a model";
    if (!issues.length) le.issues = "Pick at least one problem";
    if (!date) le.date = "Pick a date";
    else if (isSaturday(date)) le.date = "The lab is closed on Saturdays";
    if (name.trim().length < 2) le.name = "Enter your name";
    if (!PHONE_RE.test(phone)) le.phone = "10-digit mobile number, e.g. 98XXXXXXXX";
    if (mode === "pickup" && address.trim().length < 5) le.address = "Where should we pick it up?";
    setLocalErr(le);
    if (Object.keys(le).length) {
      document.getElementById(`bk-${Object.keys(le)[0]}`)?.focus();
      return;
    }
    setBusy(true);
    setErr(null);
    try {
      const res = await apiSend<{ ref: string; quote: RepairQuote }>("POST", "/api/repairs/bookings", {
        brand,
        model,
        issues,
        notes: notes.trim(),
        mode,
        date,
        timeSlot,
        name: name.trim(),
        phone,
        ...(mode === "pickup" ? { address: address.trim() } : {}),
      });
      setBooked(res);
      window.scrollTo({ top: 0, behavior: "smooth" });
    } catch (e) {
      setErr(e);
    } finally {
      setBusy(false);
    }
  }

  const fe = (f: string) => localErr[f] ?? fieldError(err, f);
  const selectedIssues = useMemo(() => catalog.issues.filter((i) => issues.includes(i.id)), [catalog.issues, issues]);

  if (booked) {
    return (
      <div className="card rounded-[20px] p-8 sm:p-10" role="status">
        <p className="kicker text-green-ink">Booking received</p>
        <h2 className="heading mt-4 text-[36px]">See you soon.</h2>
        <p className="mt-4 max-w-xl text-[17px] text-muted">
          Your reference is <span className="font-mono font-medium text-ink">{booked.ref}</span>. We&apos;ll message you on
          WhatsApp at {phone.slice(0, 3)}•••••{phone.slice(-2)} to confirm the slot and the price before any work starts.
        </p>
        <dl className="mt-6 grid max-w-md gap-2 font-mono text-[15px]">
          <div className="flex justify-between">
            <dt className="text-muted">Estimated price</dt>
            <dd>Rs {npr(booked.quote.totalNpr)}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">Estimated time</dt>
            <dd>{booked.quote.estimatedLabel}</dd>
          </div>
        </dl>
        <div className="mt-8 flex flex-wrap gap-3">
          <Link href="/" className="btn btn-dark h-12">
            Back to home
          </Link>
          <Link href="/shop?category=parts" className="btn btn-outline h-12">
            Browse parts
          </Link>
        </div>
      </div>
    );
  }

  return (
    <form onSubmit={submit} noValidate className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_394px] lg:items-start lg:gap-7">
      <div className="space-y-5">
        {/* 01 brand + model */}
        <Step n="01" title="Select your device brand">
          <div role="radiogroup" aria-label="Brand" className="grid grid-cols-3 gap-2.5 sm:grid-cols-6">
            {catalog.brands.map((b) => (
              <button
                key={b}
                type="button"
                role="radio"
                aria-checked={brand === b}
                onClick={() => {
                  setBrand(b);
                  setModel("");
                }}
                className="tile"
              >
                {b}
              </button>
            ))}
          </div>
          <div className="mt-6 max-w-[360px]">
            <Field label="Model" id="bk-model" error={fe("model")}>
              {models.length ? (
                <select id="bk-model" className="field" value={model} onChange={(e) => setModel(e.target.value)} aria-invalid={!!fe("model")}>
                  <option value="">Pick a model</option>
                  {models.map((m) => (
                    <option key={m}>{m}</option>
                  ))}
                </select>
              ) : (
                <input id="bk-model" className="field" placeholder="Type your model" maxLength={60} value={model} onChange={(e) => setModel(e.target.value)} aria-invalid={!!fe("model")} />
              )}
            </Field>
          </div>
        </Step>

        {/* 02 issues */}
        <Step n="02" title="What needs fixing?" aside="Pick all that apply">
          <div className="grid gap-2.5 sm:grid-cols-2 xl:grid-cols-3" id="bk-issues" tabIndex={-1}>
            {catalog.issues.map((i) => {
              const on = issues.includes(i.id);
              return (
                <button
                  key={i.id}
                  type="button"
                  role="checkbox"
                  aria-checked={on}
                  onClick={() => toggleIssue(i.id)}
                  className={cx(
                    "flex items-start justify-between gap-3 rounded-[12px] border px-[17px] py-[15px] text-left transition-colors",
                    on ? "border-2 border-green bg-mint px-4 py-3.5" : "border-line bg-white hover:border-subtle",
                  )}
                >
                  <span>
                    <span className="block text-[16px] font-semibold">{i.title}</span>
                    <span className="mt-1.5 block font-mono text-[12.5px] text-muted">
                      {i.priceFromNpr != null ? `from Rs ${npr(i.priceFromNpr)}` : (i.label ?? "we'll quote")}
                    </span>
                  </span>
                  <span
                    aria-hidden
                    className={cx(
                      "grid size-[22px] shrink-0 place-items-center rounded-[5px] border-[1.5px]",
                      on ? "border-green bg-green text-white" : "border-[#b9b4a7]",
                    )}
                  >
                    {on && <CheckIcon width={14} height={14} />}
                  </span>
                </button>
              );
            })}
          </div>
          {fe("issues") && (
            <p className="mt-2 text-[13px] text-[#b42318]" role="alert">
              {fe("issues")}
            </p>
          )}
          <div className="mt-6">
            <label htmlFor="bk-notes" className="label">
              Anything else we should know?
            </label>
            <textarea
              id="bk-notes"
              className="field"
              maxLength={1000}
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              placeholder="e.g. dropped it yesterday, touch stops working near the top"
            />
          </div>
        </Step>

        {/* 03 schedule */}
        <Step n="03" title="Schedule">
          <div role="radiogroup" aria-label="Visit or pickup" className="grid gap-2.5 sm:grid-cols-2">
            {[
              { id: "visit" as const, t: "Visit the lab", d: "Walk in at your slot" },
              { id: "pickup" as const, t: "Doorstep pickup", d: "Free inside the valley" },
            ].map((o) => (
              <button
                key={o.id}
                type="button"
                role="radio"
                aria-checked={mode === o.id}
                onClick={() => setMode(o.id)}
                className={cx(
                  "rounded-[12px] border bg-white px-[17px] py-[15px] text-left transition-colors",
                  mode === o.id ? "border-2 border-ink px-4 py-3.5" : "border-line hover:border-subtle",
                )}
              >
                <span className="block text-[17px] font-semibold">{o.t}</span>
                <span className="mt-0.5 block text-[14px] text-muted">{o.d}</span>
              </button>
            ))}
          </div>
          <div className="mt-6 grid gap-x-3.5 gap-y-5 sm:grid-cols-2">
            <Field label="Date" id="bk-date" error={fe("date")}>
              <input id="bk-date" type="date" className="field" min={bounds.min} max={bounds.max} value={date} onChange={(e) => setDate(e.target.value)} aria-invalid={!!fe("date")} />
            </Field>
            <Field label="Time" id="bk-time" error={fe("timeSlot")}>
              <select id="bk-time" className="field" value={timeSlot} onChange={(e) => setTimeSlot(e.target.value)}>
                {catalog.timeSlots.map((s) => (
                  <option key={s}>{s}</option>
                ))}
              </select>
            </Field>
            <Field label="Name" id="bk-name" error={fe("name")}>
              <input id="bk-name" className="field" autoComplete="name" placeholder="Full name" maxLength={80} value={name} onChange={(e) => setName(e.target.value)} aria-invalid={!!fe("name")} />
            </Field>
            <Field label="Phone" id="bk-phone" error={fe("phone")}>
              <input
                id="bk-phone"
                type="tel"
                inputMode="numeric"
                autoComplete="tel-national"
                className="field"
                placeholder="98XXXXXXXX"
                maxLength={10}
                value={phone}
                onChange={(e) => setPhone(e.target.value.replace(/\D/g, ""))}
                aria-invalid={!!fe("phone")}
              />
            </Field>
            {mode === "pickup" && (
              <div className="sm:col-span-2">
                <Field label="Pickup address" id="bk-address" error={fe("address")}>
                  <input id="bk-address" className="field" autoComplete="street-address" placeholder="Street, tole, area" maxLength={200} value={address} onChange={(e) => setAddress(e.target.value)} aria-invalid={!!fe("address")} />
                </Field>
              </div>
            )}
          </div>
        </Step>
      </div>

      {/* Summary */}
      <aside aria-labelledby="sum-title" className="card rounded-[20px] p-6 lg:sticky lg:top-[100px]">
        <h2 id="sum-title" className="text-[22px] font-semibold tracking-[-0.02em]">
          Repair summary
        </h2>
        <dl className="mt-4 space-y-2.5 text-[15px]">
          <div className="flex justify-between gap-4">
            <dt className="text-muted">Device</dt>
            <dd className="text-right font-semibold">{[brand, model].filter(Boolean).join(" ")}</dd>
          </div>
          {selectedIssues.map((i) => {
            const line = quote?.lines.find((l) => l.id === i.id);
            return (
              <div key={i.id} className="flex justify-between gap-4">
                <dt>{i.title}</dt>
                <dd className="font-mono text-[14px]">{line && line.priceNpr > 0 ? `Rs ${npr(line.priceNpr)}` : (i.label ?? "we'll quote")}</dd>
              </div>
            );
          })}
        </dl>
        <div className="mt-4 grid grid-cols-2 gap-2.5">
          <div className="rounded-[12px] bg-bg px-3.5 py-3">
            <p className="text-[13px] text-muted">Estimated time</p>
            <p className="mt-1 font-mono text-[18px]">{quote?.estimatedLabel ?? "—"}</p>
          </div>
          <div className="rounded-[12px] bg-bg px-3.5 py-3">
            <p className="text-[13px] text-muted">Warranty</p>
            <p className="mt-1 font-mono text-[18px]">{catalog.warrantyDays} days</p>
          </div>
        </div>
        <dl className="mt-5 space-y-1.5 border-t border-line pt-5 text-[14.5px]">
          <div className="flex justify-between">
            <dt className="text-muted">Parts &amp; labour</dt>
            <dd className="font-mono">Rs {npr(quote?.partsLabourNpr ?? 0)}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">VAT ({Math.round(catalog.vatRate * 100)}%)</dt>
            <dd className="font-mono">Rs {npr(quote?.vatNpr ?? 0)}</dd>
          </div>
        </dl>
        <div className="mt-4 flex items-baseline justify-between">
          <span className="text-[17px] font-semibold">Estimated price</span>
          <span className="font-mono text-[28px] font-medium tracking-[-0.02em]" aria-live="polite">
            Rs {npr(quote?.totalNpr ?? 0)}
          </span>
        </div>
        {quote?.needsDiagnosis && <p className="mt-2 text-[13px] text-green-ink">+ free diagnosis for the items we quote after a check</p>}
        {err != null && (
          <p role="alert" className="mt-4 text-[14px] text-[#b42318]">
            {errorMessage(err)}
          </p>
        )}
        <button type="submit" disabled={busy} className="btn btn-green mt-5 h-[52px] w-full">
          {busy ? "Booking…" : "Book repair"}
        </button>
        <p className="mt-3 text-[13px] text-muted">
          Pay after the repair. If the diagnosis finds something different, we call you before doing any work.
        </p>
      </aside>
    </form>
  );
}

function Step({ n, title, aside, children }: { n: string; title: string; aside?: string; children: React.ReactNode }) {
  return (
    <section className="card rounded-[20px] p-6 sm:p-7">
      <div className="mb-6 flex items-baseline justify-between gap-4">
        <h2 className="flex items-baseline gap-3 text-[26px] font-semibold tracking-[-0.03em]">
          <span className="font-mono text-[15px] font-normal text-green-ink">{n}</span>
          {title}
        </h2>
        {aside && <span className="hidden text-[15px] text-muted sm:block">{aside}</span>}
      </div>
      {children}
    </section>
  );
}
