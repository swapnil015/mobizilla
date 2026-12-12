// Business details. The designs use [PLACEHOLDERS]: fill these in once and every page updates.
export const site = {
  name: "Mobizilla",
  phone: "[PHONE NUMBER]",
  email: "[EMAIL ADDRESS]",
  address: "[SHOP ADDRESS], Kathmandu",
  // International format without "+", used for https://wa.me/<number>
  whatsapp: "",
  hours: "Sun-Fri, 10:00-19:00",
  courseFee: "[COURSE FEE]",
  copyrightYear: 2026,
  team: [
    { name: "[NAME]", role: "Chief Creative Officer", photo: null as string | null },
    { name: "[NAME]", role: "Head technician", photo: null as string | null },
    { name: "[NAME]", role: "Trade-in & pricing", photo: null as string | null },
    { name: "[NAME]", role: "Customer care", photo: null as string | null },
  ],
};

export function whatsappHref(text?: string): string {
  if (!site.whatsapp) return "/daino";
  const q = text ? `?text=${encodeURIComponent(text)}` : "";
  return `https://wa.me/${site.whatsapp}${q}`;
}
