"use client";

// Browser-side API client. Same-origin only; cookies are HttpOnly and never touched here.
// Every state-changing request carries the CSRF token issued by GET /api/session.

import type { ApiErrorBody, SessionInfo } from "./types";

let csrfToken: string | null = null;
let sessionPromise: Promise<SessionInfo> | null = null;

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

async function parse<T>(res: Response): Promise<T> {
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  let body: unknown = null;
  try {
    body = text ? JSON.parse(text) : null;
  } catch {
    /* non-JSON */
  }
  if (!res.ok) {
    const err = (body as ApiErrorBody | null)?.error;
    const fallback =
      res.status === 429
        ? "Too many attempts. Please wait a moment and try again."
        : res.status >= 500
          ? "Something went wrong on our side. Please try again."
          : "That didn't work. Please check and try again.";
    throw new ApiError(res.status, err?.code ?? "error", err?.message ?? fallback, err?.fields ?? {});
  }
  return body as T;
}

export function loadSession(force = false): Promise<SessionInfo> {
  if (!sessionPromise || force) {
    sessionPromise = fetch("/api/session", { credentials: "same-origin", cache: "no-store" })
      .then((r) => parse<SessionInfo>(r))
      .then((s) => {
        csrfToken = s.csrfToken;
        return s;
      })
      .catch((e) => {
        sessionPromise = null;
        throw e;
      });
  }
  return sessionPromise;
}

export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(path, { credentials: "same-origin", cache: "no-store" });
  return parse<T>(res);
}

export async function apiSend<T>(
  method: "POST" | "PATCH" | "DELETE",
  path: string,
  body?: unknown,
  retried = false,
): Promise<T> {
  if (!csrfToken) await loadSession();
  const res = await fetch(path, {
    method,
    credentials: "same-origin",
    cache: "no-store",
    headers: {
      "content-type": "application/json",
      "x-csrf-token": csrfToken ?? "",
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  // Session may have expired or rotated: refresh the token once and retry.
  if (res.status === 403 && !retried) {
    await loadSession(true);
    return apiSend<T>(method, path, body, true);
  }
  return parse<T>(res);
}

export function fieldError(e: unknown, field: string): string | undefined {
  return e instanceof ApiError ? e.fields[field] : undefined;
}

export function errorMessage(e: unknown): string {
  if (e instanceof ApiError) return e.message;
  return "Can't reach Mobizilla right now. Check your connection and try again.";
}
