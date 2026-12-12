"use client";

import Image from "next/image";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { DeviceArt } from "@/components/DeviceArt";
import { MinusIcon, PlusIcon } from "@/components/icons";
import { useSession } from "@/components/providers";
import { Field } from "@/components/repair/QuickBook";
import { apiGet, apiSend, errorMessage, fieldError } from "@/lib/client";
import { cx, npr } from "@/lib/format";
import type { Cart } from "@/lib/types";
import { EMAIL_RE, PHONE_RE } from "@/lib/validation";

const CITIES = [
  { id: "Kathmandu Valley", fee: 0, eta: "1-2 days" },
  { id: "Pokhara, Butwal, Biratnagar", fee: 300, eta: "3-4 days" },
  { id: "Rest of Nepal", fee: 500, eta: "4-6 days" },
  { id: "Store pickup", fee: 0, eta: "Today" },
];
const PAYMENTS = [
  { id: "cod", label: "Cash on delivery" },
  { id: "esewa", label: "eSewa" },
  { id: "khalti", label: "Khalti" },
  { id: "fonepay", label: "Fonepay" },
];

export function CartView() {
  const { user, setCartCount } = useSession();
  const [cart, setCart] = useState<Cart | null>(null);
  const [loadErr, setLoadErr] = useState<string | null>(null);
  const [busyItem, setBusyItem] = useState<string | null>(null);

  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [address, setAddress] = useState("");
  const [city, setCity] = useState(CITIES[0].id);
  const [payment, setPayment] = useState("cod");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<unknown>(null);
  const [localErr, setLocalErr] = useState<Record<string, string>>({});
  const [order, setOrder] = useState<{ ref: string; totalNpr: number; status: string } | null>(null);

  const load = useCallback(
    () =>
      apiGet<Cart>("/api/cart").then(
        (c) => {
          setCart(c);
          setCartCount(c.count);
          setLoadErr(null);
        },
        (e) => setLoadErr(errorMessage(e)),
      ),
    [setCartCount],
  );

  useEffect(() => {
    let cancelled = false;
    apiGet<Cart>("/api/cart").then(
      (c) => {
        if (cancelled) return;
        setCart(c);
        setCartCount(c.count);
      },
      (e) => !cancelled && setLoadErr(errorMessage(e)),
    );
    return () => {
      cancelled = true;
    };
  }, [setCartCount]);

  // Pre-fill contact details once when a signed-in user becomes known (adjusting state during render).
  const [filledFor, setFilledFor] = useState<string | null>(null);
  if (user && filledFor !== user.id) {
    setFilledFor(user.id);
    setName((n) => n || user.name);
    setPhone((p) => p || user.phone);
    setEmail((m) => m || user.email);
  }

  async function setQty(id: string, qty: number) {
    setBusyItem(id);
    try {
      const c = qty <= 0 ? await apiSend<Cart>("DELETE", `/api/cart/items/${encodeURIComponent(id)}`) : await apiSend<Cart>("PATCH", `/api/cart/items/${encodeURIComponent(id)}`, { qty });
      setCart(c);
      setCartCount(c.count);
    } catch (e) {
      setLoadErr(errorMessage(e));
    } finally {
      setBusyItem(null);
    }
  }

  const fee = CITIES.find((c) => c.id === city)?.fee ?? 0;

  async function checkout(e: React.FormEvent) {
    e.preventDefault();
    const le: Record<string, string> = {};
    if (name.trim().length < 2) le.name = "Enter your name";
    if (!PHONE_RE.test(phone)) le.phone = "10-digit mobile number, e.g. 98XXXXXXXX";
    if (email && !EMAIL_RE.test(email)) le.email = "Check the email address";
    if (city !== "Store pickup" && address.trim().length < 5) le.address = "Where should we deliver?";
    setLocalErr(le);
    if (Object.keys(le).length) return;
    setBusy(true);
    setErr(null);
    try {
      const res = await apiSend<{ ref: string; totalNpr: number; status: string }>("POST", "/api/orders", {
        name: name.trim(),
        phone,
        ...(email ? { email: email.trim() } : {}),
        address: city === "Store pickup" ? "Store pickup" : address.trim(),
        city,
        paymentMethod: payment,
      });
      setOrder(res);
      setCartCount(0);
      window.scrollTo({ top: 0, behavior: "smooth" });
    } catch (e) {
      setErr(e);
      load();
    } finally {
      setBusy(false);
    }
  }

  const fe = (f: string) => localErr[f] ?? fieldError(err, f);

  if (order) {
    return (
      <div className="card rounded-[22px] p-8 sm:p-10" role="status">
        <p className="kicker text-green-ink">Order placed</p>
        <h2 className="heading mt-4 text-[36px]">Thank you!</h2>
        <p className="mt-4 max-w-xl text-[17px] text-muted">
          Your order <span className="font-mono font-medium text-ink">{order.ref}</span> for{" "}
          <span className="font-mono text-ink">Rs {npr(order.totalNpr)}</span> is in.{" "}
          {order.status === "pending_payment"
            ? "We'll send the payment link on WhatsApp and dispatch as soon as it's paid."
            : "We'll call you to confirm delivery."}
        </p>
        <div className="mt-7 flex flex-wrap gap-3">
          <Link href={`/track?ref=${encodeURIComponent(order.ref)}`} className="btn btn-dark h-12">
            Track this order
          </Link>
          <Link href="/shop" className="btn btn-outline h-12">
            Keep shopping
          </Link>
        </div>
      </div>
    );
  }

  if (!cart) {
    return loadErr ? (
      <p role="alert" className="card rounded-[18px] p-8 text-muted">
        {loadErr}
      </p>
    ) : (
      <div className="h-[320px] animate-pulse rounded-[22px] bg-white/60" />
    );
  }

  if (cart.items.length === 0) {
    return (
      <div className="card grid place-items-center rounded-[22px] px-6 py-20 text-center">
        <p className="heading text-[30px]">Your cart is empty.</p>
        <p className="mt-3 text-muted">Every device is checked, wiped and warrantied.</p>
        <Link href="/shop" className="btn btn-dark mt-7 h-12">
          Shop refurbished
        </Link>
      </div>
    );
  }

  return (
    <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_420px] lg:items-start">
      <section aria-label="Items" className="card divide-y divide-line rounded-[22px]">
        {cart.items.map((it) => (
          <div key={it.id} className={cx("flex gap-4 p-5 sm:gap-6", busyItem === it.id && "opacity-60")}>
            <Link href={`/products/${it.product.slug}`} className="grid size-24 shrink-0 place-items-center rounded-[12px] bg-bg sm:size-28">
              {it.product.image ? (
                <Image src={it.product.image} alt="" width={96} height={60} className="w-[80%]" />
              ) : (
                <DeviceArt art={it.product.art} className="h-[70%] w-auto" />
              )}
            </Link>
            <div className="flex flex-1 flex-col">
              <div className="flex justify-between gap-4">
                <div>
                  <Link href={`/products/${it.product.slug}`} className="text-[17px] font-semibold hover:underline">
                    {it.product.title}
                  </Link>
                  <p className="mt-1 font-mono text-[12.5px] text-muted">{it.variantLabel ?? it.product.specs.join(" · ")}</p>
                </div>
                <p className="font-mono text-[17px]">Rs {npr(it.lineNpr)}</p>
              </div>
              <div className="mt-auto flex items-center justify-between pt-3">
                <div className="flex h-10 items-center gap-3 rounded-[10px] border border-line px-1.5">
                  <button type="button" aria-label="Decrease quantity" disabled={busyItem === it.id} onClick={() => setQty(it.id, it.qty - 1)} className="grid size-7 place-items-center rounded hover:bg-bg">
                    <MinusIcon width={14} height={14} />
                  </button>
                  <span className="w-4 text-center font-mono text-[15px]">{it.qty}</span>
                  <button type="button" aria-label="Increase quantity" disabled={busyItem === it.id || it.qty >= 5} onClick={() => setQty(it.id, it.qty + 1)} className="grid size-7 place-items-center rounded hover:bg-bg disabled:opacity-40">
                    <PlusIcon width={14} height={14} />
                  </button>
                </div>
                <button type="button" disabled={busyItem === it.id} onClick={() => setQty(it.id, 0)} className="text-[14px] text-muted underline underline-offset-2 hover:text-ink">
                  Remove
                </button>
              </div>
            </div>
          </div>
        ))}
        {loadErr && (
          <p role="alert" className="p-5 text-[14px] text-[#b42318]">
            {loadErr}
          </p>
        )}
      </section>

      <form onSubmit={checkout} noValidate className="card rounded-[22px] p-6 lg:sticky lg:top-[100px]">
        <h2 className="text-[22px] font-semibold tracking-[-0.02em]">Checkout</h2>
        <div className="mt-5 space-y-4">
          <Field label="Name" id="co-name" error={fe("name")}>
            <input id="co-name" className="field" autoComplete="name" maxLength={80} value={name} onChange={(e) => setName(e.target.value)} aria-invalid={!!fe("name")} />
          </Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Phone" id="co-phone" error={fe("phone")}>
              <input id="co-phone" type="tel" inputMode="numeric" autoComplete="tel-national" maxLength={10} placeholder="98XXXXXXXX" className="field" value={phone} onChange={(e) => setPhone(e.target.value.replace(/\D/g, ""))} aria-invalid={!!fe("phone")} />
            </Field>
            <Field label="Email (optional)" id="co-email" error={fe("email")}>
              <input id="co-email" type="email" autoComplete="email" maxLength={120} className="field" value={email} onChange={(e) => setEmail(e.target.value)} aria-invalid={!!fe("email")} />
            </Field>
          </div>
          <div>
            <label htmlFor="co-city" className="label">
              Delivery
            </label>
            <select id="co-city" className="field" value={city} onChange={(e) => setCity(e.target.value)}>
              {CITIES.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.id} · {c.fee ? `Rs ${c.fee}` : "Free"} · {c.eta}
                </option>
              ))}
            </select>
          </div>
          {city !== "Store pickup" && (
            <Field label="Address" id="co-address" error={fe("address")}>
              <input id="co-address" className="field" autoComplete="street-address" maxLength={200} placeholder="Street, tole, area, city" value={address} onChange={(e) => setAddress(e.target.value)} aria-invalid={!!fe("address")} />
            </Field>
          )}
          <fieldset>
            <legend className="label">Payment</legend>
            <div className="grid grid-cols-2 gap-2">
              {PAYMENTS.map((p) => (
                <button key={p.id} type="button" aria-pressed={payment === p.id} onClick={() => setPayment(p.id)} className="pill h-11 w-full">
                  {p.label}
                </button>
              ))}
            </div>
          </fieldset>
        </div>

        <dl className="mt-6 space-y-1.5 border-t border-line pt-5 text-[15px]">
          <div className="flex justify-between">
            <dt className="text-muted">Subtotal</dt>
            <dd className="font-mono">Rs {npr(cart.subtotalNpr)}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">Delivery</dt>
            <dd className="font-mono">{fee ? `Rs ${npr(fee)}` : "Free"}</dd>
          </div>
          <div className="flex items-baseline justify-between pt-2">
            <dt className="text-[17px] font-semibold">Total</dt>
            <dd className="font-mono text-[26px] font-medium">Rs {npr(cart.subtotalNpr + fee)}</dd>
          </div>
        </dl>
        <p className="mt-1 text-[13px] text-muted">VAT included. Final total is confirmed by our system when you place the order.</p>
        {err != null && (
          <p role="alert" className="mt-4 text-[14px] text-[#b42318]">
            {errorMessage(err)}
          </p>
        )}
        <button type="submit" disabled={busy} className="btn btn-green mt-5 h-[52px] w-full">
          {busy ? "Placing order…" : "Place order"}
        </button>
      </form>
    </div>
  );
}
