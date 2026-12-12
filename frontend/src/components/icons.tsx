import type { SVGProps } from "react";

type P = SVGProps<SVGSVGElement>;
const base = { fill: "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round", strokeLinejoin: "round" } as const;

export const SearchIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={20} height={20} aria-hidden {...base} {...p}>
    <circle cx="11" cy="11" r="7" />
    <path d="m20 20-3.5-3.5" />
  </svg>
);
export const HeartIcon = ({ filled, ...p }: P & { filled?: boolean }) => (
  <svg viewBox="0 0 24 24" width={20} height={20} aria-hidden {...base} fill={filled ? "currentColor" : "none"} {...p}>
    <path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10Z" />
  </svg>
);
export const CartIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={22} height={22} aria-hidden {...base} {...p}>
    <path d="M3 4h2l2.2 10.2a1.5 1.5 0 0 0 1.5 1.2h8.6a1.5 1.5 0 0 0 1.5-1.1L21 8H6.2" />
    <circle cx="9.5" cy="19.5" r="1.3" />
    <circle cx="17" cy="19.5" r="1.3" />
  </svg>
);
export const UserIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={18} height={18} aria-hidden {...base} {...p}>
    <circle cx="12" cy="8" r="4" />
    <path d="M4 20c1.5-3.5 4.5-5 8-5s6.5 1.5 8 5" />
  </svg>
);
export const ArrowRight = (p: P) => (
  <svg viewBox="0 0 24 24" width={18} height={18} aria-hidden {...base} {...p}>
    <path d="M5 12h14M13 6l6 6-6 6" />
  </svg>
);
export const PlusIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={20} height={20} aria-hidden {...base} {...p}>
    <path d="M12 5v14M5 12h14" />
  </svg>
);
export const MinusIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={20} height={20} aria-hidden {...base} {...p}>
    <path d="M5 12h14" />
  </svg>
);
export const SendIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={18} height={18} aria-hidden {...base} {...p}>
    <path d="M20 4 9.5 14.5M20 4l-6.5 16-4-6.5L3 9.5 20 4Z" />
  </svg>
);
export const CheckIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={16} height={16} aria-hidden {...base} strokeWidth={2.6} {...p}>
    <path d="m5 12.5 4.5 4.5L19 7.5" />
  </svg>
);
export const MenuIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={22} height={22} aria-hidden {...base} {...p}>
    <path d="M4 7h16M4 12h16M4 17h16" />
  </svg>
);
export const CloseIcon = (p: P) => (
  <svg viewBox="0 0 24 24" width={22} height={22} aria-hidden {...base} {...p}>
    <path d="M6 6l12 12M18 6 6 18" />
  </svg>
);
export const StarIcon = ({ filled, ...p }: P & { filled?: boolean }) => (
  <svg viewBox="0 0 24 24" width={14} height={14} aria-hidden fill={filled ? "currentColor" : "none"} stroke="currentColor" strokeWidth={1.6} {...p}>
    <path d="m12 3.5 2.6 5.4 5.9.8-4.3 4.1 1 5.8L12 16.9l-5.2 2.7 1-5.8-4.3-4.1 5.9-.8L12 3.5Z" />
  </svg>
);

export function Logo({ dark = false, className = "" }: { dark?: boolean; className?: string }) {
  return (
    <span className={`inline-flex items-center gap-2.5 ${className}`}>
      <svg viewBox="0 0 40 26" width={36} height={24} aria-hidden>
        <path
          d="M3.5 22.5 12 5l8 12 8-12 8.5 17.5"
          fill="none"
          stroke={dark ? "#7fe0a8" : "#00a35c"}
          strokeWidth={4.2}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <circle cx="20" cy="22.6" r="2.7" fill={dark ? "#ffffff" : "#0b3346"} />
      </svg>
      <span className={`font-display text-[23px] font-extrabold tracking-[-0.04em] ${dark ? "text-white" : "text-ink"}`}>
        mobizilla
      </span>
    </span>
  );
}
