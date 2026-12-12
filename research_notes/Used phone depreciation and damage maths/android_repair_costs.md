# Android repair and spare-part costs in Nepal (for used-phone damage deductions)

Researched 2026-12-11. All "accessed 2026-12-11" figures were read live from official brand lookup tools in a browser on that date.

**How to read prices**
- **[NP]** is an official Nepal price in NPR.
- **[IN→NPR]** is an official India price converted at INR 1 = NPR 1.6 (fixed peg).
- Samsung India part prices **exclude 18% GST and labour**. The converted figures below add GST (INR × 1.18 × 1.6), but labour is still excluded.
- Xiaomi India prices are converted as listed (INR × 1.6). The page does not say whether GST or labour is included.
- **[3P]** is a third-party (shop or marketplace) figure.

**Prior notes reviewed** (`research_notes/Nepal used phone buyback pricing/`):
- They contain no Android part prices.
- Their only NPR deduction figures are iPhone-focused: "Rs 8,000+ for visible screen damage" and "Rs 5–10k for battery <85%" (Merokalam).
- They recommend setting each deduction at the shop's actual repair cost plus a buffer. This file supplies those costs.

---

## Q1. Do the brands publish spare-part price lists for Nepal? What are the prices by model and fault?

### Takeaway
Three brands publish official Nepal NPR lookups:
- **Vivo Nepal**: current, covers V, Y and X series.
- **Realme Nepal**: covers C, GT and Number series up to the 12 Pro+.
- **Oppo Nepal**: has a lookup, but it lists only old models such as the Reno3, A-series up to the A83, and F-series up to the F19 Pro.

Samsung Nepal and Xiaomi Nepal publish no part prices. Their India lookups are detailed and current (Samsung India by part, including OLED-only vs. frame; Xiaomi India by part, with dates), so they are the converted proxy. Google India's estimator gives the all-in repair price for a Pixel 9. OnePlus India publishes nothing I could find.

### Cited Findings

#### A. Vivo — official Nepal prices [NP], NPR, spare part only (accessed 2026-12-11)
Source: [vivo Nepal "Query of Spare Parts Price"](https://www.vivo.com/np/support/spareManagement). Data comes from the endpoint `vivo.com/np/support/queryPriceByProductId`.

Vivo's service terms on the same page:
- Out-of-warranty "inspection and system maintenance are free of charge"; only the spare part is charged.
- "The final repair cost will be confirmed after the engineer's inspection."
- Promo prices are shown in brackets.

| Model | Display | Battery | Back cover | Main board | Rear main cam | Front cam | Other |
|---|---|---|---|---|---|---|---|
| X300 Pro | 38,900 | 4,000 | 7,900 | 104,500 | 14,200 | 2,400 | Periscope 19,800; UW 2,400 |
| X200 Pro | 37,100 | n/l | 7,600 | 97,100 | 13,900 | 2,100 | Periscope 21,100 |
| V70 | 18,300 | 4,100 | 3,300 | 53,600 | 6,400 | 2,100 | Periscope 6,800 |
| V70 FE | 14,200 | 4,100 | 2,400 | 37,300 | 7,800 | 2,100 | UW 1,600 |
| V60 | 16,300 | 3,800 | 4,600 | 42,900 | 5,400 | 2,000 | Periscope 6,200 |
| V60 Lite 5G | 9,800 | 4,000 | 1,900 | 26,900 | 3,100 | 2,000 | |
| V60 Lite | 8,200 | 4,000 | 1,700 | 20,600 | 2,600 | 1,800 | |
| V50 | 16,300 | 3,800 | 4,600 | 40,200 | 5,900 | 2,500 | |
| V50 Lite 5G | 9,700 | 3,800 | 1,900 | 24,200 | 2,900 | 2,000 | |
| V50 Lite | 8,100 | 3,800 | 1,600 | 19,800 | 2,600 | 1,700 | |
| V40 | 16,600 (promo 16,200) | 3,700 | 4,500 | 42,400 | 5,800 | 2,500 | UW 2,400 |
| V40 Lite | 7,900 | 4,300 | 1,600 | 20,300 | 1,800 | 1,700 | |
| V30 | 15,800 | 4,300 | 4,000 | 12,500 | 5,200 | 2,500 | |
| V30 Lite | 7,800 | 3,700 (promo 3,400) | 2,400 | 20,100 | 1,800 | 1,500 | |
| V29 | 18,200 | 4,300 | 3,300 | 32,900 | 4,900 | 2,000 | |
| V29e 5G | 10,700 | 3,800 | 2,400 | 2,500 (sic) | 2,900 | 2,000 | |
| V27 | 15,700 | 3,300 | 3,300 | 32,300 | 5,500 | 2,400 | |
| V27e | 10,600 | 3,300 | 2,100 | 4,200 (sic) | 2,700 | 1,900 | |
| V25 | 13,800 | 3,700 | 3,300 | 34,400 | 2,900 | 3,100 | |
| V80 Lite 5G | 9,700 | 3,700 | 2,100 | 26,100 | 2,100 | 1,900 | |
| Y400 | 8,000 | 3,400 | 1,700 | 20,700 | 2,000 | 1,400 | |
| Y36 | 7,700 | 3,700 | 1,900 | 20,300 | 1,900 | 1,600 | |
| Y29 | 4,200 | 3,400 | 1,700 | 12,300 | 1,600 | 1,100 | |
| Y28 | 5,300 | 3,300 | 2,300 | 17,300 | 1,700 | 1,400 | |
| Y27s | 5,700 | 3,700 | 1,700 | 17,200 | 1,800 | 1,400 | |
| Y19s / Y19s Pro | 4,300 / 4,300 | 2,800 / 3,100 | 1,200 / 1,600 | 11,600 / 12,900 | 2,000 / 1,900 | 1,500 | |
| Y18 | 4,200 (promo 3,800) | 2,600 | 1,600 | 11,300 (promo 8,900) | 1,800 | 1,000 | |
| Y05 / Y04 / Y03 | 3,800 / 3,500 / 3,500 | 3,100 / 2,900 / 2,600 | 1,400 / 900 / 900 | 9,700 / 7,700 / 8,800 | ~1,000 | ~700–1,000 | |

Notes on the Vivo data:
- Vivo lists no charging-port, speaker, fingerprint or button parts separately. The charger costs NPR 1,500–3,000 and the USB cable NPR 1,000–1,500.
- The "MainBoard" values for the V29e (2,500) and V27e (4,200) are implausibly low, probably data-entry errors on Vivo's side.
- The V80 and X500 Pro Max returned no data.
- An earlier click-scraping attempt returned mismatched rows. Only the endpoint data above is used.

#### B. Realme — official Nepal prices [NP], NPR (accessed 2026-12-11)
Source: [realme Nepal Spare Part Price](https://www.realme.com/np/support/spare-parts-price). The page notes: "The prices in the list are material cost and is for reference only."

| Model | Screen | Battery | Back cover | Mainboard | Sub-board (USB) | Rear main cam | Front cam | Speaker / Receiver | Fingerprint |
|---|---|---|---|---|---|---|---|---|---|
| 12 Pro+ 5G | 15,335 | n/l | 3,435 | 35,700 (12/256) | 1,530 (with USB); FPC USB 1,135 | 4,835 (tele 5,035) | 1,900 | 735 / 735 | 1,435 |
| 11 Pro+ 5G | 18,035 | 6,800 | 4,300 | 37,200 | 735 (no USB); FPC USB 3,100 | 8,000 | 1,900 | 700 / 700 | 1,200 |
| 11 Pro 5G | 16,035 | 6,600 | 4,200 | n/l | 700 (no USB); FPC USB 3,100 | 4,100 | 1,600 | 700 / 700 | 1,200 |
| 11 5G | 12,000 | 3,835 | 2,735 | 24,000 | 1,135 | 4,035 | 2,035 | 535 / 835 | 1,135 |
| GT 6T | 20,035 | n/l | 2,635 | 46,200 | 935; FPC USB 735 | 3,435 | 1,900 | 735 / 1,135 | 1,435 |
| GT Neo3 150W | 16,500 | n/l | 6,035 | 46,800 | FPC USB 1,835 | 7,735 | n/l | 800 / n/l | 1,835 |
| C63 | 4,935 | n/l | 1,035 | 9,535–12,600 | 640 | 1,635 | 735 | 735 / 835 | 535 |
| C55 | 4,000 | 3,500 | 1,200–2,300 | 13,200–17,000 | n/l | 3,000 | 1,000 | 300 / 600 | 900 |
| C53 | 4,535 | 3,000 | 1,235 | 11,399 | 735 | n/l | n/l | n/l | 1,100 |
| C51 | 4,535 | n/l | 1,235 | 8,699–9,000 | 735 | 2,200 | 835 | 300 / 300 | 1,100 |
| C35 | 7,000 | 3,000 | 1,700 | 14,000–18,000 | 700 | 4,000 | 1,100 | 600 / 600 | 900 |

Notes on the Realme data:
- Middle frames are listed separately on some models (C55: 900; C63: 635–735; 11 5G: 2,435).
- The Nepal list has **no realme 13/14/15/16 or P-series parts**, although the 15 Pro, 16 5G, P4 and C100 are sold.

#### C. Samsung — official India prices [IN→NPR] (accessed 2026-12-11)
Source: [Samsung India "Mobile Spare Part Cost"](https://www.samsung.com/in/support/spare-part-pricing-list-for-repair/). The data is embedded in the page as a JSON-like object.

Samsung's terms:
- "GST will be charged extra"; "prices are exclusive of Labor & other consumable".
- Prices are for "premium colour and maximum internal storage".
- "Screen component repair is available for select Galaxy devices."

Column meanings:
- "OLED only" is the screen-component repair price (main screen only, keeping the frame).
- "Frame" is the frame part.
- "Full display" is listed only for some models.
- The NPR column = INR × 1.18 × 1.6, rounded to the nearest 10. It excludes labour.

| Model | OLED only (INR) | Frame (INR) | Full display (INR) | **Display NPR (OLED+frame, or full)** | Back glass INR → NPR | Battery INR → NPR | Mainboard (max storage) INR → NPR |
|---|---|---|---|---|---|---|---|
| S25 Ultra | 19,590 | 6,740 | – | OLED only 36,990; with frame 49,710 | 3,850 → 7,270 | 3,570 → 6,740 | 59,970 (256 GB) → 113,220 |
| S25+ | 12,910 | 3,600 | – | 24,370 / 31,170 | 3,400 → 6,420 | 3,490 → 6,590 | 46,660 → 88,090 |
| S25 | 9,800 | 3,460 | – | 18,500 / 25,030 | 3,330 → 6,290 | 3,530 → 6,660 | 40,650 → 76,750 |
| S25 Edge | – | – | 19,900 | 37,570 | 2,830 → 5,340 | 1,920 → 3,620 | 41,120 → 77,630 |
| S25 FE | 5,530 | 3,590 | – | 10,440 / 17,220 | 2,100 → 3,960 | 2,380 → 4,490 | 28,210 → 53,260 |
| S24 Ultra | 16,710 | 8,880 | – | 31,550 / 48,310 | 3,260 → 6,150 | 3,160 → 5,970 | 50,640 (1 TB) → 95,610 |
| S24+ | 13,470 | 3,460 | – | 25,430 / 31,960 | 3,030 → 5,720 | 2,860 → 5,400 | 37,040 → 69,930 |
| S24 | 8,600 | 2,760 | – | 16,240 / 21,450 | 2,820 → 5,320 | 3,010 → 5,680 | 27,870 → 52,620 |
| S24 FE | 5,130 | 3,020 | – | 9,690 / 15,390 | 1,510 → 2,850 | 2,310 → 4,360 | 22,430 → 42,350 |
| S23 Ultra | 15,450 | 3,180 | 28,470 | 29,170 / 35,170 (full 53,750) | 3,470 → 6,550 | 2,760 → 5,210 | 47,240 → 89,190 |
| S23+ | 10,930 | 2,440 | 13,540 | 20,640 / 25,240 | 2,440 → 4,610 | 2,810 → 5,310 | 31,950 → 60,320 |
| S23 | 8,990 | 2,950 | 19,220 | 16,970 / 22,540 (full 36,290) | 2,520 → 4,760 | 2,930 → 5,530 | 46,480 → 87,750 |
| S23 FE | 5,290 | 3,110 | – | 9,990 / 15,860 | 1,500 → 2,830 | 1,900 → 3,590 | 18,350 → 34,640 |
| A56 5G | 4,970 | n/l | – | 9,380 | 1,170 → 2,210 | 1,540 → 2,910 | 28,960 → 54,680 |
| A55 5G | 5,400 | 3,320 | – | 10,200 / 16,460 | 1,180 → 2,230 | 1,790 → 3,380 | 15,180 → 28,660 |
| A36 5G | – | – | 8,410 | 15,880 | 1,560 → 2,950 | 1,800 → 3,400 | 13,400 → 25,300 |
| A35 5G | 5,390 | 2,350 | – | 10,180 / 14,610 | 1,310 → 2,470 | 1,800 → 3,400 | 22,340 → 42,180 |
| A25 | – | – | 4,570 | 8,630 | 600 → 1,130 | 900 → 1,700 | 9,900 → 18,690 |
| A15 5G | – | – | 3,370 | 6,360 | 650 → 1,230 | 1,580 → 2,980 | 21,940 → 41,420 |

Notes on the Samsung India data:
- The mainboard is often the most expensive part, frequently more than a used A-series phone is worth.
- The S26 series is also listed: S26 Ultra OLED 20,810 + frame 5,190 INR; S26 OLED 9,880 INR.
- Camera fields are present in the data but blank for these models.
- Samsung lists no charging-port, speaker or fingerprint prices.

**Samsung India "Screen Fix+" plan screen prices, INR incl. GST** — [Samsung India care pack page](https://www.samsung.com/in/care-pack/smartphones-care-pack/) (accessed 2026-12-11):

| Model | INR | NPR |
|---|---|---|
| S25 Ultra | 19,300 | 30,880 |
| S25 | 9,800 | 15,680 |
| S25 FE | 7,700 | 12,320 |
| S24 Ultra | 20,300 | 32,480 |
| S24 | 11,500 | 18,400 |
| S24 FE | 7,300 | 11,680 |
| S23 Ultra | 19,400 | 31,040 |
| S23 | 11,800 | 18,880 |
| S23 FE | 7,500 | 12,000 |

- These are plan prices for buyers of the Screen Fix+ care pack ("Any part apart from the screen would be charged separately").
- They are close to OLED-only × 1.18. For example, S24 Ultra: 16,710 × 1.18 = 19,718 vs. 20,300.
- An older Samsung India community reply put the S23 Ultra display at "Rs. 16,609 + 18% GST" plus service charge — [Samsung Community](https://r2.community.samsung.com/t5/Galaxy-S/How-much-Samsung-S23-ultra-display-cost-in-India/td-p/14868056).

#### D. Xiaomi / Redmi / POCO — official India prices [IN→NPR] (accessed 2026-12-11)
Source: [Xiaomi India Spare Part Prices](https://www.mi.com/in/support/spare-part-prices/), via the API `in-go.buy.mi.com/in/serviceplus/api/fos/public/v1/mi-store/spare-part?query=modelname:eq:<model>`. Each row has a creation date; most were created in Mar–Apr 2025, and later updates are noted.

NPR = INR × 1.6, with no GST added. Xiaomi India does not state whether GST or labour is included. Xiaomi Nepal (mi.com/np) has no parts lookup.

| Model (India SKU) | Display | Battery | Back cover | Mainboard (max) | Main/wide cam | Sub-board (charging) | Speaker | Fingerprint |
|---|---|---|---|---|---|---|---|---|
| Xiaomi 15 Ultra | 15,999 → **25,600** | 2,999 → 4,800 | 3,599 → 5,760 | 52,999 → 84,800 | 14,999 (assembly) → 24,000 | n/l | n/l | n/l |
| Xiaomi 15 | 9,999 → **16,000** | 1,999 → 3,200 | 2,999 → 4,800 | 37,999 → 60,800 | 1,499–2,699 | 1,199 → 1,920 | n/l | 699 → 1,120 |
| Xiaomi 14 Ultra | 14,999 → **24,000** | 2,599 → 4,160 | 1,999 → 3,200 | 41,999 → 67,200 | 15,999 → 25,600 | 499 → 800 | 489 → 780 | 999 → 1,600 |
| Xiaomi 14 | 8,999 → **14,400** | 1,459 → 2,330 | 3,999 (2,999 from Feb 2026) → 6,400/4,800 | 28,919 → 46,270 | 5,999 (3,799 from Feb 2026) | 1,999 → 3,200 | 399 → 640 | 499 → 800 |
| Xiaomi 14 CIVI | 6,999 → 11,200 | 1,099 → 1,760 | 1,999 → 3,200 | 23,999 → 38,400 | 1,949 → 3,120 | 799 → 1,280 | 399 → 640 | 249 → 400 |
| Redmi Note 14 Pro+ 5G | 5,299 → **8,480** | 1,499 → 2,400 | 799–1,099 → 1,280–1,760 | 18,599 → 29,760 | 1,699 → 2,720 | 499 → 800 | 99 → 160 | n/l |
| Redmi Note 14 Pro 5G | 4,999 → **8,000** | 999 → 1,600 | 799 → 1,280 | 13,599 → 21,760 | 1,499 → 2,400 | 299 → 480 | n/l | n/l |
| Redmi Note 14 5G | 3,199 → **5,120** | 899 → 1,440 | 699 → 1,120 | 10,999 → 17,600 | n/l | 899 → 1,440 | n/l | n/l |
| Redmi Note 13 Pro+ 5G | 5,999 → **9,600** | 1,499 → 2,400 | 1,199–2,449 → 1,920–3,920 | 19,999 → 32,000 | n/l | 699 → 1,120 | 199 → 320 | n/l |
| Redmi Note 13 Pro 5G | 3,999 ("LCD Module", although the phone is AMOLED) → **6,400** | 1,099 → 1,760 | 899 → 1,440 | 17,299 → 27,680 | 2,699 → 4,320 | 599 → 960 | n/l | n/l |
| Redmi Note 13 5G | 3,199 → **5,120** | 1,299 → 2,080 | 399 → 640 | 13,099 → 20,960 | n/l | 299 → 480 | n/l | 199 → 320 |
| POCO F7 | 7,999 → 12,800 | 1,999 → 3,200 | 1,999 → 3,200 | 20,199 → 32,320 | 1,399 → 2,240 | 499 → 800 | n/l | 199 → 320 |
| POCO X7 Pro | 5,999 → 9,600 | 1,599 → 2,560 | 1,099 → 1,760 | 17,999 → 28,800 | 1,399 → 2,240 | 499 → 800 | n/l | 199 → 320 |
| POCO X7 | 5,699 → 9,120 | 999 → 1,600 | 999 → 1,600 | 11,699 → 18,720 | 1,299 → 2,080 | 399 → 640 | 199 → 320 | 199 → 320 |
| POCO X6 Pro | 6,599 → 10,560 | 1,299 → 2,080 | 4,799 → 7,680 | 18,499 → 29,600 | 1,299 → 2,080 | 499 → 800 | 149 → 240 | 299 → 480 |
| POCO X6 5G | 4,199 → 6,720 | 1,099 → 1,760 | 799 → 1,280 | 11,249 → 18,000 | n/l | 499 → 800 | 99 → 160 | 299 → 480 |
| POCO M7 Pro 5G | 5,599 → 8,960 | 899 → 1,440 | 399 → 640 | 8,699 → 13,920 | 1,399 → 2,240 | 299 → 480 | 99 → 160 | 199 → 320 |
| POCO M6 Pro 5G | 1,999 → 3,200 | 699 → 1,120 | 499 → 800 | 6,999 → 11,200 | 899 → 1,440 | 299 → 480 | 99 → 160 | n/l |
| Redmi 15 5G | 3,999 → 6,400 | 1,799 → 2,880 | 1,499 → 2,400 | 8,299 → 13,280 | 699 → 1,120 | 299 → 480 | 99 → 160 | n/l |
| Redmi 14C 5G | 2,499 → 4,000 | 699 → 1,120 | 599 → 960 | 7,999 → 12,800 | 899 → 1,440 | n/l | n/l | 199 → 320 |
| Redmi 13 5G | 1,999 → 3,200 | 699 → 1,120 | 599 → 960 | 7,499 → 11,200 | n/l | 299 → 480 | n/l | 199 → 320 |

Notes on the Xiaomi India data:
- Volume key: INR 99 (NPR 160) on several models.
- No India rows exist for the Redmi Note 15 series, Redmi Note 14 SE or POCO F6.
- Nepal-market variants often differ from India SKUs. Nepal sells the RN13 Pro **4G**, and "the Redmi Note 13 Pro 5G is not available in Nepal officially" — [Gadgetbyte](https://www.gadgetbytenepal.com/xiaomi-redmi-note13-pro-4g-price-nepal/).

#### E. Google Pixel — India official estimator, all-in mail-in repair estimate [IN→NPR] (accessed 2026-12-11)
Source: [Google Store India Repair pricing guide](https://store.google.com/in/repair-cost-estimator?hl=en-IN). Google notes: "Final costs are confirmed after device inspection. Authorised service providers set their own fees."

Pixel 9 (other models could not be reliably selected in the tool):

| Fault | INR | NPR |
|---|---|---|
| Cracked screen | 12,118.60 | 19,390 |
| Frame or back cover | 11,115.60 | 17,780 |
| Battery | 4,059.20 | 6,490 |
| Audio | 3,056.20 | 4,890 |
| Button | 2,041.40 | 3,270 |
| Sensor | 2,041.40 | 3,270 |
| Rear camera | 14,136.40 | 22,620 |
| Front camera | 5,062.20 | 8,100 |
| Charging port damage | 43,353.20 | 69,370 (board-level / replacement pricing) |
| Liquid damage | 64,180.20 | 102,690 (effectively a device replacement) |

Other Pixel figures:
- Third-party India (unverified, 2025): Pixel 8 OEM screen INR 5,999 and Pixel 9 INR 13,499 — [Buzzmeeh](https://www.buzzmeeh.com/mobile-repair/google-pixel).
- Pixels are not officially sold in Nepal, so there is no Nepal service channel.

#### F. OnePlus 12/13
- No official India parts list was found.
- The only official figures are China prices: OnePlus 13 screen CNY 1,650, back panel CNY 390, battery CNY 199 — [Notebookcheck](https://www.notebookcheck.net/Here-s-how-much-it-costs-to-repair-the-OnePlus-13.912475.0.html). These come from a search snippet; the page was not fetched.
- OnePlus India's 180-day replacement plan for the 13 series covers hardware defects in the battery, motherboard, display and back cover — [GSMArena](https://www.gsmarena.com/oneplus_13_13r_free_180_day_replacement_india-news-66004.php).

#### G. Oppo Nepal
- [support.oppo.com/np/spare-parts-price](https://support.oppo.com/np/spare-parts-price/) is titled "Repair price inquiry"; "the maintenance fee is composed of the price of maintenance spare parts and labor costs."
- Its model list covers only the Reno3, R17 Pro, A83/A71/A52/A15/A12/A5s/A3s/A1K and F3–F19 Pro. No Reno 8–16 or A3/A5/A6 rows exist. Accessed 2026-12-11.
- Gadgetbyte says Oppo spare parts are "comparatively lower than Xiaomi and Samsung in Nepal" — [Gadgetbyte](https://gadgetbytenepal.com/oppo-service-centers-showroom-nepal). This is a dated 2020-era article.

#### H. Older Nepal "official" screen costs, Gadgetbyte, 18 Jun 2023 [NP]
Source: [Gadgetbyte Nepal](https://www.gadgetbytenepal.com/screen-replacement-cost-smartphones)

| Phone | New price NPR | Screen NPR | Screen as % of new price |
|---|---|---|---|
| Galaxy A33 | 42,999 | 8,700 | 20.2% |
| Vivo V27e | 41,999 | 9,000 | 21.4% |
| Redmi Note 11 Pro 5G | 38,499 | 10,800 | 28.1% |
| OnePlus Nord CE 2 | 48,999 | 16,500 | 33.7% |
| Realme 10 Pro+ | 45,999 | 16,000 | 34.8% |

- Cross-check: Vivo's current Nepal V27e display is NPR 10,600, versus 9,000 in 2023. That is about 18% higher over 3.5 years.

#### I. Kathmandu third-party (shop) prices [3P]
- **Universal Electronics Institute** (Pako, New Road), display price ranges. The page is undated (footer says 2018), so these are probably stale. Source: [mobiletraininginkathmandunepal.com](https://mobiletraininginkathmandunepal.com/mobile-accessories-wholesale-and-retail-shop-in-nepal/)
  - Samsung Galaxy: Rs 1,250–35,000
  - Xiaomi Redmi: Rs 1,599–15,000
  - Realme: Rs 1,599–15,000
  - Poco: Rs 10,499–25,000
- **MTS Lab, New Road** (TikTok): "Original Samsung S24 Ultra display replacement for Rs 6,999" — [TikTok discover page](https://www.tiktok.com/discover/screen-repair-price-in-nepal). This is a search snippet only, not verified. It is about one-fifth of Samsung's official OLED-only part price (~NPR 31,550), so it is almost certainly not a new genuine panel. It is likely refurbished, copy, or glass-only.
- **Redmi 9C display change** at a New Road shop: "starting price 1800" — same TikTok source, snippet only.
- **Sabko Phone** says screen, battery, charging-port and camera repairs are mostly done same day, but publishes no prices — [Sabko Phone](https://sabkophone.com/category/uncategorized).

### Inferences
- **Official Nepal parts are usually cheaper than Samsung's.** Vivo, Realme and Xiaomi-India mid-range displays cluster at NPR 5,000–18,000. Samsung's official S-series OLED parts are NPR 16,000–37,000 for the panel only, or up to about NPR 50,000 with frame, before labour. Samsung A-series parts are NPR 9,000–16,000.
- **Xiaomi India prices are unusually low** (for example, RN13 Pro 5G display INR 3,999 → NPR 6,400). They are likely subsidised or exclude labour and GST. For Nepal, add a buffer of about 20–40% until a Xiaomi Nepal quote is obtained. *(Inference.)*
- **Suggested default deductions by fault (NPR), from the official data above.** This is an inference for the buyback formula.

| Fault | Budget (Y, C, Redmi, A0x/A1x) | Mid (V, Note Pro, A3x/A5x, realme Number, POCO X) | Flagship (S Ultra, X Pro, Xiaomi 14/15, GT) |
|---|---|---|---|
| Display (original) | 3,500–6,500 | 8,000–18,000 | 25,000–50,000 |
| Back panel | 600–2,000 | 1,300–4,600 | 4,500–8,000 |
| Battery | 1,100–3,800 | 1,500–6,800 | 3,000–7,000 |
| Charging sub-board / USB FPC | 500–900 | 700–3,100 | 1,000–3,200 |
| Rear main camera | 900–2,000 | 2,000–8,000 | 6,000–25,000 |
| Front camera | 600–1,500 | 1,500–2,500 | 1,000–2,500 |
| Speaker / earpiece | 160–700 each | 300–1,100 each | 500–1,100 each |
| Fingerprint | 300–1,100 | 500–1,800 | 800–1,800 |
| Mainboard | 7,700–20,000 | 20,000–54,000 | 50,000–113,000 |

- **A mainboard fault means "buy as parts" or reject.** The mainboard usually costs more than the phone's used value.

### Gaps
- Samsung Nepal and Xiaomi Nepal publish no price lists. Real Nepal service-centre quotes, which add labour, VAT and import margins, were not obtained. Calling the Samsung New Road/Sundhara centres and a Xiaomi authorised centre would close this gap.
- There are no current Oppo Nepal prices for Reno 10–16 or A3–A6.
- No official prices exist for OnePlus 12/13 (India or Nepal), Pixel 8, or other Pixel 9 variants.
- Labour charges are not published by any brand. Vivo says inspection is free. Samsung India says its prices exclude labour.
- There are no separate official prices for Samsung charging ports, speakers, fingerprint sensors or cameras.
- Water-damage cleaning (ultrasonic) cost in Kathmandu: no source found. The only figure is Google's "liquid damage" estimate (≈ device replacement).
- Button costs: only Xiaomi India (volume key INR 99) and Google (INR 2,041) publish them.

---

## Q2. What is display replacement cost as a % of used value by tier? Is a cracked-screen phone worth buying?

### Takeaway
On official prices, a screen typically costs:
- **budget phones: ~20–40% of used value**
- **mid-range: ~20–40%**
- **Samsung S Ultra flagships: ~30–60%**
- **foldables' inner screens: 40–80%+**

A cracked flagship or foldable bought at a discount smaller than the official screen cost is a loss unless a cheaper non-original screen is used, and a non-original screen itself lowers resale value.

### Cited Findings
- A used phone in Nepal typically sells 30–50% below new — [Gadgetbyte buy guide](https://www.gadgetbytenepal.com/second-hand-mobile-in-nepal-buy-guide).
- Nepal new prices:
  - Galaxy S24 Ultra 12/256: NPR 159,999 (discounted from 185,000, Jan 2025; also listed at 159,999 in Apr 2026) — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-s24-ultra-price-nepal/)
  - Galaxy A55 8/256: NPR 62,999 — [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-a55-5g-price-nepal)
  - Redmi Note 13 Pro+ 8/256: NPR 44,999 — [Gadgetbyte](https://www.gadgetbytenepal.com/redmi-note-13-pro-plus-price-nepal)
  - Redmi Note 13 Pro 4G 8/256: NPR 34,999 at launch — [Techlekh](https://techlekh.com/redmi-note-13-pro-price-nepal/)
- 2023 Nepal official screen cost as a share of *new* price: 20–35% for mid-rangers — [Gadgetbyte, Jun 2023](https://www.gadgetbytenepal.com/screen-replacement-cost-smartphones).

**Worked ratios.** Used value is estimated as new price × 0.5–0.7, per the Gadgetbyte rule. Screen prices are the official figures above.

| Phone (tier) | New NPR | Est. used NPR | Official screen NPR | Screen % of used value |
|---|---|---|---|---|
| S24 Ultra (flagship) | 159,999 | 80,000–112,000 | 31,550 (OLED only) – 48,310 (with frame), plus labour | **28–60%** |
| A55 (mid) | 62,999 | 31,500–44,100 | 10,200 – 16,460 | **23–52%** |
| Redmi Note 13 Pro+ (mid) | 44,999 | 22,500–31,500 | ~9,600 (India-converted; add buffer) | **30–43%** |
| Vivo V40 (mid) | not sourced | – | 16,600 [NP] | Nepal new price not found |
| Vivo Y28 / realme C63 (budget) | not sourced (~NPR 20–25k class, unverified) | – | 5,300 / 4,935 [NP] | ~**25–40%** if used value is 12–20k (inference) |
| Z Fold6 inner (foldable) | not sourced | – | 73,160 (component) – 93,980 (full), plus labour | see Q4 |

### Inferences
- **Rule of thumb for the buyback tool:** deduct the official screen cost plus about 10% labour and handling buffer.
- **Flag phones as "parts / special handling" rather than repair-and-resell when:**
  - the screen deduction exceeds 50% of used value, which is common for older S Ultras and all foldables; or
  - the phone also has board or water damage.
- Budget phones have the smallest NPR deduction but a similar percentage, so a cracked budget phone has very little margin left after repair and handling time.

### Gaps
- No Nepal source publishes actual used-market prices for Android models such as the S24 Ultra, A55, V40 or RN13 Pro+. The used values above are estimates from the 30–50% rule.

---

## Q3. Does a copy or non-original display (OLED replaced by incell/TFT) reduce resale value, and by how much?

### Takeaway
Sources agree a non-original screen lowers value, but no Nepal source quantifies it.

### Cited Findings
- **Cashify (India, Nov 2026):** a replaced display "can lower phone resale value a little, but rarely by a huge amount". Authorised-service parts mean a smaller cut than generic panels, and hiding a repair leads to a downward revision at inspection. No numbers are given — [Cashify](https://www.cashify.in/replaced-your-phones-display-heres-what-it-could-do-to-resale-value) (via prior notes).
- **ecoATM blog (US):** trade-in services and resale buyers typically cut value by **20–40%** for a non-original screen — [ecoATM blog](https://blog.ecoatm.com/aftermarket-screen-phone-value/). This comes from a search snippet; the page was bot-blocked on fetch, so it is unverified.
- **What an incell screen is:** an LCD-based panel with a "much lower manufacturing cost", "commonly used as a budget screen replacement" — [Regeneration NZ](https://regeneration.co.nz/blogs/repair-guides-1/oled-vs-incell-vs-apple-genuine-iphone-screen).
- **Incell drawbacks:** contrast is weaker and AOD "becomes limited or unavailable" on these panels. Quality aftermarket OLED is positioned closer to original — search-result summary of reseller and repair guides, including [iFixit](https://www.ifixit.com/News/35826).
- **Kathmandu price gap:** shop "original" S24 Ultra screens are advertised at about NPR 7,000 versus about NPR 31,500 for Samsung's official OLED part. The shop part is therefore almost certainly not new-genuine — [TikTok snippet](https://www.tiktok.com/discover/screen-repair-price-in-nepal) and Samsung India data above.

### Inferences
- **Suggested penalty: 10–20% of used value for an aftermarket OLED, 20–35% for incell/TFT on a phone that shipped with AMOLED.**
  - Reasons: an incell panel breaks the in-display fingerprint sensor on most AMOLED phones (not sourced here), and loses AOD, black levels and brightness.
  - This penalty is applied on top of any defect deduction.
  - It is an inference from the 20–40% ecoATM range and Cashify's "rarely huge" view. Treat it as a placeholder until Nepal buyback data exists.
- **Checks for the buyback tool:**
  - Is the in-display fingerprint working?
  - Do blacks look grey or show a backlight glow?
  - Is AOD available?
  - Does the screen look thicker or have a bezel gap?
  - On Samsung, does the phone show a "non-genuine display" or similar warning? (Not sourced here; verify.)

### Gaps
- There is no Nepal or Hamrobazar evidence quantifying the price gap between phones with original and copy screens.
- No source separately quantifies OLED-aftermarket vs. incell penalties.

---

## Q4. Foldables: what does inner-screen damage cost, and what about the crease?

### Takeaway
Official India inner-screen prices convert to roughly the following, before labour:
- **Fold: NPR 67,000–116,000** (Fold7 full display NPR 116,320)
- **Flip: NPR 25,000–61,000**

That is enough to wipe out most of a used foldable's value. Cover screens and batteries are comparatively cheap.

### Cited Findings
Samsung India spare-part prices, INR ex-GST → NPR (×1.18 × 1.6), accessed 2026-12-11 — [Samsung India](https://www.samsung.com/in/support/spare-part-pricing-list-for-repair/):

| Model | Inner display full (INR → NPR) | Inner "screen component repair" (INR → NPR) | Cover screen (INR → NPR) | Back glass → NPR | Battery → NPR |
|---|---|---|---|---|---|
| Z Fold7 | 61,610 → 116,320 | 37,534 → 70,860 | 11,620 → 21,940 | 8,420 | 6,040 |
| Z Fold6 | 49,780 → 93,980 | 38,748 → 73,160 | 10,600 → 20,010 | 8,630 | 3,360 |
| Z Fold5 | 48,160 → 90,930 | 35,617 → 67,240 | 6,420 → 12,120 | 4,760 | 2,950 |
| Z Fold4 | 46,420 → 87,640 | 41,042 → 77,490 | 6,450 → 12,180 | 4,760 | 1,790 |
| Z Flip7 | 32,370 → 61,110 | 22,092 → 41,710 | 9,390 → 17,730 | 4,640 | 3,980 |
| Z Flip7 FE | 21,900 → 41,350 | 13,191 → 24,900 | 4,640 → 8,760 | 1,760 | 2,950 |
| Z Flip6 | 22,950 → 43,330 | 21,568 → 40,720 | 8,120 → 15,330 | 4,060 | 4,100 |
| Z Flip5 | 26,740 → 50,490 | 16,080 → 30,360 | 5,510 → 10,400 | 2,550 | 3,400 |
| Z Flip4 | 31,180 → 58,870 | 23,808 → 44,950 | 4,430 → 8,360 | 2,870 | 1,720 |

Additional foldable figures:
- **Samsung India Screen Fix+ (incl. GST)** — [Samsung India](https://www.samsung.com/in/care-pack/smartphones-care-pack/):
  - Fold7 main INR 62,300 (NPR 99,680); sub/cover INR 10,300
  - Fold6 main INR 57,300 (NPR 91,680)
  - Flip7 main INR 33,100 (NPR 52,960); cover INR 7,600
- **US benchmarks:** Z Fold 8 inner screen $579, Fold 8 Ultra $639, Flip 8 $359 — [Notebookcheck](https://www.notebookcheck.net/Here-s-what-you-ll-pay-to-fix-a-cracked-Galaxy-Z-Fold-8-screen.1370442.0.html) (search snippet). One India source lists the Fold 8 Ultra inner display at Rs 59,670 and the outer at Rs 40,560 — [TelecomTalk](https://telecomtalk.info/samsunggalaxyzfold8ultra-repair-cost-for-india-explained/1012997/) (snippet).
- **Nepal:** no Nepal foldable repair price was found. The Z Fold 7 is officially sold in Nepal — [Gadgetbyte](https://gadgetbytenepal.com/samsung-galaxy-z-fold-7-price-nepal/) (price not extracted).

### Inferences
- The **crease itself is normal and not repairable.** Grade it cosmetically: a visible crease on a newer model, or a deepened crease, is a 5–10% deduction (inference).
- **Lifted or bubbling inner screen protectors, dead lines along the fold, or a non-folding hinge** should be priced at the inner-display cost. Treat them as "major defect" or "parts" given the size of that cost.
- A cracked **cover** screen is a moderate deduction: NPR 8,000–22,000.

### Gaps
- No source gave the cost of replacing only the inner pre-installed screen protector (Samsung often does this at service centres) or hinge repair costs in Nepal or India.
- Nepal Fold/Flip new and used prices were not retrieved, so inner-screen cost as a % of used value could not be computed directly.
