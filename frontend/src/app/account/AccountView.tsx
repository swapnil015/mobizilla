"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useSession } from "@/components/providers";
import { apiSend, errorMessage, loadSession } from "@/lib/client";

export function AccountView() {
  const router = useRouter();
  const { ready, user, setUser, refresh } = useSession();
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  if (!ready) return <div className="h-[240px] animate-pulse rounded-[22px] bg-white/60" />;

  if (!user) {
    return (
      <div className="card rounded-[22px] p-8 text-center">
        <p className="text-[18px]">You&apos;re not signed in.</p>
        <Link href="/signin" className="btn btn-dark mt-5 h-12">
          Sign in
        </Link>
      </div>
    );
  }

  return (
    <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_340px]">
      <div className="card rounded-[22px] p-7">
        <h2 className="text-[22px] font-semibold">Profile</h2>
        <dl className="mt-5 space-y-3 text-[16px]">
          <div className="flex justify-between gap-4 border-b border-line pb-3">
            <dt className="text-muted">Name</dt>
            <dd>{user.name}</dd>
          </div>
          <div className="flex justify-between gap-4 border-b border-line pb-3">
            <dt className="text-muted">Email</dt>
            <dd>{user.email}</dd>
          </div>
          <div className="flex justify-between gap-4">
            <dt className="text-muted">Mobile</dt>
            <dd className="font-mono">{user.phone}</dd>
          </div>
        </dl>
      </div>
      <div className="space-y-3">
        <Link href="/track" className="btn btn-dark h-12 w-full">
          Track an order
        </Link>
        <Link href="/repair/book" className="btn btn-outline h-12 w-full">
          Book a repair
        </Link>
        <button
          type="button"
          disabled={busy}
          className="btn btn-outline h-12 w-full"
          onClick={async () => {
            setBusy(true);
            setErr(null);
            try {
              await apiSend("POST", "/api/auth/logout");
              setUser(null);
              await loadSession(true);
              await refresh();
              router.push("/");
            } catch (e) {
              setErr(errorMessage(e));
            } finally {
              setBusy(false);
            }
          }}
        >
          {busy ? "Signing out…" : "Sign out"}
        </button>
        {err && (
          <p role="alert" className="text-[14px] text-[#b42318]">
            {err}
          </p>
        )}
      </div>
    </div>
  );
}
