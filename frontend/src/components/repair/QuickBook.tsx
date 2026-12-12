"use client";

import Link from "next/link";
import { useState } from "react";
import { apiSend, errorMessage, fieldError } from "@/lib/client";
import type { RepairCatalog } from "@/lib/types";
import { PHONE_RE, isSaturday, useDateBounds } from "@/lib/validation";

export function QuickBook({ catalog }: { catalog: RepairCatalog }) {
  const [brand, setBrand] = useState(catalog.brands[0] ?? "Apple");
  const [model, setModel] = useState("");
  const [issue, setIssue] = useState(catalog.issues.find((i) => i.id === "cracked-screen")?.id ?? catalog.issues[0]?.id ?? "");
  const [date, setDate] = useState("");
  const [phone, setPhone] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<unknown>(null);
  const [done, setDone] = useState<string | null>(null);
  const [localErr, setLocalErr] = useState<Record<string, string>>({});
  const bounds = useDateBounds();

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const le: Record<string, string> = {};
    if (!model.trim()) le.model = "Tell us the model";
    if (!date) le.date = "Pick a date";
    else if (isSaturday(date)) le.date = "The lab is closed on Saturdays";
    if (!PHONE_RE.test(phone)) le.phone = "10-digit mobile number, e.g. 98XXXXXXXX";
    setLocalErr(le);
    if (Object.keys(le).length) return;
    setBusy(true);
    setErr(null);
    try {
      const res = await apiSend<{ ref: string }>("POST", "/api/repairs/bookings", {
        brand,
        model: model.trim(),
        issue,
        date,
        phone,
      });
      setDone(res.ref);
    } catch (e) {
      setErr(e);
    } finally {
      setBusy(false);
    }
  }

  if (done) {
    return (
      <div className="rounded-[20px] bg-white p-8 text-ink" role="status">
        <p className="kicker text-green-ink">Slot requested</p>
        <p className="heading mt-3 text-[30px]">You&apos;re booked in.</p>
        <p className="mt-3 text-[16px] text-muted">
          Your reference is <span className="font-mono font-medium text-ink">{done}</span>. We&apos;ll confirm the price on
          WhatsApp before you come in.
        </p>
        <Link href="/repair/book" className="link-arrow mt-5 inline-block text-green-ink">
          Add more detail to your booking →
        </Link>
      </div>
    );
  }

  const fe = (f: string) => localErr[f] ?? fieldError(err, f);

  return (
    <form onSubmit={submit} noValidate className="rounded-[20px] bg-white p-6 text-ink sm:p-7">
      <div className="grid gap-x-4 gap-y-5 sm:grid-cols-2">
        <div>
          <label className="label" htmlFor="qb-brand">
            Brand
          </label>
          <select id="qb-brand" className="field" value={brand} onChange={(e) => setBrand(e.target.value)}>
            {catalog.brands.map((b) => (
              <option key={b}>{b}</option>
            ))}
          </select>
        </div>
        <Field label="Model" id="qb-model" error={fe("model")}>
          <input
            id="qb-model"
            className="field"
            placeholder="e.g. iPhone 12"
            value={model}
            maxLength={60}
            onChange={(e) => setModel(e.target.value)}
            list="qb-models"
            aria-invalid={!!fe("model")}
          />
          <datalist id="qb-models">
            {(catalog.models[brand] ?? []).map((m) => (
              <option key={m} value={m} />
            ))}
          </datalist>
        </Field>
        <div className="sm:col-span-2">
          <label className="label" htmlFor="qb-issue">
            What&apos;s wrong?
          </label>
          <select id="qb-issue" className="field" value={issue} onChange={(e) => setIssue(e.target.value)}>
            {catalog.issues.map((i) => (
              <option key={i.id} value={i.id}>
                {i.title}
              </option>
            ))}
          </select>
        </div>
        <Field label="Date" id="qb-date" error={fe("date")}>
          <input id="qb-date" type="date" className="field" min={bounds.min} max={bounds.max} value={date} onChange={(e) => setDate(e.target.value)} aria-invalid={!!fe("date")} />
        </Field>
        <Field label="Phone" id="qb-phone" error={fe("phone")}>
          <input
            id="qb-phone"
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
      </div>
      {err != null && !Object.keys((err as { fields?: object }).fields ?? {}).length && (
        <p role="alert" className="mt-4 text-[14px] text-[#b42318]">
          {errorMessage(err)}
        </p>
      )}
      <button type="submit" disabled={busy} className="btn btn-green mt-5 h-[50px] w-full">
        {busy ? "Sending…" : "Request slot"}
      </button>
    </form>
  );
}

export function Field({ label, id, error, children }: { label: string; id: string; error?: string; children: React.ReactNode }) {
  return (
    <div>
      <label className="label" htmlFor={id}>
        {label}
      </label>
      {children}
      {error && (
        <p className="mt-1.5 text-[13px] text-[#b42318]" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
