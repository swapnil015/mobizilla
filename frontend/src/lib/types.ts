// Shapes returned by the Go API (see docs/API.md)

export type Category = "phones" | "laptops" | "audio" | "accessories" | "parts" | "tools";
export type BadgeTone = "green" | "amber" | "ink";

export interface DeviceArtSpec {
  kind: "phone" | "laptop" | "headphones" | "part";
  screen?: string;
  frame?: string;
  body?: string;
}

export interface Product {
  id: string;
  slug: string;
  title: string;
  category: Category;
  brand: string;
  badge: { label: string; tone: BadgeTone };
  specs: string[];
  highlight: string;
  priceNpr: number;
  mrpNpr: number | null;
  monthlyNpr: number | null;
  payOnDelivery: boolean;
  art: DeviceArtSpec;
  image?: string | null;
  inStock: boolean;
}

export interface ProductDetail extends Product {
  fullTitle: string;
  gradeLabel: string;
  rating: number;
  reviewCount: number;
  stock: number;
  colours: { name: string; hex: string }[];
  variants: { id: string; label: string; priceNpr: number }[];
  description: string[];
  specTable: { label: string; value: string }[];
  inTheBox: string[];
  warrantyMonths: number;
  images: string[];
}

export interface CategorySummary {
  slug: string;
  title: string;
  label: string;
}

export interface Faq {
  q: string;
  a: string;
}

export interface RepairService {
  slug: string;
  group: "screens" | "power" | "board" | "training";
  kicker: string;
  title: string;
  summary: string;
  duration: string;
  priceFromNpr: number | null;
  priceLabel: string | null;
  featured: boolean;
}

export interface RepairIssue {
  id: string;
  title: string;
  priceFromNpr: number | null;
  minutes: number | null;
  label: string | null;
}

export interface RepairCatalog {
  brands: string[];
  models: Record<string, string[]>;
  issues: RepairIssue[];
  timeSlots: string[];
  vatRate: number;
  warrantyDays: number;
}

export interface RepairQuote {
  lines: { id: string; title: string; priceNpr: number }[];
  partsLabourNpr: number;
  vatNpr: number;
  totalNpr: number;
  estimatedMinutes: number;
  estimatedLabel: string;
  warrantyDays: number;
  needsDiagnosis: boolean;
}

export type Platform = "ios" | "android";

export interface TradeInModel {
  id: string;
  name: string;
  storages: string[];
  platform: Platform;
}

export interface TradeInQuestion {
  id: string;
  group: string;
  label: string;
  hint?: string;
  /** Only for this platform; absent means every phone. */
  platform?: Platform;
  /** Any number of options (including none). */
  multi?: boolean;
  /** A multi question's "none of these" choice, e.g. "Everything works". */
  noneLabel?: string;
  options: { id: string; label: string }[];
}

export interface TradeInCatalog {
  brands: string[];
  models: Record<string, TradeInModel[]>;
  conditions: { id: string; label: string }[];
  questions: TradeInQuestion[];
  pricingVersion: string;
}

export interface TradeInLine {
  label: string;
  amountNpr: number;
}

export interface TradeInQuote {
  name: string;
  /** ok = online offer; manual = needs a hands-on quote; rejected = we can't buy it. */
  status: "ok" | "manual" | "rejected";
  reason?: string;
  minNpr: number;
  maxNpr: number;
  grade?: string;
  condition?: string;
  review: boolean;
  lines?: TradeInLine[];
  pricingVersion: string;
}

export interface TradeInEstimate {
  modelId: string;
  name: string;
  upToNpr: number;
  status: TradeInQuote["status"];
  reason?: string;
}

export interface SessionUser {
  id: string;
  name: string;
  email: string;
  phone: string;
}

export interface SessionInfo {
  csrfToken: string;
  user: SessionUser | null;
  cartCount: number;
}

export interface CartItem {
  id: string;
  product: Product;
  variantId: string | null;
  variantLabel: string | null;
  unitPriceNpr: number;
  qty: number;
  lineNpr: number;
}

export interface Cart {
  items: CartItem[];
  subtotalNpr: number;
  count: number;
}

export interface ApiErrorBody {
  error: { code: string; message: string; fields?: Record<string, string> };
}
