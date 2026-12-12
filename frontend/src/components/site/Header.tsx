"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { CartIcon, CloseIcon, HeartIcon, Logo, MenuIcon, SearchIcon, UserIcon } from "@/components/icons";
import { useSession, useWishlist } from "@/components/providers";
import { cx } from "@/lib/format";
import { site } from "@/lib/site";

const NAV = [
  { href: "/shop", label: "Buy", match: ["/shop", "/products"] },
  { href: "/sell", label: "Sell", match: ["/sell"] },
  { href: "/repair", label: "Repair", match: ["/repair"] },
  { href: "/shop?category=parts", label: "Parts", match: [] },
  { href: "/about", label: "About", match: ["/about"] },
];

export function TopBar() {
  return (
    <div className="bg-ink text-white/85">
      <div className="container-page flex h-9 items-center justify-between gap-6 font-mono text-[12.5px]">
        <p className="truncate">Free doorstep pickup inside Kathmandu Valley · Paid via eSewa, Khalti or bank transfer</p>
        <p className="hidden shrink-0 lg:block">
          Repair lab open {site.hours} · {site.phone}
        </p>
      </div>
    </div>
  );
}

function SearchBox({ className = "" }: { className?: string }) {
  const router = useRouter();
  const ref = useRef<HTMLInputElement>(null);
  const [q, setQ] = useState("");

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const t = e.target as HTMLElement | null;
      const typing = t && (t.tagName === "INPUT" || t.tagName === "TEXTAREA" || t.tagName === "SELECT" || t.isContentEditable);
      if (e.key === "/" && !typing) {
        e.preventDefault();
        ref.current?.focus();
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <form
      role="search"
      className={cx("relative flex h-[42px] items-center rounded-full border border-line bg-white pl-11 pr-3", className)}
      onSubmit={(e) => {
        e.preventDefault();
        const term = q.trim().slice(0, 100);
        router.push(term ? `/shop?q=${encodeURIComponent(term)}` : "/shop");
      }}
    >
      <SearchIcon className="absolute left-4 text-muted" width={18} height={18} />
      <label htmlFor="site-search" className="sr-only">
        Search products and repairs
      </label>
      <input
        id="site-search"
        ref={ref}
        value={q}
        onChange={(e) => setQ(e.target.value)}
        maxLength={100}
        placeholder="Search iPhone 13, MacBook Air M2, screen repair..."
        className="h-full w-full bg-transparent text-[15px] text-ink placeholder:text-subtle focus:outline-none"
        autoComplete="off"
      />
      <kbd className="hidden rounded-md border border-line bg-bg px-1.5 font-mono text-[11px] text-muted sm:inline">/</kbd>
    </form>
  );
}

export function Header() {

  const { user, cartCount } = useSession();
  const { items: wish } = useWishlist();
  const [open, setOpen] = useState(false);


  return (
    <header className="sticky top-0 z-40 border-b border-line bg-bg/95 backdrop-blur supports-[backdrop-filter]:bg-bg/85">
      <div className="container-page flex h-[76px] items-center gap-5 xl:gap-9">
        <Link href="/" aria-label="Mobizilla home" className="shrink-0">
          <Logo />
        </Link>

        <nav aria-label="Main" className="hidden items-center gap-[26px] text-[16px] lg:flex">
          {NAV.map((n) => (
            <Link
              key={n.label}
              href={n.href}

              className="transition-colors hover:text-green-ink"
            >
              {n.label}
            </Link>
          ))}
          <Link href="/daino" className="font-semibold text-green-ink hover:text-green">
            dAIno
          </Link>
        </nav>

        <SearchBox className="ml-auto hidden w-full max-w-[478px] md:flex" />

        <div className="ml-auto flex items-center gap-1 md:ml-0 xl:gap-3">
          <Link href="/wishlist" className="relative grid size-11 place-items-center rounded-full hover:bg-white" aria-label={`Wishlist, ${wish.length} items`}>
            <HeartIcon />
            {wish.length > 0 && <Badge n={wish.length} />}
          </Link>
          <Link href="/cart" className="relative grid size-11 place-items-center rounded-full hover:bg-white" aria-label={`Cart, ${cartCount} items`}>
            <CartIcon />
            {cartCount > 0 && <Badge n={cartCount} />}
          </Link>
          <Link
            href={user ? "/account" : "/signin"}
            className="ml-1 hidden h-10 items-center gap-2 rounded-full bg-ink px-[18px] text-[15px] font-semibold text-white hover:bg-[#26302b] sm:inline-flex"
          >
            <UserIcon />
            <span className="max-w-[120px] truncate">{user ? user.name.split(" ")[0] : "Sign in"}</span>
          </Link>
          <button
            type="button"
            className="grid size-11 place-items-center rounded-full hover:bg-white lg:hidden"
            aria-expanded={open}
            aria-controls="mobile-menu"
            aria-label={open ? "Close menu" : "Open menu"}
            onClick={() => setOpen((o) => !o)}
          >
            {open ? <CloseIcon /> : <MenuIcon />}
          </button>
        </div>
      </div>

      {open && (
        <div id="mobile-menu" className="border-t border-line bg-bg lg:hidden">
          <div className="container-page flex flex-col gap-1 py-4">
            <SearchBox className="mb-3 md:hidden" />
            {[...NAV, { href: "/daino", label: "dAIno", match: [] }].map((n) => (
              <Link key={n.label} href={n.href} onClick={() => setOpen(false)} className="rounded-lg px-2 py-3 text-[17px] hover:bg-white">
                {n.label}
              </Link>
            ))}
            <Link href={user ? "/account" : "/signin"} onClick={() => setOpen(false)} className="btn btn-dark mt-2 sm:hidden">
              {user ? "My account" : "Sign in"}
            </Link>
          </div>
        </div>
      )}
    </header>
  );
}

function Badge({ n }: { n: number }) {
  return (
    <span className="absolute right-0.5 top-0.5 grid h-[17px] min-w-[17px] place-items-center rounded-full bg-green px-1 font-mono text-[10.5px] font-semibold text-white">
      {n > 99 ? "99+" : n}
    </span>
  );
}
