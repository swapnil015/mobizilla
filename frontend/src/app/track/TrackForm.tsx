"use client";

import { useSearchParams } from "next/navigation";
import { useState } from "react";
import { Field } from "@/components/repair/QuickBook";
import { ApiError, apiGet, errorMessage } from "@/lib/client";
import { npr } from "@/lib/format";
import { PHONE_RE } from "@/lib/validation";

const STATUS: Record<string, string> = {
  pending_payment: "Waiting for payment",
  confirmed: "Confirmed, being prepared",
  shipped: "On the way",
  delivered: "Delivered",
  cancelled: "Cancelled",
};

export function TrackForm() {
  const params = useSearchParams();
  const [ref, setRef] = useState(params.get("ref")?.slice(0, 20) ?? "");
  const [phone, setPhone] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [res, setRes] = useState<{ ref: string; status: string; createdAt: string; totalNpr: number } | null>(null);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!/^MZ[ORS]-[A-Z0-9]{4,12}$/i.test(ref.trim()) || !PHONE_RE.test(phone)) {
      setErr("Enter the order reference (like MZO-7KQ2X9) and the mobile number used for the order.");
      return;
    }
    setBusy(true);
    setErr(null);
    setRes(null);
    try {
      const qs = new URLSearchParams({ ref: ref.trim().toUpperCase(), phone });
      setRes(await apiGet(`/api/orders/track?${qs.toString()}`));
    } catch (e) {
      setErr(e instanceof ApiError && e.status === 404 ? "No order matches those details." : errorMessage(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="card mx-auto max-w-[560px] rounded-[22px] p-6 sm:p-8">
      <form onSubmit={submit} noValidate className="space-y-4">
        <Field label="Order reference" id="tr-ref">
          <input id="tr-ref" className="field font-mono uppercase" placeholder="MZO-XXXXXX" maxLength={20} value={ref} onChange={(e) => setRef(e.target.value)} />
        </Field>
        <Field label="Mobile number" id="tr-phone">
          <input id="tr-phone" type="tel" inputMode="numeric" className="field" placeholder="98XXXXXXXX" maxLength={10} value={phone} onChange={(e) => setPhone(e.target.value.replace(/\D/g, ""))} />
        </Field>
        {err && (
          <p role="alert" className="text-[14px] text-[#b42318]">
            {err}
          </p>
        )}
        <button type="submit" disabled={busy} className="btn btn-dark h-[52px] w-full">
          {busy ? "Looking…" : "Track order"}
        </button>
      </form>
      {res && (
        <dl className="mt-7 space-y-3 border-t border-line pt-6 text-[16px]" role="status">
          <div className="flex justify-between">
            <dt className="text-muted">Order</dt>
            <dd className="font-mono">{res.ref}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">Status</dt>
            <dd className="font-semibold text-green-ink">{STATUS[res.status] ?? res.status}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">Placed</dt>
            <dd>{new Date(res.createdAt).toLocaleDateString("en-GB", { dateStyle: "medium", timeZone: "Asia/Kathmandu" })}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">Total</dt>
            <dd className="font-mono">Rs {npr(res.totalNpr)}</dd>
          </div>
        </dl>
      )}
    </div>
  );
}
