import { NextResponse, type NextRequest } from "next/server";

// When the API runs on another host (the frontend on Vercel, the Go API on Render), every /api request
// reaches the API from this server, not from the visitor. PROXY_SECRET (shared with the API) lets the API
// trust the visitor's address that we pass along, so rate limits apply per visitor, not to the whole site.
// Locally PROXY_SECRET is unset and the API sees the browser's own address through the rewrite.
const SECRET = process.env.PROXY_SECRET ?? "";

function visitorIp(request: NextRequest): string {
  // On Vercel both headers are set by Vercel's edge and cannot be spoofed by the browser.
  const real = request.headers.get("x-real-ip")?.trim();
  if (real) return real;
  return request.headers.get("x-forwarded-for")?.split(",")[0]?.trim() ?? "";
}

export function proxy(request: NextRequest) {
  const headers = new Headers(request.headers);
  // Never let a browser supply these itself.
  headers.delete("x-mobizilla-proxy");
  headers.delete("x-mobizilla-client-ip");
  if (SECRET) {
    headers.set("x-mobizilla-proxy", SECRET);
    const ip = visitorIp(request);
    if (ip) headers.set("x-mobizilla-client-ip", ip);
  }
  // The /api rewrite in next.config.ts forwards these request headers to the API.
  return NextResponse.next({ request: { headers } });
}

export const config = {
  matcher: "/api/:path*",
};
