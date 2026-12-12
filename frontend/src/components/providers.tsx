"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { loadSession } from "@/lib/client";
import type { Product, SessionUser } from "@/lib/types";

interface SessionState {
  ready: boolean;
  user: SessionUser | null;
  cartCount: number;
  setCartCount: (n: number) => void;
  refresh: () => Promise<void>;
  setUser: (u: SessionUser | null) => void;
}

const SessionContext = createContext<SessionState | null>(null);

type WishItem = Pick<Product, "id" | "slug" | "title" | "priceNpr" | "mrpNpr" | "art" | "image" | "specs" | "badge">;
interface WishlistState {
  items: WishItem[];
  has: (id: string) => boolean;
  toggle: (p: WishItem) => void;
}
const WishlistContext = createContext<WishlistState | null>(null);
const WISH_KEY = "mz_wishlist_v1";
const WISH_EVENT = "mz-wishlist";
const EMPTY_WISH: WishItem[] = [];
let wishCache: { raw: string | null; items: WishItem[] } = { raw: null, items: EMPTY_WISH };

function readWish(): WishItem[] {
  let raw: string | null = null;
  try {
    raw = localStorage.getItem(WISH_KEY);
  } catch {
    return EMPTY_WISH;
  }
  if (raw === wishCache.raw) return wishCache.items;
  let items = EMPTY_WISH;
  try {
    const parsed = raw ? JSON.parse(raw) : [];
    if (Array.isArray(parsed)) {
      items = parsed
        .filter((x) => x && typeof x.id === "string" && typeof x.slug === "string" && typeof x.title === "string")
        .slice(0, 100);
    }
  } catch {
    /* corrupt storage: treat as empty */
  }
  wishCache = { raw, items };
  return items;
}

function writeWish(items: WishItem[]) {
  try {
    localStorage.setItem(WISH_KEY, JSON.stringify(items));
  } catch {
    /* storage full or disabled */
  }
  window.dispatchEvent(new Event(WISH_EVENT));
}

function subscribeWish(cb: () => void) {
  window.addEventListener("storage", cb);
  window.addEventListener(WISH_EVENT, cb);
  return () => {
    window.removeEventListener("storage", cb);
    window.removeEventListener(WISH_EVENT, cb);
  };
}

export function Providers({ children }: { children: React.ReactNode }) {
  const [ready, setReady] = useState(false);
  const [user, setUser] = useState<SessionUser | null>(null);
  const [cartCount, setCartCount] = useState(0);

  const refresh = useCallback(async () => {
    try {
      const s = await loadSession(true);
      setUser(s.user);
      setCartCount(s.cartCount);
    } catch {
      /* API offline: the UI still renders, actions show errors */
    } finally {
      setReady(true);
    }
  }, []);

  useEffect(() => {
    loadSession()
      .then((s) => {
        setUser(s.user);
        setCartCount(s.cartCount);
      })
      .catch(() => {})
      .finally(() => setReady(true));
  }, []);

  const session = useMemo(
    () => ({ ready, user, cartCount, setCartCount, refresh, setUser }),
    [ready, user, cartCount, refresh],
  );

  // Wishlist lives in localStorage (no account needed, nothing sensitive) and stays in sync across tabs.
  const wish = useSyncExternalStore(subscribeWish, readWish, () => EMPTY_WISH);
  const wishlist = useMemo<WishlistState>(
    () => ({
      items: wish,
      has: (id) => wish.some((w) => w.id === id),
      toggle: (p) => {
        const cur = readWish();
        writeWish(cur.some((w) => w.id === p.id) ? cur.filter((w) => w.id !== p.id) : [p, ...cur].slice(0, 100));
      },
    }),
    [wish],
  );

  return (
    <SessionContext.Provider value={session}>
      <WishlistContext.Provider value={wishlist}>{children}</WishlistContext.Provider>
    </SessionContext.Provider>
  );
}

export function useSession() {
  const ctx = useContext(SessionContext);
  if (!ctx) throw new Error("useSession outside Providers");
  return ctx;
}

export function useWishlist() {
  const ctx = useContext(WishlistContext);
  if (!ctx) throw new Error("useWishlist outside Providers");
  return ctx;
}
