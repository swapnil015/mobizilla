"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { useSession } from "@/components/providers";
import { Field } from "@/components/repair/QuickBook";
import { apiSend, errorMessage, fieldError, loadSession } from "@/lib/client";
import type { SessionUser } from "@/lib/types";
import { EMAIL_RE, PHONE_RE } from "@/lib/validation";

export function AuthForms() {
  const router = useRouter();
  const { setUser, refresh } = useSession();
  const [mode, setMode] = useState<"signin" | "register">("signin");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<unknown>(null);
  const [localErr, setLocalErr] = useState<Record<string, string>>({});

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const le: Record<string, string> = {};
    if (!EMAIL_RE.test(email)) le.email = "Enter a valid email";
    if (mode === "register") {
      if (name.trim().length < 2) le.name = "Enter your name";
      if (!PHONE_RE.test(phone)) le.phone = "10-digit mobile number, e.g. 98XXXXXXXX";
      if (password.length < 10) le.password = "Use at least 10 characters";
    } else if (!password) le.password = "Enter your password";
    setLocalErr(le);
    if (Object.keys(le).length) return;

    setBusy(true);
    setErr(null);
    try {
      const body =
        mode === "register"
          ? { name: name.trim(), email: email.trim().toLowerCase(), phone, password }
          : { email: email.trim().toLowerCase(), password };
      const res = await apiSend<{ user: SessionUser }>("POST", `/api/auth/${mode === "register" ? "register" : "login"}`, body);
      setUser(res.user);
      // The session id rotated on sign-in: fetch the new CSRF token before anything else.
      await loadSession(true);
      await refresh();
      setPassword("");
      router.push("/account");
    } catch (e) {
      setErr(e);
      setPassword("");
    } finally {
      setBusy(false);
    }
  }

  const fe = (f: string) => localErr[f] ?? fieldError(err, f);

  return (
    <div className="card mx-auto max-w-[480px] rounded-[22px] p-6 sm:p-8">
      <div role="tablist" className="grid grid-cols-2 gap-1 rounded-full bg-bg p-1">
        {(["signin", "register"] as const).map((m) => (
          <button
            key={m}
            role="tab"
            type="button"
            aria-selected={mode === m}
            onClick={() => {
              setMode(m);
              setErr(null);
              setLocalErr({});
            }}
            className="h-10 rounded-full text-[15px] font-semibold text-muted aria-selected:bg-ink aria-selected:text-white"
          >
            {m === "signin" ? "Sign in" : "Create account"}
          </button>
        ))}
      </div>

      <form onSubmit={submit} noValidate className="mt-7 space-y-4">
        {mode === "register" && (
          <Field label="Full name" id="au-name" error={fe("name")}>
            <input id="au-name" className="field" autoComplete="name" maxLength={80} value={name} onChange={(e) => setName(e.target.value)} aria-invalid={!!fe("name")} />
          </Field>
        )}
        <Field label="Email" id="au-email" error={fe("email")}>
          <input id="au-email" type="email" className="field" autoComplete="email" maxLength={120} value={email} onChange={(e) => setEmail(e.target.value)} aria-invalid={!!fe("email")} />
        </Field>
        {mode === "register" && (
          <Field label="Mobile" id="au-phone" error={fe("phone")}>
            <input id="au-phone" type="tel" inputMode="numeric" autoComplete="tel-national" maxLength={10} placeholder="98XXXXXXXX" className="field" value={phone} onChange={(e) => setPhone(e.target.value.replace(/\D/g, ""))} aria-invalid={!!fe("phone")} />
          </Field>
        )}
        <Field label="Password" id="au-password" error={fe("password")}>
          <input
            id="au-password"
            type="password"
            className="field"
            autoComplete={mode === "register" ? "new-password" : "current-password"}
            minLength={mode === "register" ? 10 : undefined}
            maxLength={128}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            aria-invalid={!!fe("password")}
          />
        </Field>
        {mode === "register" && <p className="text-[13px] text-muted">At least 10 characters. A short sentence is easier to remember than symbols.</p>}
        {err != null && (
          <p role="alert" className="text-[14px] text-[#b42318]">
            {errorMessage(err)}
          </p>
        )}
        <button type="submit" disabled={busy} className="btn btn-dark h-[52px] w-full">
          {busy ? "Please wait…" : mode === "signin" ? "Sign in" : "Create account"}
        </button>
      </form>
    </div>
  );
}
