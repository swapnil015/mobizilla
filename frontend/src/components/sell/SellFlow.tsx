"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { Field } from "@/components/repair/QuickBook";
import { useSession } from "@/components/providers";
import { apiGet, apiSend, errorMessage, fieldError } from "@/lib/client";
import { cx, npr } from "@/lib/format";
import { whatsappHref } from "@/lib/site";
import type { TradeInCatalog, TradeInEstimate, TradeInModel, TradeInQuestion, TradeInQuote } from "@/lib/types";
import { PHONE_RE, useDateBounds } from "@/lib/validation";

type Step = 1 | 2 | 3;
type AnswerMap = Record<string, string | string[]>;

/** The home widget's quick condition pre-answers the screen and frame questions. */
const QUICK: Record<string, AnswerMap> = {
  like_new: { screen: "flawless", body: "flawless" },
  good: { screen: "light", body: "light" },
  fair: { screen: "visible", body: "visible" },
  cracked: { screen: "cracked", body: "light" },
};

/** Optional prefill from the home page widget: /sell?model=iphone-13&storage=128 GB&condition=good */
function prefillFrom(params: { get(key: string): string | null }, catalog: TradeInCatalog) {
  const modelId = params.get("model");
  const wantStorage = params.get("storage") ?? "";
  for (const b of catalog.brands) {
    const m = (catalog.models[b] ?? []).find((x) => x.id === modelId);
    if (m) {
      return {
        brand: b,
        modelId: m.id,
        storage: m.storages.includes(wantStorage) ? wantStorage : m.storages[0],
        answers: QUICK[params.get("condition") ?? ""] ?? null,
      };
    }
  }
  return null;
}

function questionsFor(all: TradeInQuestion[], model: TradeInModel | undefined) {
  return all.filter((q) => !q.platform || q.platform === model?.platform);
}

/** Keeps only answers that are valid for these questions. A multi-choice question counts as answered
 *  once the customer picks options or its "none" choice (an empty list). */
function cleanAnswers(questions: TradeInQuestion[], raw: AnswerMap) {
  const out: AnswerMap = {};
  let complete = true;
  for (const q of questions) {
    const ids = new Set(q.options.map((o) => o.id));
    const v = raw[q.id];
    if (q.multi) {
      if (Array.isArray(v)) out[q.id] = v.filter((x) => ids.has(x));
      else complete = false;
    } else if (typeof v === "string" && ids.has(v)) {
      out[q.id] = v;
    } else {
      complete = false;
    }
  }
  return { answers: out, complete };
}

export function SellFlow({ catalog }: { catalog: TradeInCatalog }) {
  const params = useSearchParams();
  const { user } = useSession();

  // Optional prefill from the home page widget: /sell?model=iphone-13&storage=128 GB&condition=good
  const pre = prefillFrom(params, catalog);

  const [step, setStep] = useState<Step>(pre?.answers ? 2 : 1);
  const [brand, setBrand] = useState(pre?.brand ?? (catalog.brands.includes("Apple") ? "Apple" : catalog.brands[0]));
  const models = catalog.models[brand] ?? [];
  const [modelId, setModelId] = useState(
    pre?.modelId ?? (models.find((m) => m.id === "iphone-13") ?? models[0])?.id ?? "",
  );
  const model = models.find((m) => m.id === modelId) ?? models[0];
  const [storage, setStorage] = useState(
    pre?.storage ?? (model?.storages.includes("128 GB") ? "128 GB" : model?.storages[0]) ?? "",
  );
  const [rawAnswers, setAnswers] = useState<AnswerMap>(pre?.answers ?? {});
  const questions = useMemo(() => questionsFor(catalog.questions, model), [catalog.questions, model]);
  const { answers, complete: allAnswered } = useMemo(() => cleanAnswers(questions, rawAnswers), [questions, rawAnswers]);

  const [upTo, setUpTo] = useState<TradeInEstimate | null>(null);
  const [rawQuote, setQuote] = useState<TradeInQuote | null>(null);
  const [quoteFailed, setQuoteFailed] = useState(false);

  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [address, setAddress] = useState("");
  const [pickupDate, setPickupDate] = useState("");
  const [exchange, setExchange] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<unknown>(null);
  const [localErr, setLocalErr] = useState<Record<string, string>>({});
  const [done, setDone] = useState<{ ref: string; maxNpr: number; review: boolean; lockedUntil: string } | null>(null);
  const bounds = useDateBounds(14);

  // Pre-fill contact details once when a signed-in user becomes known (adjusting state during render).
  const [filledFor, setFilledFor] = useState<string | null>(null);
  if (user && filledFor !== user.id) {
    setFilledFor(user.id);
    setName((n) => n || user.name);
    setPhone((p) => p || user.phone);
  }

  // "Up to" headline for the chosen device.
  useEffect(() => {
    if (!model || !storage) return;
    let cancelled = false;
    apiGet<TradeInEstimate>(`/api/tradein/estimate?model=${encodeURIComponent(model.id)}&storage=${encodeURIComponent(storage)}`)
      .then((r) => !cancelled && setUpTo(r))
      .catch(() => !cancelled && setUpTo(null));
    return () => {
      cancelled = true;
    };
  }, [model, storage]);

  const quote = model && storage && allAnswered ? rawQuote : null;
  const priced = quote?.status === "ok";

  // Exact price once every question is answered.
  useEffect(() => {
    if (!model || !storage || !allAnswered) return;
    let cancelled = false;
    apiSend<TradeInQuote>("POST", "/api/tradein/quote", { modelId: model.id, storage, answers })
      .then((q) => {
        if (cancelled) return;
        setQuote(q);
        setQuoteFailed(false);
      })
      .catch(() => {
        if (cancelled) return;
        setQuote(null);
        setQuoteFailed(true);
      });
    return () => {
      cancelled = true;
    };
  }, [model, storage, answers, allAnswered]);

  function choose(q: TradeInQuestion, id: string) {
    setAnswers((a) => {
      if (!q.multi) return { ...a, [q.id]: id };
      const cur = Array.isArray(a[q.id]) ? (a[q.id] as string[]) : [];
      return { ...a, [q.id]: cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id] };
    });
  }

  const groups = useMemo(() => {
    const out: { name: string; questions: TradeInQuestion[] }[] = [];
    for (const q of questions) {
      const g = out.find((x) => x.name === q.group);
      if (g) g.questions.push(q);
      else out.push({ name: q.group, questions: [q] });
    }
    return out;
  }, [questions]);
  const answeredCount = questions.filter((q) => answers[q.id] !== undefined).length;
  const questionCount = questions.length;

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const le: Record<string, string> = {};
    if (name.trim().length < 2) le.name = "Enter your name";
    if (!PHONE_RE.test(phone)) le.phone = "10-digit mobile number, e.g. 98XXXXXXXX";
    if (address.trim().length < 5) le.address = "Where should we collect it?";
    if (!pickupDate) le.pickupDate = "Pick a date";
    setLocalErr(le);
    if (Object.keys(le).length) return;
    setBusy(true);
    setErr(null);
    try {
      const res = await apiSend<{ ref: string; maxNpr: number; review: boolean; lockedUntil: string }>(
        "POST",
        "/api/tradein/requests",
        {
          modelId: model!.id,
          storage,
          answers,
          name: name.trim(),
          phone,
          address: address.trim(),
          pickupDate,
          exchange,
        },
      );
      setDone(res);
    } catch (e) {
      setErr(e);
    } finally {
      setBusy(false);
    }
  }

  const fe = (f: string) => localErr[f] ?? fieldError(err, f);
  const progress = done ? 100 : step === 1 ? 34 : step === 2 ? 67 : 90;
  const deviceName = model ? `${model.name} · ${storage}` : "Your device";

  return (
    <>
      <div className="-mt-2 mb-7 flex gap-2 lg:-mt-[76px] lg:justify-end" aria-label="Progress">
        {(["Device", "Condition", "Pickup"] as const).map((label, i) => {
          const n = (i + 1) as Step;
          const current = !done && step === n;
          const reachable = !done && (n < step || (n === 2 && !!model) || (n === 3 && priced));
          return (
            <button
              key={label}
              type="button"
              disabled={!reachable && !current}
              aria-current={current ? "step" : undefined}
              onClick={() => setStep(n)}
              className={cx("pill h-9 gap-2 px-4 text-[14.5px] disabled:cursor-default disabled:hover:border-line", current && "!border-ink !bg-ink !text-white")}
            >
              <span className="font-mono text-[12px] opacity-80">{n}</span>
              {label}
            </button>
          );
        })}
      </div>

      <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_340px] lg:items-start">
        <section className="card rounded-[22px] p-6 sm:p-8">
          {done ? (
            <div role="status">
              <p className="kicker text-green-ink">Price locked</p>
              <h2 className="heading mt-4 text-[34px]">We&apos;ll see you at your door.</h2>
              <p className="mt-4 max-w-xl text-[17px] text-muted">
                Reference <span className="font-mono font-medium text-ink">{done.ref}</span>. Your offer of{" "}
                <span className="font-mono text-ink">Rs {npr(done.maxNpr)}</span> is locked until{" "}
                {new Date(done.lockedUntil).toLocaleString("en-GB", { dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Kathmandu" })}
                . {done.review ? "A technician will double-check the price, then we'll" : "We'll"} message you on WhatsApp to confirm the pickup time.
              </p>
              <div className="mt-7 flex flex-wrap gap-3">
                <Link href="/shop?category=phones" className="btn btn-dark h-12">
                  Browse phones
                </Link>
                <Link href="/" className="btn btn-outline h-12">
                  Back to home
                </Link>
              </div>
            </div>
          ) : step === 1 ? (
            <>
              <h2 className="heading text-[28px] sm:text-[32px]">Which device are you selling?</h2>
              <div role="radiogroup" aria-label="Brand" className="mt-6 grid grid-cols-3 gap-2.5 sm:grid-cols-6">
                {catalog.brands.map((b) => (
                  <button
                    key={b}
                    type="button"
                    role="radio"
                    aria-checked={brand === b}
                    className="tile h-16"
                    onClick={() => {
                      setBrand(b);
                      const first = (catalog.models[b] ?? [])[0];
                      setModelId(first?.id ?? "");
                      setStorage(first?.storages[0] ?? "");
                    }}
                  >
                    {b}
                  </button>
                ))}
              </div>
              <div className="mt-8 grid gap-4 sm:grid-cols-2">
                <div>
                  <label className="label" htmlFor="sl-model">
                    Model
                  </label>
                  <select
                    id="sl-model"
                    className="field"
                    value={model?.id ?? ""}
                    disabled={!models.length}
                    onChange={(e) => {
                      const m = models.find((x) => x.id === e.target.value);
                      setModelId(e.target.value);
                      setStorage(m?.storages[0] ?? "");
                    }}
                  >
                    {models.length === 0 && <option>Ask us for a quote</option>}
                    {models.map((m) => (
                      <option key={m.id} value={m.id}>
                        {m.name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="label" htmlFor="sl-storage">
                    Storage
                  </label>
                  <select id="sl-storage" className="field" value={storage} disabled={!model} onChange={(e) => setStorage(e.target.value)}>
                    {(model?.storages ?? []).map((s) => (
                      <option key={s}>{s}</option>
                    ))}
                  </select>
                </div>
              </div>
              {models.length ? (
                <button type="button" className="btn btn-dark mt-6 h-[52px]" onClick={() => setStep(2)}>
                  Next: condition →
                </button>
              ) : (
                <Link href="/daino" className="btn btn-dark mt-6 h-[52px]">
                  Ask dAIno for a quote →
                </Link>
              )}
            </>
          ) : step === 2 ? (
            <>
              <h2 className="heading text-[28px] sm:text-[32px]">How is it holding up?</h2>
              <p className="mt-2 text-[16px] text-muted">
                Be honest: we check at pickup, and accurate answers mean the price you lock is the price you get.
              </p>
              <div className="mt-7 space-y-9">
                {groups.map((g) => (
                  <div key={g.name}>
                    <h3 className="kicker text-[12px] text-muted">{g.name}</h3>
                    <div className="mt-4 space-y-6">
                      {g.questions.map((q) => {
                        const v = answers[q.id];
                        return (
                          <fieldset key={`${q.id}-${q.platform ?? "all"}`}>
                            <legend className="text-[17px] font-semibold">{q.label}</legend>
                            {q.hint && <p className="mt-1 text-[14px] text-muted">{q.hint}</p>}
                            <div className="mt-3 flex flex-wrap gap-2">
                              {q.multi && q.noneLabel && (
                                <button
                                  type="button"
                                  aria-pressed={Array.isArray(v) && v.length === 0}
                                  onClick={() => setAnswers((a) => ({ ...a, [q.id]: [] }))}
                                  className="pill h-11 px-5"
                                >
                                  {q.noneLabel}
                                </button>
                              )}
                              {q.options.map((o) => (
                                <button
                                  key={o.id}
                                  type="button"
                                  aria-pressed={q.multi ? Array.isArray(v) && v.includes(o.id) : v === o.id}
                                  onClick={() => choose(q, o.id)}
                                  className="pill h-11 px-5"
                                >
                                  {q.multi && (
                                    <span aria-hidden="true" className="mr-1.5 font-mono">
                                      {Array.isArray(v) && v.includes(o.id) ? "✓" : "+"}
                                    </span>
                                  )}
                                  {o.label}
                                </button>
                              ))}
                            </div>
                          </fieldset>
                        );
                      })}
                    </div>
                  </div>
                ))}
              </div>
              <div className="mt-9 flex flex-wrap items-center gap-3">
                <button type="button" className="btn btn-outline h-[52px]" onClick={() => setStep(1)}>
                  ← Back
                </button>
                <button type="button" className="btn btn-dark h-[52px]" disabled={!priced} onClick={() => setStep(3)}>
                  Next: pickup →
                </button>
                {!allAnswered ? (
                  <span className="text-[14px] text-muted">
                    {answeredCount} of {questionCount} answered
                  </span>
                ) : !quote ? (
                  <span className="text-[14px] text-muted" role="status">
                    {quoteFailed ? "We couldn't work out the price. Check your connection and try again." : "Working out your price…"}
                  </span>
                ) : null}
              </div>
              {quote && !priced && (
                <div role="alert" className="mt-5 rounded-[14px] border border-line bg-mint px-5 py-4">
                  <p className="text-[16px] font-semibold">
                    {quote.status === "rejected" ? "We can't buy this phone online" : "This one needs a quote in the shop"}
                  </p>
                  <p className="mt-1 text-[15px] leading-[1.45] text-muted">{quote.reason}</p>
                  <Link
                    href={whatsappHref(`Hi Mobizilla, I'd like a quote for my ${deviceName}.`)}
                    className="link-arrow mt-2 inline-block text-[15px] text-green-ink"
                  >
                    Ask for a quote →
                  </Link>
                </div>
              )}
            </>
          ) : (
            <form onSubmit={submit} noValidate>
              <h2 className="heading text-[28px] sm:text-[32px]">Where should we collect it?</h2>
              <p className="mt-2 text-[16px] text-muted">Free pickup inside the Kathmandu Valley. You&apos;re paid before we leave.</p>
              <div className="mt-7 grid gap-x-4 gap-y-5 sm:grid-cols-2">
                <Field label="Name" id="sl-name" error={fe("name")}>
                  <input id="sl-name" className="field" autoComplete="name" maxLength={80} placeholder="Full name" value={name} onChange={(e) => setName(e.target.value)} aria-invalid={!!fe("name")} />
                </Field>
                <Field label="Phone" id="sl-phone" error={fe("phone")}>
                  <input
                    id="sl-phone"
                    type="tel"
                    inputMode="numeric"
                    autoComplete="tel-national"
                    className="field"
                    maxLength={10}
                    placeholder="98XXXXXXXX"
                    value={phone}
                    onChange={(e) => setPhone(e.target.value.replace(/\D/g, ""))}
                    aria-invalid={!!fe("phone")}
                  />
                </Field>
                <div className="sm:col-span-2">
                  <Field label="Pickup address" id="sl-address" error={fe("address")}>
                    <input id="sl-address" className="field" autoComplete="street-address" maxLength={200} placeholder="Street, tole, area" value={address} onChange={(e) => setAddress(e.target.value)} aria-invalid={!!fe("address")} />
                  </Field>
                </div>
                <Field label="Pickup date" id="sl-date" error={fe("pickupDate")}>
                  <input id="sl-date" type="date" className="field" min={bounds.min} max={bounds.max} value={pickupDate} onChange={(e) => setPickupDate(e.target.value)} aria-invalid={!!fe("pickupDate")} />
                </Field>
                <label className="flex items-center gap-3 self-end pb-3 text-[15px]">
                  <input type="checkbox" className="size-5 accent-[var(--color-green)]" checked={exchange} onChange={(e) => setExchange(e.target.checked)} />
                  Put this toward a checked phone
                </label>
              </div>
              {err != null && (
                <p role="alert" className="mt-4 text-[14px] text-[#b42318]">
                  {errorMessage(err)}
                </p>
              )}
              <div className="mt-7 flex flex-wrap gap-3">
                <button type="button" className="btn btn-outline h-[52px]" onClick={() => setStep(2)}>
                  ← Back
                </button>
                <button type="submit" className="btn btn-green h-[52px]" disabled={busy || !priced}>
                  {busy ? "Locking…" : "Lock this price for 48 hours"}
                </button>
              </div>
            </form>
          )}
        </section>

        <div className="space-y-4">
          <aside aria-labelledby="offer-title" className="rounded-[22px] bg-navy p-7 text-white" aria-live="polite">
            <p id="offer-title" className="kicker text-[12px] text-mint-on-dark">
              Your offer
            </p>
            <p className="mt-3 text-[17px] font-semibold">{deviceName}</p>
            <p className="mt-3 font-mono text-[34px] font-medium leading-[1.12] tracking-[-0.02em] sm:text-[38px]">
              {priced ? (
                <>Rs {npr(quote.maxNpr)}</>
              ) : quote ? (
                <span className="text-[24px]">{quote.status === "rejected" ? "We can't buy this one" : "Shop quote needed"}</span>
              ) : upTo?.status === "ok" ? (
                <>
                  Up to Rs <br />
                  {npr(upTo.upToNpr)}
                </>
              ) : upTo ? (
                <span className="text-[24px]">Shop quote needed</span>
              ) : (
                "—"
              )}
            </p>
            <div className="mt-5 h-1.5 overflow-hidden rounded-full bg-white/15">
              <div className="h-full rounded-full bg-mint-on-dark transition-[width] duration-500" style={{ width: `${progress}%` }} />
            </div>
            {priced ? (
              <>
                <p className="mt-5 text-[15px] leading-[1.45] text-white/80">
                  Grade {quote.grade}. {quote.review ? "A technician double-checks this price before pickup." : "Confirmed after a 10-minute check at pickup."}
                </p>
                <details className="group mt-4 border-t border-white/15 pt-4" open>
                  <summary className="cursor-pointer list-none text-[14px] font-semibold text-mint-on-dark">
                    How we worked it out <span className="inline-block transition-transform group-open:rotate-180">▾</span>
                  </summary>
                  <dl className="mt-3 space-y-2 text-[13.5px] leading-[1.35]">
                    {quote.lines?.map((l, i) => (
                      <div key={i} className="flex justify-between gap-3">
                        <dt className="text-white/80">{l.label}</dt>
                        <dd className="shrink-0 font-mono text-white">
                          {i > 0 && l.amountNpr >= 0 ? "+" : l.amountNpr < 0 ? "−" : ""}
                          {npr(Math.abs(l.amountNpr))}
                        </dd>
                      </div>
                    ))}
                    <div className="flex justify-between gap-3 border-t border-white/15 pt-2 font-semibold">
                      <dt>We pay</dt>
                      <dd className="font-mono">Rs {npr(quote.maxNpr)}</dd>
                    </div>
                  </dl>
                </details>
              </>
            ) : quote || (upTo && upTo.status !== "ok") ? (
              <>
                <p className="mt-5 text-[15px] leading-[1.45] text-white/80">{quote?.reason ?? upTo?.reason}</p>
                <Link href={whatsappHref(`Hi Mobizilla, I'd like a quote for my ${deviceName}.`)} className="link-arrow mt-3 inline-block text-[15px] text-mint-on-dark">
                  Ask for a quote →
                </Link>
              </>
            ) : (
              <p className="mt-5 text-[15px] leading-[1.45] text-white/80">Answer the questions to see your exact price and how we worked it out.</p>
            )}
            <ul className="mt-5 space-y-2 border-t border-white/15 pt-5 text-[15px] text-white/90">
              <li>✓ Price locked for 48 hours</li>
              <li>✓ Free pickup in the valley</li>
              <li>✓ Certified data wipe</li>
            </ul>
          </aside>
          <aside className="rounded-[22px] bg-mint p-6">
            <h2 className="text-[17px] font-semibold">Exchange instead?</h2>
            <p className="mt-2 text-[15px] leading-[1.45] text-muted">
              Put this offer toward a checked phone and pay only the difference.
            </p>
            <Link href="/shop?category=phones" className="link-arrow mt-4 inline-block text-[17px] text-green-ink">
              Browse phones →
            </Link>
          </aside>
        </div>
      </div>
    </>
  );
}
