# Android phone depreciation curves by brand and tier: Nepal primary, India and global calibration

Research date: 11 Dec 2026. Currency: NPR (Nepal), INR (India; NPR = INR × 1.6 fixed peg), GBP/USD (global).

**Labels used throughout**
- **[NEPAL-RETAIL-ASK]**: a shop or classified asking price for a used phone (not a transaction).
- **[NEPAL-NEW]**: an official or authorized new price in Nepal.
- **[INDIA-BUYBACK-MAX]**: Cashify "Get Upto" maximum instant-buyback quote for a flawless unit. This is a buy price paid to the seller, not a retail price.
- **[GLOBAL-TRADEIN]**: UK (Compare and Recycle) or US (SellCell) trade-in/buyback offers.

**Method for the India table.** Cashify "Get Upto" values were scraped on 11 Dec 2026 from each model's sell page (URL pattern `https://www.cashify.in/sell-old-mobile-phone/used-<slug>`; the slug for each row is given). They were divided by the India launch price. Launch prices were collected by a helper search pass, mostly from Samsung/Google India newsrooms and Indian tech press; the URL for each is given.

The Nepal ratios were computed by me from Sabko Phone and Nayapurano listings (product pages and JSON scraped 11 Dec 2026, each with a WordPress/Shopify publish date) and Gadgetbyte official Nepal prices.

This file extends `research_notes/Nepal used phone buyback pricing/` and does not repeat it. Those notes already hold the Cashify brand bands, the Swappa 47–66% figure, the Gadgetbyte "30–50% less" rule, Samsung exchange bonuses, and the buyback ≈ 85–88% of classified asking ratio.

---

## Q1. What % of launch price does each brand/tier keep at each age? (formula-ready curves)

### Takeaway
Three independent datasets agree on the shape of the curve: a steep drop in the first 3–6 months, a flatter middle, then a steady 8–12 points a year after year 2. They disagree a lot on the level.
- **Global trade-in (UK/US):** Samsung S flagships keep only ~37–46% at 12 months and ~27–33% at 24 months. Pixels keep ~32–41% at 12 months and ~26% at 24 months. Foldables keep ~30–35% at 12 months and ~22% at 24 months.
- **India Cashify max buyback (Dec 2026 snapshot):** S/Ultra keep ~50% at about 22 months and 37–48% at about 35 months. Budget and mid Chinese brands score surprisingly high (Redmi Note 55–63% at 24–35 months; Vivo V 54–60%). This contradicts Cashify's own published "Xiaomi/Realme keep 15–30% after 2 years". It probably reflects "up-to" best-case quotes plus 2026 memory-shortage price inflation.
- **Nepal shop retail asking:** the highest of the three. S Ultra is at ~71% of Nepal launch price at 16–19 months and ~55% at 33–35 months. A5x and Redmi Note Pro are at ~75–84% at 17–31 months. Foldables are at ~51–60% at 15–28 months.

A Nepal formula should use the "recommended Nepal curve" table at the end of this section. Apply a buyback factor (≈0.70–0.80 × retail) on top of it.

### Cited Findings

#### A. GLOBAL trade-in/buyback benchmarks [GLOBAL-TRADEIN]
| Brand / tier | Age | % value LOST | → % RETAINED | Source (date) |
|---|---|---|---|---|
| Galaxy S (S22) | 5 mo | 51.9% | 48% | [SellCell, 4 Aug 2025](https://sellcell.com/blog/samsung-ai-phones-close-resale-gap-iphone-2026/) (US, 40+ buyback vendors, mint, vs MSRP) |
| Galaxy S25 | 5 mo | 46.6% | 53% | same |
| Galaxy S24 / S23 (back-calculated) | 5 mo | 47.3% / 50.0% | 53% / 50% | same |
| Galaxy S22 / S23 / S24 | 9 mo | 58.2% / 53.4% / 50.7% | 42% / 47% / 49% | same |
| Galaxy S (avg) | 6 mo | 48.3% | 52% | [SellCell foldables report, 30 Oct 2025](https://www.sellcell.com/blog/foldable-phone-depreciation-vs-standard-phones/) |
| Galaxy S (avg) | 12 mo | 54.4% | 46% | same |
| Samsung Z Fold/Flip (avg) | 6 mo | 63.7% | 36% | same |
| Samsung Z Fold/Flip (avg) | 12 mo | 65.8% | 34% | same |
| Pixel Pro / Pixel Fold | 6 mo | 56.1% / 58.1% | 44% / 42% | same |
| OnePlus 11 / OnePlus Open | 6 mo | 51.0% / 55.2% | 49% / 45% | same |
| All standard flagships / all foldables | 18 mo | 60.7% / 71.1% | 39% / 29% | same |
| Pixel 9 series / Galaxy S25 series | 12 mo | — | 40.8% / 39.5% retained | SellCell 12-month comparison via [search summary](https://www.sellcell.com/blog/foldable-phone-depreciation-vs-standard-phones/) (not verified on page) |
| Samsung (all) / Samsung non-folding | 12 mo | 63.4% / 60.1% | 37% / 40% | [Compare and Recycle annual report, updated 12 Nov 2026](https://www.compareandrecycle.co.uk/blog/annual-phone-depreciation-report) (UK, "Good" condition trade-in, vs UK RRP, 174 models from 2021–25) |
| Google (all) / non-folding | 12 mo | 64.1% / 62.2% | 36% / 38% | same |
| Galaxy S25 range / S25 Edge | 12 mo | 61% / 71% | 39% / 29% | same |
| Galaxy Z Fold7 / Z Flip7 | 12 mo | 64.7% / 60.8% | 35% / 39% | same |
| Fold5 / Flip5 (256GB) | 12 mo | 74.3% / 75.3% | 26% / 25% | same |
| All foldables (32 models) | 12 mo / 24 mo | 69.9% / 78% | 30% / 22% | same |
| Samsung / Google | 24 mo | 72.9% / 74% | 27% / 26% | same |
| Galaxy S24 range / Pixel 9 range | 24 mo | 67.5% / 70.6% | 32.5% / 29% | same |
| Year-2 loss (vs 12-mo value): Samsung / Google | 12→24 mo | 25.2% / 28.1% | — | same |
| Galaxy S series by generation | 12 mo | S22 60%, S23 59%, S24 58%, S25 63% | 40/41/42/37% | [Compare and Recycle Galaxy S report, updated 17 Mar 2026](https://www.compareandrecycle.co.uk/blog/galaxy-s-lineup-depreciation) |
| S24 Ultra 256 / S25 Ultra | 12 mo | 54% / 58% | 46% / 42% | same |
| S25 128GB / S25 512GB / S23 Ultra 1TB | 12 mo | 65% / 68% / 63% | 35% / 32% / 37% | same |
| Pixel 7 gen / Pixel 8 gen / Pixel 10 gen | 12 mo | 58% / 67.7% / 65.4% | 42% / 32% / 35% | [Compare and Recycle Pixel report, updated 27 Aug 2026](https://www.compareandrecycle.co.uk/blog/google-pixel-depreciation-report) |
| Pixel 8a / 9a (128GB) | 12 mo | 65.3% / 68.3% | 35% / 32% | same |
| Pixel 9 Pro Fold 256 | 12 mo | 76.75% | 23% | same |
| Pixel 6 128GB | ~5 yrs | "close to 90%" | ~10% | same |
| Average Android (2019–20 data, dated) | 12 / 24 / 48 mo | 33.6% / 61.5% / 81.1% | 66% / 38.5% / 19% | [BankMyCell](https://www.bankmycell.com/blog/cell-phone-depreciation-report-2019-2020/) (via search summary) |
| Budget Android (2019–20) | 12 mo | 48.65% | 51% | same |

- US used retail, Pixel 8 Pro. Swappa average sale prices (Aug 2026): $324 for 128GB, $373 for 256GB, $448 for 512GB. Trade-in for an unlocked 128GB unit was about $151–154. — [Swappa ES price page](https://swappa.com/es/precios/google-pixel-8-pro), [Swappa guide](https://swappa.com/guide/google-pixel-8-pro/prices) (via search summary; Swappa blocks direct fetch)
- Conflict. The 12-month retention for Galaxy S is 46% per SellCell (US, mint, best of 40+ vendors) but 37–42% per Compare and Recycle (UK, "Good", average offers). That 5–9 point gap is methodology: best price versus average price, and mint versus good condition.

#### B. INDIA buyback snapshot [INDIA-BUYBACK-MAX], Cashify "Get Upto", scraped 11 Dec 2026
Retained % = Cashify max ÷ India launch price. Age = months from India launch to Dec 2026.

| Model (Cashify slug) | Variant | India launch INR (month) | Age mo | Cashify max INR | Retained |
|---|---|---|---|---|---|
| Galaxy S23 (samsung-galaxy-s23-5g) | 8/128 | 74,999 (Feb 23) [src](https://news.samsung.com/in/samsung-launches-galaxy-s23-series-in-india-pre-book-now-for-exciting-offers) | 46 | 22,970 | 31% |
| Galaxy S23+ (…-s23-plus-5g) | 8/256 | 94,999 (Feb 23) same src | 46 | 23,800 | 25% |
| Galaxy S23 Ultra (…-s23-ultra-5g) | 12/256 | 124,999 (Feb 23) same src | 46 | 32,300 | 26% |
| Galaxy S23 FE (…-s23-fe-5g) | 8/128 | 59,999 (Oct 23) [src](https://news.samsung.com/in/samsung-launches-galaxy-s23-fe-in-india-starting-at-inr-49999) | 38 | 17,290 | 29% |
| Galaxy S24 (…-s24-5g) | 8/256 | 79,999 (Jan 24) [src](https://news.samsung.com/in/samsung-ushers-in-mobile-ai-era-launches-galaxy-s24-series-in-india-pre-book-now-for-exciting-offers) | 35 | 33,430 | 42% |
| Galaxy S24+ (…-s24-plus-5g) | 12/256 | 99,999 (Jan 24) same src | 35 | 37,430 | 37% |
| Galaxy S24 Ultra (…-s24-ultra) | 12/256 | 129,999 (Jan 24) same src | 35 | 61,820 | 48% |
| Galaxy S24 FE (…-s24-fe) | 8/128 | 59,999 (Oct 24) [src](https://news.samsung.com/in/samsung-launches-galaxy-s24-fe-in-india-makes-full-galaxy-ai-capabilities-available-for-more-users-pre-book-now-for-exciting-offer) | 26 | 23,310 | 39% |
| Galaxy S25 (…-s25) | 12/256 | 80,999 (Feb 25) [src](https://news.samsung.com/in/samsung-india-launches-galaxy-s25-series-your-true-ai-companion-pre-order-now-for-exciting-offers) | 22 | 41,110 | 51% |
| Galaxy S25+ | 12/256 | 99,999 (Feb 25) same src | 22 | 46,550 | 47% |
| Galaxy S25 Ultra | 12/256 | 129,999 (Feb 25) same src | 22 | 65,600 | 50% |
| Galaxy S25 Edge | 12/256 | 109,999 (May 25) [src](https://news.samsung.com/in/samsung-announces-pre-orders-for-galaxy-s25-edge-in-india-price-starts-inr-109990) | 19 | 40,200 | 37% |
| Galaxy S25 FE | 8/128 | 59,999 (Sep 25) [src](https://news.samsung.com/in/samsung-launches-galaxy-s25-fe-with-special-storage-upgrade-offer-in-india) | 15 | 30,540 | 51% |
| Galaxy S26 | 12/256 | 87,999 (Feb/Mar 26) [src](https://news.samsung.com/in/samsung-india-launches-its-most-advanced-ai-phone-the-galaxy-s26-series-pre-order-now-for-exciting-offers) | 9 | 49,590 | 56% |
| Galaxy S26 Ultra | 12/256 | 139,999 (Feb/Mar 26) same src | 9 | 79,040 | 56% |
| Z Fold5 (…-z-fold-5) | 12/256 | 154,999 (Aug 23) [src](https://www.91mobiles.com/hub/?p=537684) | 40 | 46,170 | 30% |
| Z Flip5 (…-z-flip-5) | 8/256 | 99,999 (Aug 23) same src | 40 | 24,610 | 25% |
| Z Fold6 (…-z-fold-6-5g) | 12/256 | 164,999 (Jul 24) [src](https://news.samsung.com/in/samsung-unveils-next-chapter-of-galaxy-ai-with-the-launch-of-galaxy-z-fold6-z-flip6-in-india-pre-orders-also-open-for-galaxy-watch-ultra-buds3-pro) | 29 | 61,100 | 37% |
| Z Flip6 (…-z-flip-6-5g) | 12/256 | 109,999 (Jul 24) same src | 29 | 36,100 | 33% |
| Z Fold7 | 12/256 | 174,999 (Jul 25) [src](https://www.digit.in/news/mobile-phones/samsung-galaxy-z-fold-7-z-flip-7-and-z-flip-7-fe-india-price-offers-availability-colours-and-more.html) | 17 | 85,980 | 49% |
| Z Flip7 / Flip7 FE | 12/256 / 8/128 | 109,999 / 89,999 (Jul 25) same src | 17 | 49,400 / 45,700 | 45% / 51% |
| Galaxy A15 5G | 8/128 | 19,499 (Dec 23–Jan 24) [src](https://news.samsung.com/in/samsung-galaxy-a25-5g-galaxy-a15-5g-with-awesome-camera-and-new-editing-features-launched-in-india) | 35 | 9,980 | 51% |
| Galaxy A25 5G | 8/128 | 26,999 (Dec 23) same src | 36 | 10,690 | 40% |
| Galaxy A35 / A55 | 8/128 | 30,999 / 39,999 (Mar 24) [src](https://business-standard.com/technology/gadgets/samsung-launches-galaxy-a55-a35-smartphones-in-india-at-rs-30-999-onwards-124031400377_1.html) | 33 | 13,030 / 15,990 | 42% / 40% |
| Galaxy A16 5G | 8/128 | 18,999 (Oct 24) [src](https://www.smartprix.com/bytes/samsung-galaxy-a16-5g-launched-in-india-for-rs-18999/) | 26 | 10,940 | 58% |
| Galaxy A26 5G | 8/128 | 24,999 (Mar 25) [src](https://www.digit.in/news/mobile-phones/samsung-galaxy-a26-5g-launched-in-india-with-exynos-1380-chipset-check-price-specifications.html) | 21 | 12,110 | 48% |
| Galaxy A36 / A56 | 8/128 | 32,999 / 41,999 (Mar 25) [src](https://m.gsmarena.com/samsung_galaxy_a36_and_galaxy_a56_launch_in_india_with_free_storage_upgrade-news-66795.php) | 21 | 17,290 / 21,380 | 52% / 51% |
| Galaxy A17 5G | 8/128 | 20,499 (Aug 25) [src](https://www.smartprix.com/bytes/samsung-galaxy-a17-5g-with-6-years-of-os-upgrades-launched-in-india-for-₹18999/) | 16 | 12,470 | 61% |
| Pixel 8 / 8 Pro | 8/128 / 12/128 | 75,999 / 106,999 (Oct 23) [src](https://www.fonearena.com/blog/407157/google-pixel-8-pixel-price-india-specifications-pixel-8-pro.html) | 38 | 24,190 / 30,190 | 32% / 28% |
| Pixel 8a | 8/128 | 52,999 (May 24) [src](https://business-standard.com/technology/tech-news/google-announces-price-cut-for-older-models-following-pixel-9-series-launch-124081500244_1.html) | 31 | 22,810 | 43% |
| Pixel 9 / 9 Pro / 9 Pro XL | 12/256, 16/256 | 79,999 / 109,999 / 124,999 (Aug 24) [src](https://blog.google/intl/en-in/products/hardware/introducing-our-latest-pixel-family-and-strengthening-our-foundation-in-india/) | 28 | 38,400 / 50,690 / 49,610 | 48% / 46% / 40% |
| Pixel 9a | 8/256 | 49,999 (Apr 25) [src](https://blog.google/intl/en-in/products/hardware/pixel-9a-is-available-now/) | 20 | 29,090 | 58% |
| Pixel 10 / 10 Pro / 10 Pro XL | 12/256, 16/256 | 79,999 / 109,999 / 124,999 (Aug 25) [src](https://www.croma.com/unboxed/google-pixel-10-price-in-india) | 16 | 47,500 / 64,600 / 70,200 | 59% / 59% / 56% |
| Pixel 10a | 8/256 | 49,999 (Mar 26) [src](https://blog.google/intl/en-in/products/hardware/pixel-10a-everything-you-need-at-a-price-youll-love/) | 9 | 36,000 | 72% |
| Redmi Note 13 5G / 13 Pro / 13 Pro+ | 6/128, 8/128, 8/256 | 17,999 / 25,999 / 31,999 list (Jan 24) [src](https://www.croma.com/unboxed/redmi-note-13-5g-series-launched-in-india) | 35 | 9,860 / 13,370 / 16,790 | 55% / 51% / 52% |
| Redmi Note 14 5G | 6/128 | 18,999 (Dec 24) [src](https://www.digit.in/news/mobile-phones/redmi-note-14-series-launched-in-india-price-specifications-and-more.html) | 24 | 10,990 | 58% |
| Redmi Note 14 Pro / Pro+ | 8/128 | 24,999 / 30,999 (Dec 24) [src](https://www.fonearena.com/blog/441783/redmi-note-14-pro-price-india-specifications-note-14-pro-plus.html/amp) | 24 | 15,680 / 18,430 | 63% / 59% |
| Redmi Note 15 5G | 8/128 | 22,999 (Jan 26) [src](https://www.businesstoday.in/technology/news/story/redmi-note-15-5g-launched-in-india-at-rs-22999-check-specs-and-features-509647-2026-01-06) | 11 | 15,840 | 69% |
| Redmi Note 15 Pro / Pro+ | 8/128, 8/256 | 29,999 / 37,999 (Jan 26) [src](https://www.businesstoday.in/technology/news/story/redmi-note-15-pro-note-15-pro-launched-in-india-price-starts-at-rs-29999-513406-2026-01-29) | 11 | 20,900 / 24,460 | 70% / 64% |
| Xiaomi 17 | 12/256 | 89,999 (Mar 26) [src](https://www.91mobiles.com/hub/xiaomi-17-series-launched-india-price-specifications-release-date/) | 9 | 47,500 | 53% |
| Poco F6 | 8/256 | 29,999 (May 24) [src](https://www.digit.in/news/mobile-phones/poco-f6-at-25999-launched-in-india-with-1-5k-amoled-display-snapdragon-8s-gen-3-and-more.html) | 31 | 13,350 | 45% |
| Poco X7 Pro | 8/256 | 27,999 (Jan 25) [src](https://www.digit.in/news/mobile-phones/poco-x7-and-poco-x7-pro-launched-in-india-price-specifications-availability.html) | 23 | 13,680 | 49% |
| Poco F7 | 12/256 | 31,999 (Jun 25) [src](https://m.gsmarena.com/poco_f7_is_official_sd_8s_gen_4_6500mah_battery_90w_charging-amp-68377.php) | 17 | 19,480 | 61% |
| OnePlus 11 | 8/128 | 56,999 (Feb 23) [src](https://www.fonearena.com/blog/384761/oneplus-11-price-india-specifications.html) | 46 | 21,680 | 38% |
| OnePlus 12 / 12R | 12/256 / 8/128 | 64,999 / 39,999 (Jan 24) [src](https://www.businesstoday.in/technology/story/oneplus-12r-launched-in-india-top-specs-price-in-india-key-features-and-all-you-need-to-know-414622-2024-01-23) | 35 | 32,070 / 24,080 | 49% / 60% |
| OnePlus 13 | 12/256 | 69,999 (Jan 25) [src](https://www.91mobiles.com/hub/oneplus-15-launched-india-snapdragon-8-elite-gen-5-165fps-gaming-7300mah-battery/) | 23 | 39,810 | 57% |
| OnePlus 13R | 12/256 | 42,999 (Jan 25) [src](https://www.digit.in/news/mobile-phones/oneplus-13-and-oneplus-13r-launched-in-india-check-price-specifications-features-here.html) | 23 | 30,400 | 71% |
| OnePlus 13s | 12/256 | 54,999 (Jun 25) [src](https://www.gsmarena.com/oneplus_13s_india_price_sale_date-news-68220.php) | 18 | 35,440 | 64% |
| OnePlus 15 | 12/256 | 72,999 (Nov 25) [src](https://www.business-standard.com/technology/tech-news/oneplus-15-launched-in-india-snapdragon-8-elite-gen-5-7300mah-battery-165hz-display-specification-pricing-125111301967_1.html) | 13 | 54,820 | 75% |
| Vivo V29 | 8/128 | 32,999 (Oct 23) [src](https://www.businessinsider.in/tech/mobile/news/vivo-launches-v29-and-v29-pro-5g-new-mobile-phone-in-india/articleshow/104155310.cms) | 38 | 16,170 | 49% |
| Vivo V30 | 8/128 | 33,999 (Mar 24) [src](https://www.gsmarena.com/vivo_v30_v30_pro_india_price_sale_date-news-62034.php) | 33 | 18,340 | 54% |
| Vivo V40 | 8/128 | 34,999 (Aug 24) [src](https://businessworld.in/article/vivo-launches-v40-series-in-india-starting-at-rs-34999-528753) | 28 | 19,360 | 55% |
| Vivo V50 | 8/128 | 34,999 (Feb 25) [src](https://gadgets.beebom.com/compare/oneplus-11-5g-vs-vivo-v50) (weak source) | 22 | 20,240 | 58% |
| Vivo V60 | 8/128 | 36,999 (Aug 25) [src](https://www.smartprix.com/bytes/vivo-v60-launched-in-india-starting-at-36999-snapdragon-7-gen-4-and-3x-periscope-with-zeiss/) | 16 | 22,140 | 60% |
| Vivo Y28 5G | 4/128 | 13,999 (~Jan 24) [src](https://croma.com/unboxed/vivo-y28-5g-smartphone-launched-in-india-price-specifications) | ~35 | 8,820 | 63% |
| Vivo Y200 5G | 8/128 | 21,999 (~Oct 23; month unconfirmed) [src](https://www.91mobiles.com/hub/?p=565551) | ~38 | 12,070 | 55% |
| Vivo X200 | 12/256 | 65,999 (Dec 24) [src](https://www.digit.in/news/mobile-phones/vivo-x200-pro-x200-launched-in-india-price-camera-and-more.html) | 24 | 31,080 | 47% |
| Oppo Reno13 | 8/128 | 37,999 (Jan 25) [src](https://m.gsmarena.com/oppo_reno13_series_officially_lands_in_india_-news-66032.php) | 23 | 18,910 | 50% |
| Oppo F25 Pro | 8/128 | 23,999 (Feb/Mar 24) [src](https://www.91mobiles.com/hub/?p=570893) | 33 | 13,280 | 55% |
| Realme 14 Pro+ | 8/128 | 29,999 (Jan 25; Business Today says 27,999) [src](https://www.gsmarena.com/realme_14_pro_14_pro_plus_india_price_sale_date-news-66221.php) | 23 | 17,270 | 58% (62% vs 27,999) |
| Realme 15 Pro | 8/128 | 31,999 (Jul 25) [src](https://www.digit.in/news/mobile-phones/realme-15-and-15-pro-launched-in-india-check-price-specs-availability-and-more.html) | 17 | 18,050 | 56% |
| Honor 200 | 8/256 | 34,999 (Jul 24) [src](https://www.gsmarena.com/honor_200_and_200_pro_price_availability_india-news-63762.php) | 29 | 11,020 | 31% |
| Tecno Spark 20 Pro 5G | 8/128 | 15,999 list (Jul 24) [src](https://zeenews.india.com/technology/tecno-spark-20-pro-5g-launched-in-india-with-108mp-primary-camera-check-specs-price-and-bank-offer-2765280.html) | 29 | 7,550 | 47% |

Other Cashify maximums with no sourced launch price, scraped 11 Dec 2026:
- Samsung: S22 Ultra 12/256 ₹23,100; Z Fold4 12/256 ₹23,900; Z Flip4 8/128 ₹12,030; A54 8/128 ₹12,810; A14 5G 6/128 ₹9,120.
- Google: Pixel 7 8/128 ₹14,250; Pixel 7 Pro 12/128 ₹17,260.
- Xiaomi/Redmi/Poco: Redmi 13C 4/128 ₹5,680; Redmi A3 3/64 ₹4,190; Poco M6 4/128 ₹6,050; Poco X6 Pro 8/256 ₹14,430.
- Realme: 12 Pro+ 8/128 ₹14,090; 13 Pro+ 8/256 ₹15,840; C65 5G 4/64 ₹4,300; C61 4/64 ₹3,980; C53 4/128 ₹5,400.
- Others: Vivo Y18 4/64 ₹4,930; Oppo A18 4/64 ₹4,520; Oppo A3x 4/64 ₹8,180; Honor 90 8/256 ₹9,810; Infinix Hot 50 5G 4/128 ₹4,230; Infinix Hot 40i 8/256 ₹4,250; Infinix Note 30 5G 4/128 ₹5,960; Infinix GT 20 Pro 8/256 ₹9,880; Tecno Spark 30C 5G 4/64 ₹5,270; Tecno Pova 7 8/128 ₹7,410.

Source pages: `https://www.cashify.in/sell-old-mobile-phone/used-<slug>`, e.g. [S24 Ultra](https://www.cashify.in/sell-old-mobile-phone/used-samsung-galaxy-s24-ultra), [Redmi Note 13 6/128](https://www.cashify.in/sell-old-mobile-phone/used-xiaomi-redmi-note-13-5g-6-gb-128-gb). No itel models or recent Infinix Hot 40/Note 40 or Tecno Camon 30 pages returned prices.

**Conflict.** In the 11 Dec 2026 snapshot, Redmi Note keeps 51–63% at 24–35 months and Vivo Y keeps 55–63% at 35–38 months. Cashify's own article says Xiaomi/Redmi/Poco/Realme keep only 15–30% after 2 years ([Cashify](https://www.cashify.in/understanding-device-depreciation-curves-across-smartphone-brands), in the existing notes).

Cashify's "Samsung S vs A" article (updated 12 Nov 2026) only re-quotes the UK figures: S22 60%, S23 59%, S24 58% year-1 loss, S24 Ultra 54%, and S21 57% after 2 years — [Cashify](https://www.cashify.in/comparing-resale-value-of-samsung-galaxy-s-vs-a-series). Treat the "up-to" figures as best case. Actual Cashify offers after the condition questionnaire are lower, by an unknown amount.

#### C. NEPAL used asking prices vs Nepal launch price [NEPAL-RETAIL-ASK ÷ NEPAL-NEW]
Sabko Phone listings are a Kathmandu refurb/pre-owned shop; the page date is the WordPress publish date and the price is the listing price. The storage shown is from the page spec block and **may be the model's top spec rather than the unit's**. Grade and battery are not shown.

| Model | Used ask NPR (date) | Source | Nepal new/launch NPR (source) | Age at ask | Ask ÷ launch |
|---|---|---|---|---|---|
| S26 Ultra 256 | 199,999 (2 & 16 Nov 26); 204,999 (3 Dec 26) | [Sabko](https://sabkophone.com/product/galaxy-s26-ultra-2/), [Sabko](https://sabkophone.com/product/galaxy-s26-ultra-4/) | 212,999 launch → 224,999 after 2026 hike ([Gadgetbyte list, 25 Nov 26](https://www.gadgetbytenepal.com/samsung-mobiles-price-nepal/)) | ~9 mo | 94–96% of launch; 89–91% of current |
| S26 Ultra 512 | 220,000 (9 Sep 26) | [Sabko](https://sabkophone.com/product/samsung-galaxy-s26-ultra/) | 242,999 → 259,999 (same) | ~6 mo | 91% / 85% |
| S25 Ultra 256 | 130,999–132,999 (18 May–25 Aug 26; six listings) | e.g. [Sabko](https://sabkophone.com/product/galaxy-s25-ultra-3/) | 184,999 ([Gadgetbyte S25 Ultra](https://www.gadgetbytenepal.com/samsung-galaxy-s25-ultra-price-nepal/)) | 15–19 mo | 71–72% |
| S25 Ultra 512 | 140,999 (7 Dec 26); 99,999 (3 Jul 26, outlier) | [Sabko](https://sabkophone.com/product/galaxy-s25-ultra-4/), [Sabko](https://sabkophone.com/product/galaxy-s25-ultra-price-in-nepal-7/) | 199,999 (same) | 22 / 17 mo | 70% / 50% |
| S25 Ultra 1TB | 168,800 (3 Dec 26) | [Sabko](https://sabkophone.com/product/galaxy-s25-ultra-2/) | 234,999 (same) | 22 mo | 72% |
| S25 12/128 | 82,999–85,999 (19 Jun–15 Oct 26) | e.g. [Sabko](https://sabkophone.com/product/galaxy-s25/) | 104,999 ([Gadgetbyte S25](https://www.gadgetbytenepal.com/samsung-galaxy-s25-price-nepal/)) | 16–20 mo | 79–82% |
| S24 (spec 256) | 74,999 (2 Jul 26); 72,999 (9 Oct 26) | [Sabko](https://sabkophone.com/product/galaxy-s24-price-in-nepal-2/), [Sabko](https://sabkophone.com/product/galaxy-s24-4/) | 8/256 119,999; 8/128 99,999 ([Gadgetbyte S24](https://www.gadgetbytenepal.com/samsung-galaxy-s24-price-nepal)) | ~30–33 mo | 61–63% (of 256); 73–75% (if 128) |
| S24 Ultra 256 | 102,999–104,999 (Sep–Oct 26); 99,999 (25 Nov 26) | [Sabko](https://sabkophone.com/product/galaxy-s24-ultra-2/), [Sabko](https://sabkophone.com/product/galaxy-s24-ultra-4/) | 184,999 launch; 159,999 after Jan 2025 cut ([Gadgetbyte S24 Ultra](https://www.gadgetbytenepal.com/samsung-galaxy-s24-ultra-price-nepal/)) | 32–34 mo | 54–57% of launch; 63–66% of cut price |
| S24 Ultra | 95,000–110,000 (estimate, 24 May 26) | [MeroSecondhand](https://merosecondhand.com/blog/second-hand-mobile-price-nepal-2026) (unverified estimate) | 184,999 | ~28 mo | 51–59% |
| S24 Ultra 12/256 | 85,000 (sold) / 99,500 / 100,000 (512) (undated) | [Hamrobazar](https://hamrobazaar.com/detail/697A3E8F-8ECA-6928-643A-2BB471F45ED7), [Hamrobazar](https://hamrobazaar.com/detail/E0E6C739-9656-1E05-2DFA-AFF7AD8EED49) | 184,999 | unknown | 46–54% |
| S24 FE 256 | 67,999 (27 Aug 26) | [Sabko](https://sabkophone.com/product/galaxy-s24-fe-price-in-nepal-3/) | 94,999 ([Gadgetbyte S24 FE](https://www.gadgetbytenepal.com/samsung-galaxy-s24-fe-price-nepal/)) | ~22 mo | 72% |
| S23 FE 256 | 56,999 (22 Jun 26) | [Sabko](https://sabkophone.com/product/galaxy-s23-fe-price-in-nepal-2/) | 85,999 ([Gadgetbyte S23 FE](https://www.gadgetbytenepal.com/samsung-galaxy-s23-fe-price-nepal/); Nepal launch date unclear) | ~30+ mo | 66% |
| S23 Ultra 256 / 512 | 64,999 (Oct–Dec 26) / 84,999 (16 Nov 26) | [Sabko](https://sabkophone.com/product/galaxy-s23-ultra-3/), [Sabko](https://sabkophone.com/product/samsung-s23-ultra-2/) | 191,999 / 209,999 ([Gadgetbyte S23 Ultra](https://www.gadgetbytenepal.com/samsung-galaxy-s23-ultra-price-nepal/)) | ~44–46 mo | 34% / 40% |
| S23 Ultra 12/512 | 165,000 (~2 mo old, sold; undated); 120,000 (expired, undated) | [Hamrobazar](https://hamrobazaar.com/detail/01d1b2d8217f4a9f940d89fd3e6db89a) | 209,999 | ~2 mo | 79% |
| S23 / S23 FE | 48,000–62,000 (estimate, 24 May 26) | [MeroSecondhand](https://merosecondhand.com/blog/second-hand-mobile-price-nepal-2026) | — | ~30–39 mo | — |
| Z Fold7 256 | 149,999 (22 Nov 26); 154,999 (6 Nov 26) | [Sabko](https://sabkophone.com/product/galaxy-z-fold7-2/), [Sabko](https://sabkophone.com/product/galaxy-z-fold7/) | 259,999 ([Gadgetbyte list](https://www.gadgetbytenepal.com/samsung-mobiles-price-nepal/)) | ~15 mo | 58–60% |
| Z Fold6 256 | 124,999 (15 Jun 26); 117,499–129,999 (Aug–Oct 26) | [Sabko](https://sabkophone.com/product/galaxy-z-fold6-price-in-nepal/), [Sabko](https://sabkophone.com/product/galaxy-z-fold6-4/) | 214,999 (Nayapurano reference price) | ~23–27 mo | 55–60% |
| Z Fold6 256 | 110,500 (25 Nov 26, "Premium" grade, with warranty) | [Nayapurano JSON](https://nayapurano.shop/products/samsung-galaxy-z-fold6-12gb-256gb-crafted-black) | 214,999 (its compare-at) | ~28 mo | 51% |
| Z Flip6 | 73,499 (4 Dec 26) | [Sabko](https://sabkophone.com/product/galaxy-z-flip-6/) | 139,999 launch → 99,999 after cut ([Gadgetbyte Flip6](https://www.gadgetbytenepal.com/samsung-galaxy-z-flip-6-price-nepal/)) | ~29 mo | 52% of launch / 73% of cut |
| A56 8/256 | 45,999 (12 Aug 26); 52,499 (30 Sep 26); 56,999 (25 Sep 26) | [Sabko](https://sabkophone.com/product/galaxy-a56/), [Sabko](https://sabkophone.com/product/galaxy-a56-4/) | 65,999 launch → 71,999 after hike ([Gadgetbyte A56](https://www.gadgetbytenepal.com/samsung-galaxy-a56-price-nepal/)) | 17–18 mo | 70–86% of launch |
| A56 8/256 | 54,500 (27 Nov 26, "Premium", warranty) | [Nayapurano](https://nayapurano.shop/products/samsung-galaxy-a56-graphite-with-warranty) | 78,000 compare-at; 65,999 launch | ~20 mo | 83% of launch; 70% of Nayapurano reference |
| A55 8/256 | 46,999 (11 Jun, 12 Aug, 4 Oct 26) | [Sabko](https://sabkophone.com/product/galaxy-a55-price-in-nepal/) | 62,999 ([Gadgetbyte A55](https://www.gadgetbytenepal.com/samsung-galaxy-a55-5g-price-nepal)) | 27–31 mo | 75% |
| A55 (used) | 41,999 (undated) | [Hamrobazar sidebar](https://hamrobazaar.com/detail/d5ab68135b6448dd9b7990e1f740fc3f) | 62,999 | unknown | 67% |
| A36 8/256 | 48,999 (28 Jun 26); 51,999 (13 Aug 26) | [Sabko](https://sabkophone.com/product/galaxy-a36-4/) | 54,999 launch → 59,999 after hike ([Gadgetbyte A36](https://www.gadgetbytenepal.com/samsung-galaxy-a36-price-nepal/)) | 15–17 mo | 89–95% of launch; 82–87% of current (suspiciously high: may be like-new) |
| A35 8/128 | 22,500 (undated, "nearly new") | [Hamrobazar](https://hamrobazaar.com/detail/mobile-phone-handsets/samsung-a35-5g-8-128-in-budhanilakantha-8-kathmandu-bagmati-pradesh/BA74348A-53E1-620C-DF7B-025F50709248) | 46,999 ([Gadgetbyte A35](https://www.gadgetbytenepal.com/samsung-galaxy-a35-price-nepal/)) | unknown | 48% |
| A54 / A34 | 20,000–28,000 (est. 24 May 26); A54 256 35,499 (Sabko, 28 Nov 26) | [MeroSecondhand](https://merosecondhand.com/blog/second-hand-mobile-price-nepal-2026), [Sabko](https://sabkophone.com/product/galaxy-a54/) | not found | ~38–44 mo | — |
| Redmi Note 14 Pro+ | 41,999 (17 Jun & 7 Dec 26) | [Sabko](https://sabkophone.com/product/redmi-note-14-pro-2/) | 8/256 49,999; 12/512 54,999 ([Gadgetbyte](https://www.gadgetbytenepal.com/redmi-note-14-pro-plus-price-nepal/)) | 17–23 mo | 84% (8/256) / 76% (12/512) |
| Redmi Note 14 Pro 5G | 32,499 (19 Nov 26) | [Sabko](https://sabkophone.com/product/redmi-note-14-pro/) | 39,999 / 44,999 ([Gadgetbyte](https://www.gadgetbytenepal.com/redmi-note-14-pro-price-nepal/)) | ~22 mo | 81% / 72% |
| Redmi Note 15 4G 6/128 | 26,500 (9 Dec 26, "Premium", warranty) | [Nayapurano](https://nayapurano.shop/products/preloevd-redmi-note-15-4g-black-with-warranty) | 34,000 compare-at | <12 mo | 78% |
| Redmi Note 13 Pro 8/256 | 27,000 (Jun 2024 per snippet, expired) | [Hamrobazar](https://hamrobazaar.com/detail/4e68d377a29e32efda0cd92812fbfce7) | 39,999 (Gadgetbyte expected price) | ~3–5 mo | ~68% |
| Redmi Note 13 Pro+ / Note 12 | 16,000–25,000 (est. 24 May 26) | [MeroSecondhand](https://merosecondhand.com/blog/second-hand-mobile-price-nepal-2026) | 13 Pro+ 47,999 ([Gadgetbyte](https://www.gadgetbytenepal.com/redmi-note-13-pro-plus-price-nepal/)) | ~26 mo | 33–52% |
| Poco F5 / F6 | 26,000–35,000 (est. 24 May 26) | same | F6 expected NPR 51,999 ([Gadgetbyte](https://www.gadgetbytenepal.com/poco-f6-price-nepal/); possibly never official) | 24–36 mo | ~50–67% |
| OnePlus 15 512 | 129,999 (19 Nov 26) | [Sabko](https://sabkophone.com/product/oneplus-15/) | 169,999 (launch) → 189,999 now ([Gadgetbyte OnePlus list, 11 Dec 26](https://www.gadgetbytenepal.com/oneplus-mobiles-price-nepal/)); Nayapurano new listing dated 6 Feb 26 | ~9–10 mo | 76% / 68% |
| OnePlus 15R 512 | 87,999 (11 Oct 26) | [Sabko](https://sabkophone.com/product/oneplus-15r-2/) | 106,999 (same list) | ~7 mo | 82% |
| OnePlus 11 / 11R | 38,000–48,000 (est. 24 May 26); OnePlus 11 256 54,999 (Sabko, 18 Nov 26) | [MeroSecondhand](https://merosecondhand.com/blog/second-hand-mobile-price-nepal-2026), [Sabko](https://sabkophone.com/product/oneplus-11/) | Nepal launch not found | ~40–46 mo | — |
| OnePlus 12R 8/128 | 63,499–65,500 (box-packed/new, undated) | [Hamrobazar](https://hamrobazaar.com/detail/17979b15ac6d225d8613d2c237fada3f) | 16/256 90,999 official ([Gadgetbyte](https://www.gadgetbytenepal.com/oneplus-12r-price-nepal/)) | — | grey new < official |
| Pixel 9 Pro Fold 16/256 | 115,000 (30 Oct 26, "Premium") | [Nayapurano](https://nayapurano.shop/products/preloved-google-pixel-9-pro-fold-obsidian-black) | 275,000 (Nayapurano reference; no official Nepal channel) | ~26 mo | 42% |
| Pixel 8 Pro 12/128 | 58,999 (sold, SIM issue) / 63,000 ("super mint") used; new grey 108k–165k (all undated) | [Hamrobazar](https://hamrobazaar.com/detail/055ce553ecc2f7f1ff255814b26fd1b8) | Gadgetbyte expected NPR 111,649 for Pixel 8 ([link](https://www.gadgetbytenepal.com/google-pixel-8-price-nepal/)) | unknown | ~40–55% of grey new |
| Honor 600 256 | 64,900 (25 Nov 26) | [Sabko](https://sabkophone.com/product/honor-600/) | 84,999 ([Gadgetbyte Honor list, 10 Dec 26](https://www.gadgetbytenepal.com/honor-mobiles-price-nepal/)) | <9 mo | 76% |
| Infinix GT 30 Pro 256 | 49,999 (27 Sep 26) | [Sabko](https://sabkophone.com/product/infinix-gt-30-pro/) | 55,999 → 65,999 with kit ([Gadgetbyte Infinix list](https://www.gadgetbytenepal.com/infinix-mobile-price-nepal/)) | <12 mo | 76–89% |
| Oppo A3x 4/128 | 10,500 (31 Dec 25, "Premium", now sold) | [Nayapurano](https://nayapurano.shop/products/oppo-a3x-4gb-128gb) | 18,000 compare-at | ~12 mo? | 58% |
| Old flagships (Sabko, Nov–Dec 26) | Note20 Ultra 128 32,999; S22 256 46,999; OnePlus 9 Pro 41,999; OnePlus 10 Pro 48,500; Xiaomi 12 Pro 45,999; Vivo V25 128 22,999; Vivo Y01 6,500 | [Sabko product sitemap](https://sabkophone.com/product-sitemap.xml) | not found | 4–6 yrs | — |
| Budget Samsung A05/A14/M14; budget Redmi/Realme | 8,000–12,000; 5,000–8,000 (est. 24 May 26) | [MeroSecondhand](https://merosecondhand.com/blog/second-hand-mobile-price-nepal-2026) | — | — | — |

- Nepal general rules of thumb:
  - "A flagship device can sell for 50% of its original price after around two years"; second-hand phones are "up to 50% or more cheaper" — [NepaliTelecom, 10 Jun 2026](https://www.nepalitelecom.com/?p=67951)
  - Official (MDMS-registered, with invoice) phones hold resale better than grey imports — [Gadgetbyte buy guide](https://www.gadgetbytenepal.com/second-hand-mobile-in-nepal-buy-guide) (via search summary)

### Inferences

**Recommended formula curve: Nepal RETAIL asking value, % of Nepal launch price, good condition, base storage.** This is my synthesis, not a published figure. The anchors are the Nepal ratios above. The India and global shapes fill in ages with no Nepal data, and all 3-month values are extrapolated. Nepal sits 10–25 points above India buyback-max and 25–40 points above UK/US trade-in because it is retail (with a margin) and because 2026 Nepal new prices rose.

| Tier | 3 mo | 6 mo | 12 mo | 18 mo | 24 mo | 36 mo | 48 mo | Nepal anchors |
|---|---|---|---|---|---|---|---|---|
| Samsung S Ultra | 90 | 85 | 78 | 71 | 64 | 54 | 37 | S26U 9 mo 89–96%; S25U 16–19 mo 71–72%; S24U 28–35 mo 51–57%; S23U 45 mo 34–40% |
| Samsung S base/+/FE | 86 | 81 | 75 | 70 | 64 | 52 | 36 | S25 16–20 mo 79–82%; S24 FE 22 mo 72%; S24 ~31 mo 61–63%; S23 FE 66% |
| Samsung Z Fold/Flip | 78 | 72 | 64 | 59 | 55 | 42 | 28 | Fold7 15 mo 58–60%; Fold6 23–28 mo 51–60%; Flip6 29 mo 52% |
| Samsung A3x/A5x | 88 | 84 | 78 | 75 | 70 | 56 | 40 | A56 17–20 mo 70–86%; A55 27–31 mo 67–75% |
| Samsung A0x/A1x/M | 85 | 80 | 72 | 66 | 60 | 47 | 33 | India A15–A17 51–61% at 16–35 mo; no Nepal data |
| Google Pixel (grey only) | 75 | 68 | 58 | 51 | 45 | 33 | 22 | Pixel 9 Pro Fold 42% at ~26 mo; India 8-series 28–32% at 38 mo |
| Xiaomi flagship (13/14/15/17) | 75 | 67 | 56 | 49 | 43 | 31 | 20 | no Nepal ratio; India Xiaomi 17 53% at 9 mo |
| Redmi Note (Pro/Pro+) | 84 | 79 | 72 | 66 | 60 | 46 | 32 | Note 14 Pro/Pro+ 72–84% at 17–23 mo; Note 15 4G 78%; Note 13 Pro+ 33–52% at 26 mo (est.) |
| Poco | 80 | 74 | 65 | 59 | 53 | 40 | 28 | Poco F5/F6 ~50–67% (est.) |
| OnePlus flagship/R | 86 | 81 | 73 | 66 | 59 | 48 | 36 | OP15 76% at ~10 mo; OP15R 82% at ~7 mo |
| Vivo V / Oppo Reno / Honor number | 80 | 73 | 63 | 56 | 50 | 39 | 28 | Honor 600 76% at <9 mo; India V-series 49–60% at 16–38 mo |
| Vivo Y / Oppo A / Realme / Honor X | 76 | 69 | 59 | 52 | 46 | 34 | 23 | Oppo A3x 58% at ~12 mo |
| Infinix / Tecno / itel | 72 | 64 | 52 | 45 | 38 | 26 | 15 | Infinix GT 30 Pro 76–89% at <12 mo (single gaming model); India Tecno 47% at 29 mo |
| Huawei (no Google services) | — | — | — | — | — | — | — | no data; see Q5 |

- **Buyback (what Mobizilla pays):** use the retail curve × 0.70–0.80. Use 0.80 for fast movers (S Ultra, A5x, Redmi Note Pro) and 0.65–0.70 for slow movers (Pixel, Xiaomi flagship, Vivo/Oppo, Infinix/Tecno/itel, Honor). The 0.70–0.80 rule comes from the existing notes (buyback ≈ 85–88% of private classified asking; shop retail sits slightly above classified).
  - Cross-check: India Cashify max buyback ÷ Nepal retail ratio in the same month is S24 Ultra 48/56 ≈ 0.86, S25 Ultra 50/71 ≈ 0.70, A55 40/75 ≈ 0.53. So Nepal buyback can safely sit above India buyback, especially for A-series.
- **Choice of reference price:** use the original Nepal launch price for the age curve. Then cap the result at 85–90% of the **current** new price of the same model, or of its successor at the same tier. 2026 hikes (Q3) mean a 1-year-old phone can otherwise be valued above the current new price of a near-equivalent.
- **Slope:** after 24 months, all sources show about 8–12 points lost per year. The S23 Ultra (34–40% at 45 months) confirms the 48-month figures.

### Gaps
- No completed transaction prices in Nepal; everything is asking price. Hamrobazar listings have no dates (the site is JS-rendered and old listings are removed).
- No Nepal used data for Vivo V/Y, Oppo Reno, Realme, Tecno, itel, Xiaomi 13/14/15 or Poco with a matching Nepal launch price.
- Sabko pages don't state grade, battery or the unit's actual storage. Whether every Sabko listing is pre-owned (versus open-box) is unconfirmed.
- No SellCell/C&R curve for Xiaomi, Oppo, Vivo, Realme or Honor. No Back Market or Counterpoint brand depreciation study was found.
- 3-month points rest on few observations everywhere.

---

## Q2. How much does the length of the software-update promise affect resale value?

### Takeaway
Measurable effect is small to nil at the 12-month mark. UK trade-in data show the Pixel 8 (the first with a 7-year promise) depreciating faster in year 1 than the Pixel 7 (4-year promise). Samsung S-series has improved by about 5 points at 5 months since 2022, and SellCell/Swappa partly credit the 7-year promise for that. For a formula, a long-support bonus of +0 to +5 points from year 2 onward is defensible. Do not adjust in year 1.

### Cited Findings
- Pixel 8 generation year-1 loss was 67.7%, versus 58% for Pixel 7. Compare and Recycle says the 7-year promise "does not appear to have offset depreciation" and the market "does not value the long-term software support as highly as other factors". It also says, of A-series phones, that support "doesn't count for much on the resale market". (27 Aug 2026) — [Compare and Recycle](https://www.compareandrecycle.co.uk/blog/google-pixel-depreciation-report)
- Galaxy S depreciation at 5 months improved from 51.9% (S22) to 46.6% (S25); the 9-month figure improved from 58.2% (S22) to 50.7% (S24) (Aug 2025) — [SellCell](https://sellcell.com/blog/samsung-ai-phones-close-resale-gap-iphone-2026/). Swappa names Samsung's 7-year commitment (S24 onward) as one of two drivers of this improvement, without quantifying it — [Swappa](https://swappa.com/blog/iphone-vs-android-resale-value/) (via search summary)
- Cashify rates the resale impact of support length as "Strongest" (long), "Good" (medium, e.g. OnePlus 12 with 4 OS and 5 security updates, Galaxy S23) and "Weaker" (short). It says a Pixel 8 earns more buyback than a OnePlus 11, but gives no figures (updated 12 Nov 2026) — [Cashify](https://www.cashify.in/does-software-update-support-affect-how-much-your-phone-is-worth)
- Counter-view: most users upgrade before support ends, so 7-year promises matter little — [PhoneArena](https://phonearena.com/news/seven-years-of-software-updates-dont-actually-matter_id167061) (via search summary)
- Samsung's budget A17 5G is marketed with "6 years of OS upgrades" (Aug 2025) — [Smartprix](https://www.smartprix.com/bytes/samsung-galaxy-a17-5g-with-6-years-of-os-upgrades-launched-in-india-for-₹18999/). In India it shows the highest A-series retention (61% at 16 months, Cashify, Dec 2026).

### Inferences
- India cross-section at about 35 months: S24 (7-year support) keeps 37–48%, OnePlus 12 (4 OS updates) keeps 49%, and Redmi Note 13 (short support) keeps 51–55%. Long support does **not** visibly lift India buyback ratios at a given age. Price segment and launch-price discounting matter more.
- The main practical value of update length is that it delays the "unsupported" cliff. Phones with ended or short support (most budget Chinese models after 2–3 years) should get an extra deduction of about 5–10 points once support has ended. This is a judgement call, not measured.

### Gaps
- No controlled study isolates the effect of support length. No Nepal evidence was found on whether buyers ask about update support.

---

## Q3. Step drops: successor launches, official Nepal price cuts, discount campaigns, 2026 price hikes

### Takeaway
In Nepal, the big step changes are official price cuts on the outgoing flagship when its successor launches: −13.5% on S24 Ultra, −23 to −29% on foldables. These cut used values by a similar NPR amount. 2026 then brought the opposite: memory-shortage hikes of +5% to +34% on current models, which prop up used prices. Festive cuts on Redmi are small (~Rs 1,000, 3–4%).

### Cited Findings
- **S24 Ultra 12/256 (Nepal):** Rs 184,999 → 159,999 (−25,000, −13.5%) at the S25 launch (late Jan 2025, ~12 months after launch); the 512GB went out of stock — [Gadgetbyte, 28 Jan 2025](https://www.gadgetbytenepal.com/samsung-galaxy-s24-ultra-price-nepal/)
- **Z Flip6 (Nepal):** 139,999 → 99,999 (−40,000, −29%) after the Flip7 arrived (article Sep 2025) — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-z-flip-6-price-nepal/)
- **Z Fold6 (Nepal):** flat −50,000 discount (Sep 2025; ≈ −23% vs the 214,999 reference) — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-z-fold-6-price-nepal/)
- **Z Fold7 (Nepal):** flat −20,000 (≈ −8%), "a year in", after the Fold8 launch (updated 16 Nov 2026) — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-z-fold-7-price-nepal/)
- **Honor 200 (Nepal):** flat −10,000 discount — [Gadgetbyte](https://www.gadgetbytenepal.com/honor-200-price-nepal/)
- **OnePlus 12 16/512 (Nepal):** launched at 141,999, "briefly available for just Rs. 99,999" (−30%) before being discontinued — [Gadgetbyte, updated 11 Aug 2026](https://www.gadgetbytenepal.com/oneplus-12-price-nepal/)
- **Redmi Note 14 4G/5G:** festive (Dashain) −1,000 cut, Oct 2025 — [ShareSansar](https://www.sharesansar.com/index.php/newsdetail/xiaomi-nepal-unveils-festive-price-drop-on-redmi-note-14-series-2025-10-09) (existing notes)
- **India (calibration):**
  - Pixel 8 128GB 75,999 → 71,999 (−5%) and Pixel 8 Pro 106,999 → 99,999 (−7%) when Pixel 9 launched (Aug 2024) — [Business Standard](https://business-standard.com/technology/tech-news/google-announces-price-cut-for-older-models-following-pixel-9-series-launch-124081500244_1.html)
  - Redmi Note 13 5G cut without announcement ~3 months after launch: 6/128 to 16,999 — [91mobiles](https://www.91mobiles.com/hub/redmi-note-13-series-price-in-india-discount-upto-rs-4000/)
  - Galaxy S23 8/128 later 64,999 (−13%) — [SamMobile](https://sammobile.com/news/samsung-galaxy-s23-plus-india-price-cut)
- **2026 Nepal price HIKES** (Gadgetbyte lists show old price struck through → new price):
  - Samsung ([list, 25 Nov 2026](https://www.gadgetbytenepal.com/samsung-mobiles-price-nepal/)):
    - A07 4/64: 18,999 → 25,499 (+34%)
    - A17 5G 6/128: 36,999 → 44,999 (+22%)
    - A27 6/128: 55,999 → 61,999 (+11%)
    - A37 8/128: 64,999 → 74,999 (+15%)
    - A57 8/256: 84,999 → 96,999 (+14%)
    - S26 Ultra 12/256: 212,999 → 224,999 (+5.6%)
    - S26: 133,999 → 139,999
  - A36: +5,000; A56: +6,000 (Apr 2026) — [Gadgetbyte A36](https://www.gadgetbytenepal.com/samsung-galaxy-a36-price-nepal/), [A56](https://www.gadgetbytenepal.com/samsung-galaxy-a56-price-nepal/)
  - OnePlus 15: 169,999 → 189,999 (+12%) — [Gadgetbyte OnePlus list](https://www.gadgetbytenepal.com/oneplus-mobiles-price-nepal/)
  - Infinix Note 60 8/128: 45,999 → 54,999 (+20%) — [Gadgetbyte Infinix list](https://www.gadgetbytenepal.com/infinix-mobile-price-nepal/)
  - Poco X8 Pro Max: 83,999 → 94,999 (+13%) — [Gadgetbyte Poco list](https://www.gadgetbytenepal.com/poco-phones-price-nepal/)
  - Vivo Y11d: 27,999 → 33,999 — [Gadgetbyte Vivo list](https://www.gadgetbytenepal.com/vivo-mobiles-price-nepal/)
  - Context: Vivo V70 83,999 → 102,999, and phone prices up ~25–30% from the RAM/storage shortage — [Gadgetbyte, 29 May 2026](https://gadgetbytenepal.com/worst-time-to-buy-new-phone-nepal/) (existing notes)
- **Global:** the S-series loses most of its value by month 5 (46.6–51.9%). From 5 to 9 months it loses only 1–6 more points — [SellCell](https://sellcell.com/blog/samsung-ai-phones-close-resale-gap-iphone-2026/). Samsung US pre-order trade-in credit for an S24 toward the S25 was $500–600, and $900 for an S24 Ultra toward the S25 Ultra (Jan 2025) — [9to5Google](https://9to5google.com/2025/01/22/samsung-galaxy-s25-trade-in-deals-pre-order/) (via search summary)

### Inferences
- **Formula rule 1:** when an official Nepal price cut or flat discount on a model (or its in-tier successor) is announced, reduce the model's used value by about 70–100% of the NPR cut. Used S24 Ultras sell at 63–66% of the cut price versus 54–57% of the launch price, which is consistent with buyers anchoring to the cut price.
- **Formula rule 2:** apply a step of −5 to −8 points in the month the successor launches in Nepal. Samsung S launches in Feb, Z in Jul–Aug, A5x in Mar, Redmi Note in Jan. Apply a further −10 to −20 points to foldables when Samsung makes its usual post-successor cut.
- **Formula rule 3:** in a price-hike environment (2026), compute the value against the higher of the launch price and the current new price. Cap it at about 85–90% of the current new price of the model or its successor. This prevents the "used dearer than new" paradox (e.g. the A36 Sabko asks of 89–95% of launch).

### Gaps
- No Nepal used-price time series around a specific launch date. No dated Xiaomi Nepal or Samsung Nepal campaign archive beyond those cited.

---

## Q4. How much is each storage/RAM tier worth in the used market?

### Takeaway
In India buyback, extra storage is worth very little on flagships: the 512GB Ultra gets about +1% over the 256GB, and a 1TB can even be lower. Mid-range phones get +4 to +15% per step. In Nepal retail, the launch storage premium is largely passed through, as the S25 Ultra 256/512/1TB asks of 131k/141k/169k mirror the launch premiums of +8% and +27%.

### Cited Findings
India Cashify max, 11 Dec 2026 (source pages as in Q1-B):

| Model | Base → higher tier: Cashify uplift |
|---|---|
| S24 Ultra 256 → 512 → 1TB | +0.9% → −3.8% (1TB below base) |
| S25 Ultra 256 → 512 → 1TB | +0.9% → +2.3% |
| S26 Ultra 12/256 → 12/512 → 16/1TB | +5.2% → +19% |
| S24 8/128 → 8/256 → 8/512 | +4.3% → +7.8% |
| S25 FE 128 → 256 → 512 | +12.4% → +21% |
| Z Fold6 256 → 512 → 1TB | +2.1% → +6.3% |
| Pixel 8 Pro 128 → 256 → 512 | +2.0% → +2.7% |
| A56 8/128 → 8/256 → 12/256 | +8.6% → +14.4% |
| A15 5G 6/128 → 8/128 → 8/256 | +3.2% → +7.4% |
| Redmi Note 14 5G 6/128 → 8/128 → 8/256 | +4.2% → +14.4% |
| Redmi Note 15 8/128 → 8/256 | +15% |
| OnePlus 13 12/256 → 16/512 → 24/1TB | +3.8% → +15.8% |
| Vivo V60 8/128 → 8/256 → 12/256 → 16/512 | +5.1% → +15.9% → +22.3% |
| Realme C65 4/64 → 4/128 → 6/128 → 8/128 | +16% → +34% → +83% |
| Poco M6 Pro 4/64 → 4/128 → 6/128 → 8/256 | +16% → +24% → +32% |

- Nepal launch storage premiums:
  - S25 Ultra 256/512/1TB: 184,999 / 199,999 / 234,999 (+8% / +27%) — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-s25-ultra-price-nepal/)
  - S24 128/256: 99,999 / 119,999 (+20%) — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-s24-price-nepal)
  - A55 8/256 vs 12/256: +8% — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-a55-5g-price-nepal)
  - Redmi Note 14 Pro+ 8/256 vs 12/512: +10% — [Gadgetbyte](https://www.gadgetbytenepal.com/redmi-note-14-pro-plus-price-nepal/)
  - S26 Ultra 256/512/1TB: 224,999 / 259,999 / 293,999 (+16% / +31%) — [Gadgetbyte list](https://www.gadgetbytenepal.com/samsung-mobiles-price-nepal/)
- Nepal used asks for S25 Ultra: 256 at 130,999–132,999; 512 at 140,999 (+7%); 1TB at 168,800 (+28%) — [Sabko](https://sabkophone.com/product/galaxy-s25-ultra-4/), [Sabko](https://sabkophone.com/product/galaxy-s25-ultra-2/)
- Global (UK, 12-month loss by storage):
  - S25 128 / 256 / 512: 65% / 64% / 68% (the 512 lost the most) — [C&R](https://www.compareandrecycle.co.uk/blog/galaxy-s-lineup-depreciation)
  - S25 Edge 256 / 512: 70.8% / 71.2%; Fold5 256 / 512 / 1TB: 74.3% / 74.2% / 74.4% — [C&R annual](https://www.compareandrecycle.co.uk/blog/annual-phone-depreciation-report)
  - Swappa Pixel 8 Pro average sale 128 / 256 / 512: $324 / $373 / $448 (+15% / +38%, Aug 2026) — [Swappa](https://swappa.com/es/precios/google-pixel-8-pro)

### Inferences
- Suggested storage adder on top of the base-variant value:
  - Flagships, buyback side: +2–5% per storage step. Retail side: +5–8% per step (256→512), and +15–25% for 1TB only for Ultras less than 2 years old.
  - Mid-range/budget: +6–12% per step (64→128, 128→256). RAM steps: +3–6% (e.g. 6→8 GB), more on sub-6GB budget phones where 4GB is now heavily penalised (Realme C65: 8/128 is +83% vs 4/64).
- A simpler equivalent: value(variant) = value(base) × [1 + k × (launch price ratio − 1)], with k ≈ 0.3 for flagship buyback, 0.6–0.8 for mid-range buyback, and ~0.9 for Nepal retail.

### Gaps
- No Nepal used listings for the same model in two storage tiers on the same date, except the S25 Ultra. Sabko's storage field may show the spec maximum, not the unit's.

---

## Q5. Brands Nepali shops avoid or pay much less for

### Takeaway
No Nepal source states which brands shops avoid. The inventory mix is telling, though. Of the ~70 Android phone listings at Sabko Phone (Kathmandu's largest identifiable refurb shop), about 50 are Samsung, with a handful of OnePlus/Redmi/Vivo and single Honor, Infinix, Xiaomi and Poco units. There are no Oppo, Realme, Tecno or itel units. Nayapurano's used Android stock is Samsung, Pixel, Redmi and one Oppo A. Treat Samsung as the liquid brand, Redmi Note and OnePlus as semi-liquid, and the rest as illiquid. Pay accordingly lower: a buyback factor of 0.65–0.70 instead of 0.80.

### Cited Findings
- Sabko Phone product sitemap (scraped 11 Dec 2026): Android phone listings are dominated by Galaxy S/Z/A. Non-Samsung units are OnePlus 9 Pro/10 Pro/11/15/15R/Nord, Redmi Note 14 Pro/14 Pro+/15/15 Pro+/Redmi 17, Vivo V25/V80 Lite/Y01, Honor 600, Infinix GT 30 Pro, Xiaomi 12 Pro and Poco M8s — [Sabko sitemap](https://sabkophone.com/product-sitemap.xml)
- Arko Phone accepts exchanges only toward new Samsung phones — [TechSathi](https://techsathi.com/arkophone-mobile-exchange) (existing notes)
- Official (MDMS-registered) phones hold resale better than grey imports. This matters for Pixel, Xiaomi flagships and OnePlus, which often arrive grey — [Gadgetbyte buy guide](https://www.gadgetbytenepal.com/second-hand-mobile-in-nepal-buy-guide) (via search summary). Grey Pixel 8 Pro units were advertised new at 108k–165k on Hamrobazar (undated) — [Hamrobazar](https://hamrobazaar.com/detail/055ce553ecc2f7f1ff255814b26fd1b8)
- India buyback signals:
  - Honor 200 keeps the lowest share of any tracked model at 31% after 29 months (Cashify, Dec 2026, Q1-B table).
  - Cashify returned no prices for most current itel, Infinix Hot 40/Note 40 and Tecno Camon 30 pages (Q1-B).
  - Cashify's sub-₹6,000 maximums for budget Infinix/Tecno/Realme C models mean resale value is close to the refurbishment cost.
- Pixel: Compare and Recycle flags "unstable" Pixel depreciation and the worst foldable retention for the Pixel Fold (79–80% lost at 12 months) — [C&R Pixel report](https://www.compareandrecycle.co.uk/blog/google-pixel-depreciation-report)

### Inferences
- Liquidity tiers for a Kathmandu buyback formula (inference):
  1. Samsung S/Z/A5x/A3x and iPhone
  2. Redmi Note Pro/Pro+, OnePlus, Samsung A1x
  3. Vivo, Oppo, Realme, Honor, Poco, Xiaomi flagships, Pixel
  4. Infinix, Tecno, itel, Huawei. For these, either decline sub-NPR 10k units or pay only a parts or low fixed value.
- Huawei phones without Google services are probably the hardest to resell. There is no data, so the shop should treat them case by case.

### Gaps
- No interviews or published statements from Nepali shops on brands they refuse. Facebook group posts could not be retrieved. Thulo Bazaar and Hamrobazar listing counts by brand were not obtainable (JS-rendered pages; old listings removed).
