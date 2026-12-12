"use client";

import { useSyncExternalStore } from "react";

// Client-side checks are for convenience only; the Go API validates everything again.
export const PHONE_RE = /^9[678]\d{8}$/;
export const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

/** Today's date as YYYY-MM-DD in Nepal time (UTC+5:45). */
export function todayIso(offsetDays = 0): string {
  const now = Date.now() + (5 * 60 + 45) * 60_000 + offsetDays * 86_400_000;
  return new Date(now).toISOString().slice(0, 10);
}

const noopSubscribe = () => () => {};

/** Date bounds for booking inputs. Empty while prerendering so the HTML stays deterministic. */
export function useDateBounds(days = 30) {
  const min = useSyncExternalStore(noopSubscribe, () => todayIso(), () => undefined);
  const max = useSyncExternalStore(noopSubscribe, () => todayIso(days), () => undefined);
  return { min, max };
}

export function isSaturday(iso: string): boolean {
  return new Date(`${iso}T00:00:00Z`).getUTCDay() === 6;
}
