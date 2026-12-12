import type { DeviceArtSpec } from "@/lib/types";

/** Flat device illustrations used on product cards (as in the designs). */
export function DeviceArt({ art, className = "" }: { art: DeviceArtSpec; className?: string }) {
  const screen = art.screen ?? "#3e7f5e";
  switch (art.kind) {
    case "phone": {
      const frame = art.frame ?? "#1c2420";
      return (
        <svg viewBox="0 0 120 200" className={className} aria-hidden>
          <rect x="12" y="6" width="96" height="188" rx="18" fill={frame} />
          <rect x="18" y="12" width="84" height="176" rx="13" fill={screen} />
          <rect x="47" y="20" width="26" height="7" rx="3.5" fill={frame} />
          <rect x="34" y="156" width="40" height="6" rx="3" fill="#ffffff" opacity=".45" />
          <rect x="34" y="168" width="24" height="6" rx="3" fill="#ffffff" opacity=".3" />
        </svg>
      );
    }
    case "laptop": {
      // A near-white base would vanish on the cream card, so light bodies render as aluminium grey.
      const body = luminance(art.body ?? "#2a302c") > 200 ? "#bfc3bf" : (art.body ?? "#2a302c");
      return (
        <svg viewBox="0 0 240 140" className={className} aria-hidden>
          <rect x="34" y="8" width="172" height="112" rx="8" fill="#1c2420" />
          <rect x="41" y="15" width="158" height="98" rx="3" fill={screen} />
          <path d={`M6 122h228v4a6 6 0 0 1-6 6H12a6 6 0 0 1-6-6v-4Z`} fill={body} />
        </svg>
      );
    }
    case "headphones": {
      const c = art.body ?? art.screen ?? "#2a302c";
      return (
        <svg viewBox="0 0 160 160" className={className} aria-hidden>
          <path d="M28 96V78a52 52 0 0 1 104 0v18" fill="none" stroke={c} strokeWidth="13" strokeLinecap="round" />
          <rect x="16" y="84" width="34" height="62" rx="15" fill={c} />
          <rect x="110" y="84" width="34" height="62" rx="15" fill={c} />
        </svg>
      );
    }
    default: {
      // Spare part / accessory "module" card
      const body = art.body ?? art.screen ?? "#ecebe6";
      const line = partLineColour(body);
      return (
        <svg viewBox="0 0 170 120" className={className} aria-hidden>
          <defs>
            <filter id="pshadow" x="-20%" y="-20%" width="140%" height="150%">
              <feDropShadow dx="0" dy="6" stdDeviation="6" floodColor="#000" floodOpacity=".12" />
            </filter>
          </defs>
          <rect x="10" y="8" width="150" height="104" rx="9" fill={body} filter="url(#pshadow)" />
          <rect x="28" y="26" width="40" height="40" rx="4" fill="#0e1512" />
          <rect x="80" y="30" width="62" height="6" rx="3" fill={line} />
          <rect x="80" y="46" width="42" height="6" rx="3" fill={line} />
          <rect x="28" y="80" width="114" height="16" rx="2" fill="none" stroke={line} strokeWidth="1.6" strokeDasharray="4 3" />
        </svg>
      );
    }
  }
}

/** Line colour for the part illustration, matching the designs: green on light/dark, ink on amber, white on blue. */
function rgb(hex: string): [number, number, number] | null {
  const m = /^#?([0-9a-f]{6})$/i.exec(hex);
  if (!m) return null;
  const n = parseInt(m[1], 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function luminance(hex: string): number {
  const c = rgb(hex);
  return c ? 0.299 * c[0] + 0.587 * c[1] + 0.114 * c[2] : 0;
}

function partLineColour(hex: string): string {
  const c = rgb(hex);
  if (!c) return "#0a7a45";
  const [r, g, b] = c;
  const lum = luminance(hex);
  if (lum > 190) return "#0a7a45";
  if (lum < 70) return "#3e9e6a";
  if (r > g && g > b) return "#0e1512";
  return "#ffffff";
}
