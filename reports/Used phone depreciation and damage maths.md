# Price trade-ins from age curves and repair bills

Mobizilla can price any used phone with one auditable chain. Start with the phone's **Nepal launch price**. Multiply by an **age-retention percentage for its brand tier**, a **storage factor**, a **brand buy ratio** and a **cosmetic grade**. Then **subtract the shop's own Kathmandu repair cost (plus a 10% buffer) for each fixable fault**, and **floor the result at a parts value**. Measured against Nepal launch prices, Kathmandu asking prices give these retention figures:

- **iPhones:** about **83% (Pro Max) and 76% (base) at 12-15 months, 60-66% at 24, 47-49% at 36, 36-40% at 48 and 33-36% at 60**. That tracks US marketplace resale and runs 1.13-1.27 times Apple's US trade-in values.
- **Samsung S Ultra:** about **78 / 64 / 54 / 37%** at 12 / 24 / 36 / 48 months.
- **Galaxy A3x/A5x:** about **78 / 70 / 56 / 40%**.
- **Redmi Note Pro and OnePlus:** in between.
- **Foldables, Pixels, Xiaomi flagships, Vivo/Oppo/Realme and Infinix/Tecno/itel:** they lose value fastest, and most have the thinnest resale markets in Kathmandu.

The big step drops are:

- the September iPhone launch: **−10 to −20%** on trade-in values.
- official Nepal price cuts at a successor's launch: **−13.5% on the S24 Ultra, −29% on the Z Flip6**.

In 2026 the opposite happened: memory-shortage price hikes of **+5 to +34%** propped up used values.

On damage, Western and Indian buyback programmes do not itemise deductions. They gate phones into tiers:

- cosmetic wear costs about 11-16%.
- any crack, display fault, battery below 80% or broken function drops a flagship to about **45-57% of top price** in the UK.
- a cracked Galaxy S in the US keeps **25-37%**, and a faulty budget phone about **15%**.

A Kathmandu shop that repairs in-house can do better: it can deduct what the fix actually costs. That runs from **Rs 5,000-15,000 for an iPhone battery** and **Rs 15,000-50,000 for a genuine-grade iPhone screen** to **Rs 32,000-49,000 for a Galaxy S24 Ultra screen** at Samsung's official part prices.

The worked examples below put this into practice. The method yields:

- **Rs 76,000** for an iPhone 15 Pro Max with light scratches and 82% battery
- **Rs 22,000** for an iPhone 13 with a cracked back
- **Rs 22,000-40,500** for a Galaxy S24 Ultra with a cracked screen, depending on which screen part Mobizilla can source
- **Rs 18,000-21,500** for a Redmi Note 14 Pro with no box

Most curve values rest on asking prices, not completed sales, and many repair costs are converted from India or US prices. Every number below is therefore tagged by source, and the final section lists the data Mobizilla must collect to replace the estimates.

**Source tags used throughout:**

- **[NP]**: Nepal evidence (a Nepal price, listing or official figure).
- **[IN]**: India benchmark, converted at the fixed peg of INR 1 = NPR 1.6.
- **[GL]**: US/UK benchmark. USD is converted at about NPR 148; the Nepal Rastra Bank selling rate was 148.73 on 11 Dec 2026 ([NRB](https://nrb.org.np/forex/)).
- **[EST]**: this report's own estimate or synthesis.

## iPhones keep about half their Nepal launch price after three years

The cleanest Nepal evidence comes from dividing Gadgetbyte's December 2026 used-price estimates (midpoints of listing ranges, with no storage or battery split) by each model's original Nepal launch price. The results:

- **17 Pro Max: 83.3% at about 15 months.** The 17 Pro is at 80.3% and the base 17 at 76.2%.
- **16 Pro Max: 64.5%, and iPhone 16: 59.0%, at about 27 months.**
- **15 Pro Max: 46.0%, and iPhone 15: 47.6%, at about 39 months.**
- **14 Pro Max: 39.0% at about 51 months.**
- **13 Pro Max: 36.9%, and iPhone 13: 34.4%, at about 63 months.**

([Gadgetbyte used iPhone prices](https://www.gadgetbytenepal.com/second-hand-iphone-price-nepal); launch prices from [Techlekh](https://techlekh.com/iphone-15-pro-max-price-nepal), [Gadgetbyte](https://www.gadgetbytenepal.com/iphone-14-pro-max-price-nepal/) and [Onlinekhabar](https://english.onlinekhabar.com/iphone-15-and-iphone-15-plus.html)).

This Nepal curve sits within about 2-6 points of US Swappa resale prices. Swappa's October 2026 averages give:

- 16 Pro Max: 62.7% of US launch price at 25 months
- iPhone 15: 48.3% at 36 months
- iPhone 14: 35.5% at 48 months
- iPhone 13: 30.7% at 60 months

([Swappa](https://swappa.com/blog/?p=2598)). The Nepal curve runs **1.13-1.27 times Apple's US trade-in percentages**. After the September 2026 update, those were 50.9% for a 24-month-old 16 Pro Max, 37.9% for a 36-month-old 15 Pro Max, 32.8% for a 48-month-old 14 Pro Max and 29.1% for a 60-month-old 13 Pro Max ([9to5Mac](https://9to5mac.com/2026/09/09/apple-updates-trade-in-values-following-surprise-and-shine-event-lowers-iphone-payouts/)). India lands in the same place. Cashify's top offer for a 15 Pro Max 256GB, **₹68,930 (NPR 110,288 [IN])**, sits inside Gadgetbyte's Rs 95,000-120,000 Nepal range ([Cashify](https://www.cashify.in/sell-old-mobile-phone/used-apple-iphone-15-pro-max-8-gb-256-gb)).

The practical lesson is to calibrate on resale (retail) value, then derive the buy price from it. Trade-in data exaggerates early losses. SellCell's 40-vendor data shows an iPhone 15 losing **48.2% of its trade-in value in 12 months** ([SellCell](https://www.sellcell.com/blog/is-the-iphone-still-king-of-value-retention/)). Retail resale over the same period loses only about 17-25%. The 25-40% collapse in the first weeks is a dealer-channel artefact, not what a Kathmandu customer pays for a used phone.

Tier matters most at the two ends of a phone's life:

- **Year one:** the Pro Max holds best. In the UK, the 17 Pro Max lost 37.25% of trade-in value in year one, against 40.69% for the base 17 and **60.41% for the iPhone Air** ([Compare and Recycle](https://www.compareandrecycle.co.uk/blog/september-iphone-price-changes)).
- **Years two and three:** base, Pro and Pro Max sit roughly level.
- **Year four onward:** the Pro Max pulls ahead again. At 48 months on Apple US trade-in, it keeps 32.8% against 24.4% for the base model ([9to5Mac](https://9to5mac.com/2026/09/09/apple-updates-trade-in-values-following-surprise-and-shine-event-lowers-iphone-payouts/)).
- **Plus, mini and "e" models** trail throughout. The 16e kept 45.1% of US launch price at about 19 months.

Storage is worth less used than new. US Swappa sales of the 16 Pro gave **+10.2% for 256GB, +18.0% for 512GB and +31.4% for 1TB** over the 128GB price. Buyers repaid only **61%, 36% and 38%** of Apple's new-price storage premium ([Swappa](https://swappa.com/prices/apple-iphone-16-pro)). In the UK, first-year losses rise with capacity, from 48.45% (128GB) to 59.45% (1TB) on the 16 Pro ([Compare and Recycle](https://www.compareandrecycle.co.uk/blog/september-iphone-price-changes)). Nepal has no storage-split used data at all. Many higher-storage variants were never sold officially there, so the storage factor in the method below is an estimate.

The depreciation path is a staircase, not a smooth slope:

- **The September launch is the main step.** Around the September 2025 launch, UK trade-in values fell **21.85% for the iPhone 15 range and 14.15% for the 16 range** ([Compare and Recycle](https://www.compareandrecycle.co.uk/blog/september-iphone-price-changes)). Apple cut its own trade-in values by a typical **10-15%** on 9 September 2026, including **−15.3% on the 16 Pro Max** ([9to5Mac](https://9to5mac.com/2026/09/09/apple-updates-trade-in-values-following-surprise-and-shine-event-lowers-iphone-payouts/)). For the 17 launch, SellCell found that **92.6% of tracked models lost value between announcement and release** ([MacRumors](https://macrumors.com/2026/08/25/iphone-trade-in-values-slide-ahead-of-launch)).
- **Between Septembers, values barely move.** The iPhone 16 lost only **1.26%** of UK trade-in value from September 2025 to September 2026.
- **Nepal's official price changes add their own steps.** The 15 Pro Max 256GB fell from **Rs 233,500 to Rs 205,999 (−11.8%)** in January 2025 ([Techlekh](https://techlekh.com/iphone-15-pro-max-price-nepal)). The 14 Plus was cut by Rs 16,000 three months after launch ([Techlekh](https://techlekh.com/apple-iphone-14-plus-price-nepal/)). The iPhone 16 128GB swung from Rs 152,500 to Rs 141,499, then Rs 146,599, then **Rs 165,099** in December 2026 ([Techlekh](https://techlekh.com/apple-iphone-16-price-nepal/); [Gadgetbyte](https://gadgetbytenepal.com/apple-iphone-price-nepal/)).
- **2026 was unusual.** Apple raised US prices on the 17 and 16 by $100 and discontinued the 17 Pro and Pro Max rather than cutting them ([Cult of Mac](https://www.cultofmac.com/news/price-hikes-hit-iphone-17-and-more)). Nepali coverage projected a **13% rise** in smartphone prices driven by memory costs ([Ekantipur](https://ekantipur.com/technology/2026/07/28/en/the-global-ai-race-has-made-the-gadget-market-more-expensive-with-smartphone-prices-projected-to-increase-by-13-percent-32-10.html)). That is why the 17 series sits at or above the curve.
- **The end of iOS support is not a separate step.** No source quantified one, so the method treats it as part of the year-six tail.
- **Seasonality is small.** The September step and the arrival of new stock coincide with Dashain and Tihar. Sabko Phone adds **2.5%** to valuations during Dashain ([Sabko Phone](https://sabkophone.com/dashain-offer-sell-exchange-used-phone-nepal/)). Dashain 2026 retail demand was weak because of the price rises ([Ekantipur](https://ekantipur.com/business/2026/10/18/en/dashain-not-affected-smartphone-retail-market-30-19.html)).

## Android value follows brand liquidity, and Nepal shop prices sit far above trade-in

Three datasets agree on the shape of Android depreciation and disagree sharply on its level. All three show a steep drop in the first 3-6 months, a flatter middle, then a steady 8-12 points a year after month 24.

- **UK/US trade-in (lowest).** Samsung keeps **37-46% at 12 months and about 27% at 24**. Google keeps **36% and 26%**. Foldables keep **30-34% and 22%** ([Compare and Recycle annual report](https://www.compareandrecycle.co.uk/blog/annual-phone-depreciation-report); [SellCell](https://www.sellcell.com/blog/foldable-phone-depreciation-vs-standard-phones/)).
- **India, Cashify's maximum "get up to" buyback quotes (middle).** The S25 Ultra keeps **50% at 22 months** and the S24 Ultra **48% at 35 months** ([Cashify S24 Ultra](https://www.cashify.in/sell-old-mobile-phone/used-samsung-galaxy-s24-ultra)).
- **Kathmandu shop asking prices (highest).** The S25 Ultra 256GB was listed at **71-72% of its Rs 184,999 launch price** at 15-19 months ([Sabko Phone](https://sabkophone.com/product/galaxy-s25-ultra-3/); [Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-s25-ultra-price-nepal/)). The S24 Ultra was listed at **54-57%** at 32-34 months ([Sabko Phone](https://sabkophone.com/product/galaxy-s24-ultra-2/)).

Nepal retail runs 10-25 points above Indian buyback and 25-40 points above Western trade-in. Part of the gap is the retail margin, and part is that 2026 price hikes lifted the whole used market.

Within Samsung, Nepal's evidence breaks from the global ranking. In Kathmandu, base and FE models hold value better in percentage terms than the Ultra:

- **S25:** 79-82% of launch price at 16-20 months.
- **S24 FE:** 72% at 22 months.
- **Galaxy A55:** 67-75% at 27-31 months.
- **Galaxy A56:** 70-86% at 17-20 months.

([Sabko Phone S25](https://sabkophone.com/product/galaxy-s25/); [Sabko S24 FE](https://sabkophone.com/product/galaxy-s24-fe-price-in-nepal-3/); [Sabko A55](https://sabkophone.com/product/galaxy-a55-price-in-nepal/)). The likely reason is that the Ultra's high launch price was cut hard at its successor's launch. Foldables are the weakest Samsung tier: the **Z Fold7 sits at 58-60% at 15 months, the Fold6 at 51-60% at 23-28 months and the Flip6 at 52% at 29 months** ([Sabko Fold7](https://sabkophone.com/product/galaxy-z-fold7-2/); [Nayapurano Fold6](https://nayapurano.shop/products/samsung-galaxy-z-fold6-12gb-256gb-crafted-black); [Sabko Flip6](https://sabkophone.com/product/galaxy-z-flip-6/)). The S25 Edge behaves like a foldable, losing **71% in its first UK year** ([Compare and Recycle](https://www.compareandrecycle.co.uk/blog/annual-phone-depreciation-report)).

Outside Samsung, only a few Nepal anchors exist:

- **Redmi Note 14 Pro and Pro+:** listed at **72-84% of launch price at 17-23 months** ([Sabko Note 14 Pro+](https://sabkophone.com/product/redmi-note-14-pro-2/); [Sabko Note 14 Pro](https://sabkophone.com/product/redmi-note-14-pro/)).
- **OnePlus 15:** 76% at about 10 months. **OnePlus 15R:** 82% at 7 months ([Sabko OnePlus 15](https://sabkophone.com/product/oneplus-15/)).
- **Pixel 9 Pro Fold:** a grey import with no official Nepal channel. It sold for 42% of its reference price at 26 months ([Nayapurano](https://nayapurano.shop/products/preloved-google-pixel-9-pro-fold-obsidian-black)).

Indian buyback fills the gaps:

- Redmi Note 14 Pro: **63% at 24 months**.
- Vivo V40: **55% at 28 months**.
- OnePlus 13: **57% at 23 months**.
- Pixel 8: **32%** and Pixel 8 Pro **28%** at 38 months.
- Honor 200: **31% at 29 months**.
- Tecno Spark 20 Pro: **47% at 29 months**.

(Cashify sell pages, e.g. [Redmi Note 13](https://www.cashify.in/sell-old-mobile-phone/used-xiaomi-redmi-note-13-5g-6-gb-128-gb).) These "up to" snapshots contradict Cashify's own article, which says Xiaomi-family phones keep only 15-30% after two years ([Cashify](https://www.cashify.in/understanding-device-depreciation-curves-across-smartphone-brands)). The snapshots reflect best-case quotes inflated by the 2026 memory shortage, so the curves below sit between the two.

Liquidity is the hidden variable. About 50 of Sabko Phone's roughly 70 Android listings are Samsung. Sabko lists no Oppo, Realme, Tecno or itel units at all ([Sabko sitemap](https://sabkophone.com/product-sitemap.xml)). Grey imports such as Pixels, Xiaomi flagships and some OnePlus models also resell worse than MDMS-registered official stock ([Gadgetbyte](https://www.gadgetbytenepal.com/second-hand-mobile-in-nepal-buy-guide)). That is why the buy ratio below varies by brand, and not just the curve.

Android step drops in Nepal come mostly from official price cuts when the successor arrives:

- **S24 Ultra:** cut from Rs 184,999 to **Rs 159,999 (−13.5%)** at the S25 launch ([Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-s24-ultra-price-nepal/)). Its used asks now sit at **63-66% of the cut price but only 54-57% of the launch price**, which shows buyers anchor to the cut.
- **Z Flip6:** cut **29%**, from Rs 139,999 to Rs 99,999 ([Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-z-flip-6-price-nepal/)).
- **Z Fold6:** a flat Rs 50,000 discount ([Gadgetbyte](https://www.gadgetbytenepal.com/samsung-galaxy-z-fold-6-price-nepal/)).
- **OnePlus 12 16/512:** dropped from Rs 141,999 to Rs 99,999 before discontinuation ([Gadgetbyte](https://www.gadgetbytenepal.com/oneplus-12-price-nepal/)).
- **Redmi:** festive cuts are trivial, such as **Rs 1,000** on the Note 14 at Dashain ([ShareSansar](https://www.sharesansar.com/index.php/newsdetail/xiaomi-nepal-unveils-festive-price-drop-on-redmi-note-14-series-2025-10-09)).

Successors arrive on a regular schedule: Galaxy S in February, Z in July-August, A5x in March, Redmi Note in January.

2026 reversed the usual direction. Gadgetbyte's lists show memory-driven hikes on:

| Model | Hike |
|---|---|
| Galaxy A07 | +34% |
| Galaxy A17 5G | +22% |
| Galaxy A37 | +15% |
| Galaxy A57 | +14% |
| Galaxy S26 Ultra | +5.6% |
| OnePlus 15 | +12% |
| Infinix Note 60 | +20% |
| Poco X8 Pro Max | +13% |

([Gadgetbyte Samsung list](https://www.gadgetbytenepal.com/samsung-mobiles-price-nepal/); [OnePlus list](https://www.gadgetbytenepal.com/oneplus-mobiles-price-nepal/)). Some used asks now exceed 85% of launch, such as the **A36 at 89-95%** ([Sabko A36](https://sabkophone.com/product/galaxy-a36-4/)). The method therefore caps used value against the current new price.

Two expected drivers turn out to matter little:

- **Storage on flagships.** Cashify pays only **+0.9% for a 512GB S24 Ultra** and less for the 1TB. Mid-range phones gain 4-15% per step, and RAM matters on budget phones: a Realme C65 8/128 is worth **83% more** than the 4/64. Nepal shop asks for the S25 Ultra (256GB / 512GB / 1TB at Rs 131,000 / 141,000 / 169,000) roughly mirror the launch premiums ([Sabko](https://sabkophone.com/product/galaxy-s25-ultra-2/)).
- **Software-support promises.** They barely register in year one. The Pixel 8, the first with a seven-year promise, lost **67.7%** of UK trade-in value in its first year, against 58% for the Pixel 7 ([Compare and Recycle](https://www.compareandrecycle.co.uk/blog/google-pixel-depreciation-report)).

## Buyback programmes price damage by tier; a repair shop can price it by the bill

No professional buyer publishes an itemised deduction list. They sort phones into a few tiers, and the worst defect sets the tier. A second defect costs nothing extra once a phone is in "Faulty". The tiers come out as follows:

| Programme | Model | Top tier | Mid tier | Heavy wear | Faulty/cracked |
|---|---|---|---|---|---|
| Envirofone (UK) [GL] | iPhone 15 128GB | 100% | 85.7% | – | 57.1% |
| Envirofone (UK) [GL] | iPhone 13 128GB | 100% | 83.9% | – | 51.6% |
| Envirofone (UK) [GL] | Galaxy S24 128GB | 100% | 84.8% | – | 52.2% |
| Envirofone (UK) [GL] | Galaxy A55 128GB | 100% | 60.0% | – | 15.0% |
| SellCell (US) [GL] | iPhone 13 | 100% | 89.2% | 67.2% | 50.6% |
| BankMyCell (US), cracked vs good [GL] | S24 Ultra / S25 Ultra / S20 / Z Flip3 | 100% | – | – | 32.4% / 35.7% / 13.9% / 10.0% |

Sources: [Envirofone iPhone 15](https://www.envirofone.com/en-gb/sell/apple/iphone-15/trade), [Envirofone iPhone 13](https://www.envirofone.com/en-gb/sell/apple/iphone-13/trade), [Envirofone S24](https://www.envirofone.com/en-gb/sell/samsung/galaxy-s24/trade), [Envirofone A55](https://www.envirofone.com/en-gb/sell/samsung/galaxy-a55-5g/trade), [SellCell](https://www.sellcell.com/iphone-13/), [BankMyCell](https://www.bankmycell.com/blog/can-you-trade-in-a-samsung-phone-with-a-cracked-screen).

The ladder implies the following costs for each kind of defect:

- **Cosmetic wear:** light scratches cost **11-16%** on flagships. Heavy scratches and dents cost about **33%**. Budget phones fall much harder, to **60% for mere "Fair" wear**.
- **Faulty tier, triggered by any one of:** a cracked front or back, screen lines, burn-in or dead pixels, touch faults, battery health below 80%, non-working Face ID or Touch ID, camera, speaker, microphone or port faults, and water damage. On a flagship this costs **43-55%**.
- **Older and cheaper models lose a larger share when cracked.** The S20 keeps 13.9% against 35.7% for the S25 Ultra, because a crack is a roughly fixed repair cost against a shrinking base price.
- **Network lock:** Envirofone deducts about **10%**.
- **Missing box:** Cashify asks about original papers, and an Indian recommerce app's example deducts **5%** ([Team Tweaks](https://www.teamtweaks.com/case-studies/recommerce-app-cashipe)).
- **Locked phones are refused everywhere.** That covers iCloud, Google FRP and account locks, and barred, lost or stolen IMEIs ([Back Market](https://help.backmarket.com/hc/en-us/articles/360010535160-How-do-I-sell-my-device-through-BuyBack-); [Google Store](https://support.google.com/store/answer/13968585?hl=en)).

Tiers suit a mail-in buyer that does not want to fit batteries. They are wrong for a Kathmandu shop with a repair desk:

- **Batteries.** SellCell treats an iPhone 13 with battery below 80% as Faulty, a **43-49% cut**. A battery for that phone costs about **Rs 4,500 [NP]** at an independent Kathmandu shop ([Nepal Apple Support](https://www.nepalapplesupport.com/shop/product/iphone-13-original-battery-lxSFmA)). Merokalam's Nepali buyer guide puts the fair deduction for iPhone battery health below 85% at **Rs 5,000-10,000**, which matches local repair costs ([Merokalam](https://merokalam.com/blog/iphone-price-nepal/)). In Nepal, deductions already follow repair cost. Mobizilla should make that explicit.
- **Kathmandu repair bands.** The repair data gives these ranges for iPhones:

| Part | Cost range | Sources |
|---|---|---|
| Genuine-grade "original" screen | **Rs 15,000 (iPhone 11) to Rs 40,000-55,000 (14 and 16 Pro Max)** [NP] | [Nepal Apple Support](https://nepalapplesupport.com/shop/product/iphone-14-pro-max-original-display-WzN2x7); [Mobizilla blog](https://mymobizilla.com/blog/original-apple-iPhone-15-pro-max-screen-replacement-display-price-in-nepal) |
| Copy or compatible screen | Rs 6,000-35,000 [NP] | [Sabko Phone](https://sabkophone.com/product/iphone-14-pro-max-display-price-in-nepal/) |
| Battery | Rs 4,000-15,000 [NP] | [WEfixit Nepal](https://www.wefixitnepal.com/) |
| Back glass | **Rs 3,000-13,000 by laser removal** [NP] | — |
| Camera or Face ID work | from Rs 10,000 [NP] | — |

- **Apple's official prices are the upper benchmark.** Back glass on the 12, 13 and 14 Pro means a whole rear enclosure at **Rs 44,000-117,000 converted [GL/IN]**. That is why Kathmandu shops use laser removal instead ([trackit Apple price aggregator](https://apple-parts.trackit.co.in/us/mobile/back-glass-price-list/)).
- **Official Android part prices are public.** Vivo Nepal and Realme Nepal publish NPR lists ([Vivo Nepal](https://www.vivo.com/np/support/spareManagement); [Realme Nepal](https://www.realme.com/np/support/spare-parts-price)). Samsung and Xiaomi publish only Indian lists. Converted with 18% GST, the **S24 Ultra screen costs Rs 31,550 for the OLED alone or Rs 48,310 with frame [IN]**, before labour ([Samsung India](https://www.samsung.com/in/support/spare-part-pricing-list-for-repair/)). The Redmi Note 14 Pro display costs about **Rs 8,000 [IN]** ([Xiaomi India](https://www.mi.com/in/support/spare-part-prices/)).
- **Foldable inner screens cost Rs 67,000-116,000 [IN]**, enough to wipe out most of a used Fold's value.
- **Free screen cover on new iPhones.** iPhone 16 and 17 units bought from Nepali retailers came with **two free screen replacements within two years**, so check the bill before deducting for a crack ([Gadgetbyte](https://www.gadgetbytenepal.com/iphone-16-price-nepal/); [Raj8](https://raj8.com.np/phone-screen-repair-cost-in-nepal/)).

Non-genuine parts reduce value beyond their repair cost:

- **On iPhones, Settings › General › About shows each part's history.** "Unknown" means non-genuine, unverified or modified. "Used" means a genuine part from another iPhone. Apple states that an Unknown part "might affect the device's trade-in value" ([Apple](https://support.apple.com/en-us/102658)).
- **Non-genuine displays** can break True Tone and ambient-light behaviour and cause touch faults ([Apple](https://support.apple.com/en-us/103256)).
- **An unverified battery** makes the battery-health reading unreliable, which removes the buyer's main check ([Apple](https://support.apple.com/en-by/103269)).
- **Resale haircuts for a non-original screen** range from **10-30%** ([makaiteetum](https://makaiteetum.com/en/genuine-vs-aftermarket-iphone-screen/)) to **20-40%** ([ecoATM](https://blog.ecoatm.com/aftermarket-screen-phone-value/), an interested party). Cashify says the cut is "rarely by a huge amount" when authorised parts were used ([Cashify](https://www.cashify.in/replaced-your-phones-display-heres-what-it-could-do-to-resale-value)).
- **On Android**, an LCD-based incell panel fitted to an AMOLED phone loses contrast and always-on display ([Regeneration NZ](https://regeneration.co.nz/blogs/repair-guides-1/oled-vs-incell-vs-apple-genuine-iphone-screen)).
- **Kathmandu "original" screen prices that look too low are probably not genuine.** An S24 Ultra "original" screen advertised at Rs 6,999 cannot be a genuine new panel when Samsung's own part costs about Rs 31,550.

Multiple defects are therefore best combined as a hybrid:

1. **The worst defect decides the route:** sellable, repair-then-sell, parts-only, or reject.
2. **Repair costs add up within the repair route**, so two faults cost more than one.
3. **Value penalties for things a repair cannot fully restore** multiply: non-genuine parts, dead Face ID, missing box or bill.
4. **The result is floored at the phone's parts value.** UK buyers effectively apply this floor through their single Faulty price. MoneySupermarket's buyer only accepts broken phones that are "economically repairable" ([MoneySupermarket](https://www.moneysupermarket.com/sell-my-phone/basket/sell-my-phone-apple-iphone-13-128gb-unlocked-working/)).

Water and logic-board damage have no stable repair price anywhere:

- Apple charges **$799-899 (Rs 118,000-133,000 [GL])** for "other damage" on a 17 Pro Max ([ithinkdiff](https://www.ithinkdiff.com/iphone-17-repair-costs-screen-battery/)).
- Google's India estimator prices liquid damage on a Pixel 9 at **Rs 102,690 [IN]** ([Google Store India](https://store.google.com/in/repair-cost-estimator?hl=en-IN)).

These faults belong in reject or parts-only.

## Mobizilla's quote: curve value, buy ratio and grade, minus the repair bill

### The formula

```
1  P0  = Nepal launch price of the BASE storage variant (official channel)
2  A   = age in months
         (iPhone: from the September global launch; Android: from the Nepal launch month)
3  R   = retention % from Table 1 or 2, linear interpolation between columns
4  Vc  = P0 × R × S × I
         S = storage factor, I = new-price index
         Cap: Vc ≤ 0.90 × current official new price of the same model,
              or of its same-tier successor if the model is no longer sold
5  V   = Vc, or the live market median when enough data exists
         (flag for review if the two differ by more than 15%)
6  V'  = V × (1 − p1) × (1 − p2) × …
         value penalties: non-genuine parts, dead Face ID, missing box or bill,
         Android software support ended
7  X   = b × G × V' − 1.10 × ΣC
         b = brand buy ratio, G = cosmetic grade multiplier,
         C = Kathmandu repair cost of each fixable fault, battery band included
8  Offer = max(X, F)
         F = f × b × V (parts floor), applied only if no rejection rule fires
         If 1.10 × ΣC > 0.40 × b × G × V' → route to staff review (parts or repair decision)
         Check (G × V' − 1.10 × ΣC − Offer) ≥ Rs 2,500; if not, lower the offer or decline
         Round DOWN to the nearest Rs 500
   Exchange offer = Offer + exchange bonus (shown as a separate line)
```

**Why this structure [EST].**

- **Value penalties multiply.** They shrink what the phone will resell for.
- **Repair costs subtract after the buy ratio.** They are cash the shop spends, so they should not be scaled down by the margin.
- **The 10% buffer** covers labour, failed parts and retest time.
- **The 40% review trigger** adapts Raj8's Nepali rule of thumb: repairs under 25% of resale value make sense, and at 40% or more, replacement should be considered ([Raj8](https://raj8.com.np/phone-screen-repair-cost-in-nepal/)).
- **The Rs 2,500 minimum margin** stops the formula from buying cheap phones at a loss.

### Table 1: iPhone retention, % of Nepal launch price (base storage, Grade A, battery ≥ 85%, asking level)

| Age (months) | Pro Max | Pro | Base | Plus / mini / e | Air |
|---|---|---|---|---|---|
| 3 | 90 | 88 | 84 | 78 | 75 |
| 6 | 87 | 85 | 81 | 75 | 72 |
| 12 | 83 | 80 | 76 | 70 | 68 |
| 18 | 74 | 72 | 68 | 63 | 60 |
| 24 | 66 | 64 | 60 | 56 | Plus × 0.95 |
| 36 | 49 | 47 | 47 | 42 | Plus × 0.95 |
| 48 | 40 | 37 | 36 | 34 | Plus × 0.95 |
| 60 | 36 | 33 | 33 | 30 | Plus × 0.95 |

**Basis:**

- **[NP]** 12-60 months: Gadgetbyte December 2026 ratios at 15, 27, 39, 51 and 63 months, and Hamrobazar's 15 Pro Max at 77% at 12 months.
- **[GL]** 3-6 months: SellCell 10-week and 145-day data, scaled by the Nepal-to-trade-in ratio.
- **[EST]** Interpolation, the Air column (provisional) and the Plus/mini/e column.
- **Beyond 60 months [EST]:** subtract 0.5 point per month, with a minimum of 15%, and review manually.

### Table 2: Android retention, % of Nepal launch price (base variant, Grade A, battery normal, asking level)

| Tier | 3 | 6 | 12 | 18 | 24 | 36 | 48 | 60 | Nepal anchors |
|---|---|---|---|---|---|---|---|---|---|
| Samsung S Ultra | 90 | 85 | 78 | 71 | 64 | 54 | 37 | 27 | S25U 71-72% at 15-19 mo; S24U 54-57% at 32-34; S23U 34-40% at 44-46 |
| Samsung S base / + / FE | 88 | 83 | 78 | 73 | 67 | 54 | 38 | 26 | S25 79-82% at 16-20; S24 FE 72% at 22; S24 61-63% at 31 |
| Samsung Z Fold / Flip, S Edge | 78 | 72 | 64 | 59 | 55 | 42 | 28 | 18 | Fold7 58-60% at 15; Fold6 51-60% at 23-28; Flip6 52% at 29 |
| Samsung A3x / A5x | 88 | 84 | 78 | 75 | 70 | 56 | 40 | 28 | A56 70-86% at 17-20; A55 67-75% at 27-31 |
| Samsung A0x / A1x / M | 85 | 80 | 72 | 66 | 60 | 47 | 33 | 22 | none (India A15-A17 51-61% at 16-35) |
| Redmi Note (all) | 87 | 83 | 77 | 72 | 67 | 51 | 35 | 24 | Note 14 Pro/Pro+ 72-84% at 17-23; Note 15 4G 78% < 12 |
| Poco | 80 | 74 | 65 | 59 | 53 | 40 | 28 | 18 | Poco F5/F6 ~50-67% (estimate source) |
| OnePlus (number and R) | 86 | 81 | 73 | 66 | 59 | 48 | 36 | 25 | OP15 76% at ~10; OP15R 82% at ~7 |
| Xiaomi flagship (13-17) | 75 | 67 | 56 | 49 | 43 | 31 | 20 | 12 | none (India Xiaomi 17 53% at 9) |
| Vivo V/X, Oppo Reno/Find, Realme number/GT, Honor number | 80 | 73 | 63 | 56 | 50 | 39 | 28 | 18 | Honor 600 76% < 9 |
| Vivo Y, Oppo A/F, Realme C/Narzo, Honor X, Redmi A/C/number | 76 | 69 | 59 | 52 | 46 | 34 | 23 | 14 | Oppo A3x 58% at ~12 |
| Google Pixel (grey only) | 75 | 68 | 58 | 51 | 45 | 33 | 22 | 14 | Pixel 9 Pro Fold 42% at ~26 |
| Infinix / Tecno / itel | 72 | 64 | 52 | 45 | 38 | 26 | 15 | 8 | Infinix GT 30 Pro 76-89% < 12 (one gaming model) |

**Basis:**

- **[NP]** Anchors from Sabko Phone, Nayapurano and Hamrobazar asks, divided by Gadgetbyte or NepaliTelecom launch prices.
- **[IN]/[GL]** The curve shapes come from Cashify, Compare and Recycle and SellCell.
- **[EST]** All 3-month and 60-month values, and every tier without a Nepal anchor.
- **Two rows were raised from the research draft [EST].** The Samsung S base/FE row and the Redmi Note row went up by 3-7 points, because Nepal shop asks and Indian buyback maxima both sit above the draft values.
- **The Huawei row is blank:** there is no data, so quote these manually.
- **Grey imports have no Nepal launch price.** Use P0 = India launch price × 1.6, or US price × 148 × 1.10 where the phone did not launch in India [EST].

### Storage factor, new-price index and event rules

**Storage factor [EST]:** S = 1 + k × (P0 of the variant ÷ P0 of the base − 1). The value of k depends on age and tier:

| Phone | k | Evidence the estimate rests on |
|---|---|---|
| Any phone, ≤ 24 months | 0.6 | US Swappa buyers repay 22-61% of the storage premium [GL]; Nepal S25 Ultra asks repay about 90-100% [NP] |
| Any phone, 25-48 months | 0.45 | – |
| Any phone, over 48 months | 0.3 | – |
| Budget phones with ≤ 6GB RAM | 0.8 | Realme C65 RAM premium [IN] |

Example: a 15 Pro Max 512GB at 39 months has S = 1 + 0.45 × (271,500 ÷ 233,500 − 1) = **1.073**.

**New-price index [EST]:** I = 1 + 0.5 × (current official price ÷ P0 − 1). The index has three limits:

- **Use it only when the model is still officially sold** and its price has moved more than 5%.
- **Clamp it between 0.90 and 1.10.**
- **Ignore the routine cut at a successor's launch**, because the curves already contain it. Apply it to hikes and to unusual cuts larger than 15%.

Examples: the iPhone 16 128GB has gone from Rs 152,500 to Rs 165,099 [NP], so I = 1.041. The Galaxy A56 has gone from Rs 65,999 to Rs 71,999 [NP], so I = 1.045.

**Live market override [EST]:**

- **When to switch.** When Mobizilla has at least 5 of its own sales, or at least 10 clean Kathmandu listings, for the model in the last 30 days, set V to their median. Exclude grey and sealed units.
- **Why it matters.** This also captures the September and successor-launch steps in real time.
- **Ask versus sale.** Swappa list prices run **8-9% above sale prices** ([Swappa](https://swappa.com/prices/apple-iphone-16-pro)) [GL]. Keep the anchor at asking level, because the buy ratios below were calibrated against asks.

**Seasonal option.** Add +2.5% to buy offers during Dashain and Tihar, matching Sabko [NP]. A −2% retail adjustment during the December-January lull is an unsourced estimate [EST].

### Table 3: Buy ratio b by brand (share of retail value paid for a clean phone)

| Brand / tier | b | Basis |
|---|---|---|
| iPhone (all tiers) | 0.84 | [NP] Kathmandu dealers offered 0.85-0.88 of an owner's own ask ([Gadgetbyte](https://gadgetbytenepal.com/secondhand-phones-marketplace-nepal/)); [EST] set slightly lower for warranty and refurbishment |
| Samsung S / S Ultra / FE | 0.80 | [EST] fast movers |
| Samsung A3x / A5x | 0.78 | [EST] |
| Samsung Z Fold / Flip, S Edge | 0.72 | [EST] high repair risk, slower sale |
| Samsung A0x / A1x / M | 0.72 | [EST] |
| Redmi Note, OnePlus | 0.76 | [EST] semi-liquid |
| Poco, Xiaomi flagship, Vivo, Oppo, Realme, Honor | 0.70 | [EST] illiquid in Kathmandu shop stock |
| Google Pixel (grey) | 0.65 | [EST] no official channel, unstable depreciation |
| Infinix, Tecno, itel | 0.62 | [EST]; decline online quotes where b × V < Rs 8,000 |
| Huawei (no Google services) | manual | no data |

### Table 4: Cosmetic grades and multiplier G

Grade only the parts that will not be replaced. If the screen is being replaced, the front glass does not count toward the grade.

| Grade | Definition (inspect without case, under direct light) | Flagship (iPhone, Galaxy S/Z, OnePlus, Pixel, Xiaomi flagship) | Mid-range (A3x/A5x, Redmi Note, Poco, Vivo V, Oppo Reno, Realme number) | Budget (A0x/A1x, Vivo Y, Oppo A, Realme C, Infinix/Tecno/itel) |
|---|---|---|---|---|
| A, Like new | No marks visible at arm's length | 1.00 | 1.00 | 1.00 |
| B, Good | Light hairline scratches or scuffs not noticeable from about 20 cm; no dents | 0.93 | 0.91 | 0.88 |
| C, Fair | Visible scratches, a scratch that catches a fingernail, small dents, engraving; glass intact | 0.85 | 0.80 | 0.72 |
| D, Worn | Heavy scratches, several dents, worn frame; not bent, glass intact | 0.70 | 0.63 | 0.55 |

**Basis:**

- **[GL]** Envirofone's Fair tier pays 84-86% of top for flagships and 60% for an A55. SellCell pays 89% for Good and 67% for Poor. Samsung Canada uses the "fingernail" test for a severe scratch ([Samsung CA](https://www.samsung.com/ca/trade-in/diagnostic)).
- **[EST]** The multipliers themselves.
- **Bent or crushed phones are rejected**, not graded D.

### Table 5: Value penalties p (multiply V by 1 − p)

| Condition | p | Basis |
|---|---|---|
| iPhone display shows "Unknown" (non-genuine), iPhone 11-14 base/Plus | 15% | [GL] 10-40% resale haircut; [EST] value. Cap the rupee impact at the genuine screen cost in Table 6 |
| iPhone display "Unknown", 14 Pro and later | 20% | as above |
| iPhone battery "Unknown" or "Unable to verify" | 0%, but charge the full battery cost C (health reading unreliable) | [GL] Apple; [EST] |
| Genuine part marked "Used" | 3% | [EST]; Gadgetbyte says "Used" is not automatically a problem [NP] |
| iPhone camera "Unknown" | 5% | [EST] |
| Android aftermarket OLED screen | 15% | [GL] ecoATM, Cashify; [EST] |
| Android incell/TFT screen on an AMOLED phone | 25% (in-display fingerprint usually lost) | [GL]; [EST] |
| Face ID dead (iPhone) | 30%, minimum Rs 10,000 | [NP] Face ID work "from Rs 10,000"; [GL] Faulty tier −45%; [EST] |
| Board-level repair disclosed | 10%, plus shorter resale warranty | [EST]; Sabko asks about board repair [NP] |
| Mild OLED burn-in visible only on a full-white/grey test | 8% (if visible in normal use, use the screen cost instead) | [EST] |
| Foldable: deepened crease or lifting inner protector | 7% | [EST] 5-10% |
| Missing box | 2.5%, minimum Rs 500, maximum Rs 3,000 | [GL/IN] 5% recommerce example; [EST] |
| Missing bill, with seller ID and MDMS-registered IMEI | 3%, maximum Rs 5,000 | [EST]; on iPhone 16/17 this also voids the free-screen claim [NP] |
| Missing original charger, only where one shipped in the box | Flat Rs 500 (budget) / Rs 1,000 (others) | [NP] Vivo official chargers cost Rs 1,500-3,000 |
| Android with OS/security updates ended | 7% | [EST] 5-10% |

### Table 6: iPhone repair costs C (NPR, before the 1.10 buffer)

| Model | Screen (genuine-grade) | Battery | Back glass | Rear camera | Charging port |
|---|---|---|---|---|---|
| 11 | 15,000 [NP] | 5,000 [NP] | 4,000 [NP 3,000] | 7,000 [EST] | 4,500 [IN] |
| 12 / 12 mini | 16,000 [EST; NP copy 9,000] | 5,000 [NP 4,000-8,000] | 4,000 [NP] | 7,000 [EST] | 4,500 [IN] |
| 12 Pro / 12 Pro Max | 18,000 / 20,000 [EST] | 6,000 [EST] | 4,000 [NP] | 9,000 [EST] | 4,500 [IN] |
| 13 / 13 mini | 25,000 [NP 25-30k] | 5,000 [NP 4,500] | 8,000 [NP 9,500+; IN 4,800] | 7,000 [IN 5,520 + margin] | 4,500 [IN 4,800] |
| 13 Pro | 28,000 [IN 27,200] | 6,000 [NP 5,500] | 8,000 [NP] | 9,000 [EST] | 5,000 [IN] |
| 13 Pro Max | 30,000 [NP 29-40k] | 6,500 [EST] | 8,000 [NP] | 9,000 [EST] | 5,000 [IN] |
| 14 / 14 Plus | 27,000 / 32,000 [NP 25-30k; EST] | 9,000 [EST; NP 12,200+ at one shop] | 8,000 [NP] | 10,000 [NP "from 10k"] | 5,000 [IN] |
| 14 Pro / 14 Pro Max | 35,000 / 40,000 [EST / NP] | 12,000 [EST] | 8,000 [NP 4-8k] | 12,000 [EST] | 5,000 [IN] |
| 15 / 15 Plus | 35,000 / 38,000 [NP 35k+; EST] | 10,000 [EST] | 12,000 [NP 13,000+] | 10,000 [NP] | 7,000 [IN 7,200] |
| 15 Pro / 15 Pro Max | 40,000 / 42,000 [EST / NP] | 12,000 [NP] | 12,000 [IN 11,200] | 14,000 [IN 11,200 + margin] | 7,000 [IN] |
| 16 / 16 Plus / 16e | 33,000 / 38,000 / 27,000 [GL × 0.8] | 12,000 [GL × 0.8] | 10,000 [NP 8-12k] | 10,000 [EST] | 7,000 [IN] |
| 16 Pro / 16 Pro Max | 42,000 / 50,000 [NP] | 14,000 [GL × 0.8] | 12,000 [EST] | 14,000 [EST] | 7,000 [IN] |
| 17 / Air | 40,000 [GL × 0.8] | 12,000 [GL × 0.8] | 12,000 [EST] | 10,000 [EST] | 7,000 [IN] |
| 17 Pro / 17 Pro Max | 45,000 / 50,000 [GL × 0.8-0.9] | 14,000 [GL × 0.8] | 13,000 [EST] | 14,000 [EST] | 7,000 [IN] |

**Small iPhone parts, all models:**

| Part | Cost C (NPR) | Source |
|---|---|---|
| Front camera | 5,000 | [IN] 3,200-4,000 + margin |
| Loudspeaker | 4,000 | [IN] 3,200-4,000 |
| Earpiece | 4,500 | [IN] 4,000-4,480 |
| Microphone | 3,500 | [IN] 3,200 |
| Each button | 3,500 | [IN] 3,200 |
| Camera lens glass only | 2,000 | [EST] |
| Housing/frame swap | 11,000 | [IN] 6,400-11,680 |

**Notes on Table 6:**

- **"Genuine-grade"** means the Kathmandu "original" or OEM-pull price, not an Apple-channel part. Apple's converted prices run **Rs 41,000-69,000** for screens and **Rs 13,000-21,000** for batteries [GL/IN].
- **Front and back both cracked (iPhone 16/17): use 0.87 × (screen + back glass).** This matches Apple's 17 Pro Max bundle, $469 against $538 for the two repairs separately [GL].
- **iPhone 16 and 17 units bought officially in Nepal**, with a valid bill and warranty, inside two years: replace the screen deduction with **Rs 1,500 handling [EST]**.

**Battery bands (iPhone):**

| Battery health | Deduction | Basis |
|---|---|---|
| 90% or more | 0 | [NP] Gadgetbyte's ≥ 85% benchmark |
| 85-89% | 0.35 × C | [EST] |
| 80-84% | 0.70 × C | [EST] |
| Below 80%, or "Service" | 1.00 × C | [EST] |

The 85-89% and 80-84% bands land inside Merokalam's Rs 5,000-10,000 range [NP].

### Table 7: Android repair costs C by tier (NPR, before the 1.10 buffer)

| Tier | Battery | Back panel | Charging port / sub-board | Rear main camera | Front camera | Speaker or mic (each) | Fingerprint |
|---|---|---|---|---|---|---|---|
| Samsung S Ultra / Z | 7,500 [IN 5,970-6,740 + labour] | 7,500 [IN 6,150-7,270]; Fold 9,600 [IN] | 3,500 [EST] | 15,000 [EST] | 3,000 [EST] | 2,000 [EST] | 4,000 [EST, ultrasonic] |
| Samsung S base / + / FE | 6,500 / FE 5,000 [IN] | 6,500 / FE 4,000 [IN] | 3,000 [EST] | 8,000 [EST] | 2,500 [EST] | 1,500 [EST] | 3,000 [EST] |
| Samsung A3x / A5x | 4,000 [IN 2,910-3,400 + labour] | 3,000 [IN 2,210-2,950] | 1,500 [EST] | 4,000 [EST] | 2,000 [EST] | 1,000 [EST] | 1,500 [EST] |
| Samsung A0x / A1x / M | 2,700 [IN] | 1,500 [IN] | 1,000 [NP generic 800-2,000] | 2,000 [EST] | 1,200 [EST] | 800 [EST] | 1,000 [EST] |
| Vivo V / X | 4,300 [NP 3,700-4,300] | 4,600 / X 7,900 [NP] | 1,500 [EST] | 6,400 / X 14,200 [NP] | 2,500 [NP] | 1,000 [EST] | 1,500 [EST] |
| Vivo Y, Oppo A, Realme C | 3,500 [NP 2,600-3,700] | 2,000 [NP] | 1,000 [NP 640-735 + labour] | 2,000 [NP] | 1,200 [NP] | 800 [NP 300-835] | 1,200 [NP 535-1,100] |
| Realme number/GT, Oppo Reno | 7,000 [NP 6,600-6,800] | 4,500 [NP 2,635-6,035] | 2,500 [NP 735-3,100] | 8,000 [NP 3,435-8,000] | 2,500 [NP] | 1,000 [NP] | 2,000 [NP 1,135-1,835] |
| Redmi Note, Poco X/M | 3,000 [IN × 1.3] | 2,000 [IN × 1.3] | 1,000 [IN 480-1,440] | 3,500 [IN 2,240-4,320] | 1,500 [EST] | 500 [IN] | 800 [IN] |
| Xiaomi flagship, Poco F | 6,000 [IN × 1.3] | 7,000 [IN × 1.3] | 4,000 [IN × 1.3] | 8,000; Ultra 32,000 [IN] | 2,500 [EST] | 1,000 [IN] | 1,500 [IN] |
| OnePlus | 6,000 [EST] | 5,000 [EST] | 3,000 [EST] | 10,000 [EST] | 2,500 [EST] | 1,500 [EST] | 2,500 [EST] |
| Pixel | 6,500 [IN official] | 17,800 [IN official] | 5,000 [EST third-party; official is board-level, Rs 69,370 IN] | 22,600 [IN] | 8,100 [IN] | 4,900 [IN] | 3,300 [IN] |
| Infinix / Tecno / itel | 2,500 [EST] | 1,500 [EST] | 800 [EST] | 1,500 [EST] | 1,000 [EST] | 600 [EST] | 800 [EST] |

**Android screen costs C (NPR, part + labour, before the buffer).** Samsung prices include 18% GST plus Rs 1,000 of labour [EST]. Xiaomi prices carry a 30% buffer [EST]. Vivo prices are part-only, because inspection is free in Nepal [NP]. Realme prices include Rs 500 of labour [EST].

| Model | Screen cost C | Source |
|---|---|---|
| Galaxy S25 Ultra | 50,700 with frame / 38,000 OLED-only | [IN] |
| Galaxy S24 Ultra | 49,300 / 32,550 | [IN] |
| Galaxy S23 Ultra | 36,200 / 30,200 | [IN] |
| Galaxy S25 / S24 | 26,000 / 22,450 | [IN] |
| Galaxy S25 FE / S24 FE | 18,200 / 16,400 | [IN] |
| Galaxy A56 / A55 | 10,400 / 17,460 | [IN] |
| Galaxy A36 / A35 | 16,900 / 15,600 | [IN] |
| Galaxy A25 / A15 | 9,600 / 7,400 | [IN] |
| Z Fold7 / Fold6 inner | 117,300 / 95,000 (cover screen 21,000-23,000) | [IN] |
| Z Flip7 / Flip6 inner | 62,100 / 44,300 (cover screen 16,300-18,700) | [IN] |
| Redmi Note 14 Pro / 14 Pro+ / 13 Pro+ | 10,400 / 11,000 / 12,500 | [IN × 1.3] |
| Poco X7 Pro / F7 | 12,500 / 16,600 | [IN × 1.3] |
| Xiaomi 15 / 15 Ultra | 20,800 / 33,300 | [IN × 1.3] |
| Vivo V60 / V50 / V40 | 16,300 / 16,300 / 16,600 | [NP] |
| Vivo X300 Pro / X200 Pro | 38,900 / 37,100 | [NP] |
| Vivo Y400 / Y28 / Y29 | 8,000 / 5,300 / 4,200 | [NP] |
| Realme 12 Pro+ / 11 Pro+ / C63 / C55 | 15,800 / 18,500 / 5,400 / 4,500 | [NP] |
| Pixel 9 | 19,400 | [IN official estimator, all-in] |
| OnePlus flagship / R / Nord | 30,000 / 18,000 / 16,500 | [EST] / [EST] / [NP, 2023] |
| Infinix / Tecno / itel | 3,000-6,000; GT/Note models 8,000 | [EST] |

**Which Samsung screen price to use.** Use the "with frame" price unless Mobizilla confirms that Samsung Nepal or its supplier does screen-only (OLED) repair. Samsung India offers it on select models [IN].

**Android battery bands [EST]:**

| Battery state | Deduction |
|---|---|
| Built-in diagnostic normal and the phone is ≤ 24 months old | 0 |
| 25-36 months old with no diagnostic available | 0.35 × C |
| Diagnostic shows weak, fast drain, or older than 36 months without a diagnostic | 1.00 × C |
| Swollen battery | Reject |

**Screen faults cost the same as a crack.** Lines, green tint, dead pixels, touch faults and burn-in visible in normal use all mean "screen cost C". A mainboard fault means parts-only.

### Combining defects, the parts floor, and the review trigger

**How defects combine:**

- **Repair costs add up.**
- **Value penalties multiply.**
- **Nothing is counted twice.** A replaced screen also fixes front scratches, burn-in and touch faults. Fitting a genuine screen removes the "Unknown display" penalty, so charge whichever is cheaper: the penalty or the genuine screen cost.

**The parts floor** is F = f × b × V. It applies only when the phone powers on, is unlocked, has a registered IMEI and has no liquid damage:

| Segment | f | Benchmark it is set below |
|---|---|---|
| iPhone ≤ 48 months | 0.35 | [GL] Envirofone/SellCell Faulty = 45-57% of top |
| iPhone > 48 months | 0.25 | [GL] iPhone 13 Faulty 45-52% |
| Galaxy S/Z ≤ 24 months | 0.25 | [GL] BankMyCell cracked 30-36%; Fold7 54% |
| Galaxy S/Z > 24 months, Pixel, OnePlus, Xiaomi flagship | 0.15 | [GL] S22 28%, S21 25%, S20 14% |
| Mid-range Android | 0.12 | [GL] A55 Faulty 15% |
| Budget, or any phone over 60 months | 0.08 | [GL] Z Flip3 10%; decline online quotes where b × V < Rs 8,000 |

**Why the floors sit below the benchmarks [EST].** A floor has to hold for phones with several defects at once, not just one.

**Review trigger.** When 1.10 × ΣC exceeds 40% of b × G × V', staff decide between repair-and-resell and parts. The offer is still the formula output (or the floor, if higher), so the customer sees the same number either way.

### Table 8: Rejection rules (offer Rs 0, shown before the questionnaire)

| Condition | Action | Basis |
|---|---|---|
| iCloud/Activation Lock, Google FRP or any account lock on | Reject | [GL] Back Market, Google, Envirofone |
| IMEI blacklisted or reported lost on MDMS (dial *#06#; check every IMEI at mdms.nta.gov.np/public) | Reject | [NP] NTA MDMS ([NepaliTelecom](https://www.nepalitelecom.com/nta-mobile-device-management-mdms)) |
| IMEI unregistered on MDMS (grey phone) | Reject by default. If the grey-registration portal is confirmed open, deduct the fee instead: Rs 10,000 (iPhone or ≥ Rs 1 lakh) / Rs 3,000 (Android < Rs 1 lakh) | [NP] fees per NepaliTelecom; portal status unverified |
| IMEI does not match the bill or box; seller cannot unlock the phone or show government ID | Reject | [NP] police guidance, Gadgetbyte checks |
| Carrier-locked phone that will not accept Nepali SIMs | Reject | [GL] Envirofone −10% for locks; [EST] reject because the phone is unusable in Nepal |
| Swollen battery | Reject (safety); parts-only at staff discretion | [GL] Samsung CA, Google |
| Bent or crushed frame | Reject or parts-only | [GL] Samsung CA, MoneySupermarket |
| Liquid damage (red indicators, corrosion) or confirmed board fault | Manual parts quote ≤ 0.5 × F, or reject | [GL] Apple "other damage" Rs 118-133k; Pixel liquid Rs 102,690 [IN] |
| Will not power on | Manual parts quote only | [GL] Envirofone, MoneySupermarket |

### Worked examples (December 2026)

**1. iPhone 15 Pro Max 256GB: light scratches (Grade B), battery 82%, all parts genuine, box and bill present.**

| Step | Working |
|---|---|
| Launch price P0 | Rs 233,500 [NP] |
| Age A | September 2023 to December 2026 = 39 months |
| Retention R | 49 − (9 × 3/12) = 46.75% (Table 1, Pro Max) |
| Curve value V | 233,500 × 0.4675 = **Rs 109,161** |
| Factors | S = 1; I = 1 (the model is no longer sold officially) |
| Buy ratio and grade | b = 0.84; G = 0.93 → 109,161 × 0.84 × 0.93 = Rs 85,277 |
| Battery deduction | 80-84% band: 0.70 × 12,000 = 8,400 × 1.10 = Rs 9,240 |
| X | 85,277 − 9,240 = 76,037 |
| **Offer** | **Rs 76,000** |

- **Cross-checks.** Gadgetbyte's Nepal range for this model is Rs 95,000-120,000 [NP]. Cashify India's top offer converts to Rs 110,288 [IN]. The battery deduction sits inside Merokalam's Rs 5,000-10,000 [NP].
- **Margin.** After a Rs 12,000 battery swap and a Grade B resale at Rs 101,520, gross margin is about 13%. If Mobizilla always swaps batteries in this band, set the band to 1.00 × C.

**2. iPhone 13 128GB: cracked back glass, otherwise Grade B, battery 86%, no box, bill present.**

| Step | Working |
|---|---|
| Launch price P0 | Rs 137,990 [NP] |
| Age A | September 2021 to December 2026 = 63 months |
| Retention R | 33 − (3 × 0.5) = 31.5% (Table 1, base, past 60 months) |
| Curve value V | **Rs 43,467** |
| Missing box | 2.5% = Rs 1,087 (inside the Rs 500-3,000 band) → V' = Rs 42,380 |
| Buy ratio and grade | b = 0.84; G = 0.93 (graded on the body, ignoring the back glass being replaced) → Rs 33,107 |
| Battery deduction | 85-89% band: 0.35 × 5,000 × 1.10 = Rs 1,925 |
| Back glass | 8,000 × 1.10 = Rs 8,800 |
| X | 33,107 − 1,925 − 8,800 = 22,382 |
| **Offer** | **Rs 22,000** |

- **Review and floor.** Deductions total 32% of b × G × V', so no review is triggered. The floor is 0.25 × 0.84 × 43,467 = Rs 9,128, so it does not bind.
- **Benchmark.** The offer is about 60% of the clean-phone top buy price, against Envirofone's 46-52% Faulty tier [GL]. A cracked back costs much less to fix by laser in Kathmandu than through Apple's whole-enclosure repair.
- **Market check.** Gadgetbyte's Nepal range is Rs 40,000-55,000 [NP]. The curve value sits slightly below its midpoint.

**3. Samsung Galaxy S24 Ultra 12/256: cracked screen with touch working, Grade B body, battery normal, box and bill present.**

| Step | Working |
|---|---|
| Launch price P0 | Rs 184,999 [NP] |
| Age A | February 2024 to December 2026 = 34 months |
| Retention R | 64 − (10 × 10/12) = 55.67% (Table 2, S Ultra) |
| Curve value V | **Rs 102,983** |
| Factors | S = 1; I = 1 (the Rs 159,999 cut was the routine successor cut, already in the curve) |
| Buy ratio and grade | b = 0.80; G = 0.93 → Rs 76,619 |
| Route A, Samsung screen with frame | (48,310 + 1,000) × 1.10 = Rs 54,241 → X = 22,378 → **Rs 22,000** |
| Route B, OLED-only component repair (if available) | (31,550 + 1,000) × 1.10 = Rs 35,805 → X = 40,814 → **Rs 40,500** |

- **Market check.** Sabko lists this model at Rs 99,999-104,999 [NP].
- **Benchmarks.** Route A keeps 27% of the clean top buy price and Route B keeps 49%. BankMyCell's cracked S24 Ultra keeps 32.4% [GL] and Envirofone's Faulty S24 keeps 52% [GL], so the two routes bracket the benchmarks.
- **Review and floor.** Both routes trigger staff review, because deductions exceed 40%. The floor is 0.15 × 0.80 × 102,983 = Rs 12,358, so it does not bind.
- **The main open question.** The gap between Rs 22,000 and Rs 40,500 is the strongest reason to get a Samsung Nepal screen quote.

**4. Redmi Note 14 Pro 5G 8/256: good condition (Grade B), battery normal, bill and charger present, no box.**

| Step | Working |
|---|---|
| Launch price P0 | Rs 39,999 [NP] ([NepaliTelecom](https://www.nepalitelecom.com/redmi-note-14-series-price-in-nepal)) |
| Age A | January 2025 to December 2026 = 23 months |
| Retention R | 72 − (5 × 5/6) = 67.83% (Table 2, Redmi Note) |
| Curve value V | **Rs 27,133** |
| Missing box | 2.5% → V' = Rs 26,454 |
| Buy ratio and grade | b = 0.76; G = 0.91 (mid-range B) → Rs 18,296 |
| **Offer** | **Rs 18,000** |

- **Margin check.** Grade B resale of about Rs 24,070, minus Rs 18,000, leaves Rs 6,070. That passes the Rs 2,500 minimum.
- **Live-anchor version.** Suppose Mobizilla's live anchor equals Sabko's Rs 32,499 ask [NP]. Then V' = 31,687 → × 0.76 × 0.91 = **Rs 21,500**. The 20% gap to the curve value would flag the model for review.
- **India check.** Cashify India's best-case buyback, ₹15,680, converts to Rs 25,088 [IN]. That suggests the curve is conservative for this model.

**5. iPhone 16 Pro Max 256GB: screen replaced with a part showing "Unknown", Grade A, battery 88%, box present, no bill.**

| Step | Working |
|---|---|
| Launch price P0 | Rs 232,500 [NP] |
| Age A | 27 months |
| Retention R | 66 − (17 × 3/12) = 61.75% |
| Curve value V | **Rs 143,569** |
| Market check | Gadgetbyte range Rs 135,000-165,000 [NP] |
| Unknown display | p = 20% = Rs 28,714, which is below the Rs 50,000 genuine screen cost, so keep it |
| No bill | 3% = Rs 4,307 |
| V' | 143,569 × 0.80 × 0.97 = Rs 111,410 |
| Buy ratio and grade | b = 0.84; G = 1.00 → Rs 93,585 |
| Battery deduction | 85-89% band: 0.35 × 14,000 × 1.10 = Rs 5,390 |
| X | 88,195 |
| **Offer** | **Rs 88,000** |

**6. Galaxy A55 8/256: cracked screen, weak battery, Grade C body.**

| Step | Working |
|---|---|
| Launch price P0 | Rs 62,999 [NP] |
| Age A | 33 months |
| Retention R | 70 − (14 × 9/12) = 59.5% |
| Curve value V | **Rs 37,484** |
| Market check | Sabko ask Rs 46,999 and Hamrobazar Rs 41,999 [NP] suggest the curve is conservative |
| Buy ratio and grade | b = 0.78; G = 0.80 → Rs 23,390 |
| Screen (with frame) | (16,460 + 1,000) × 1.10 = Rs 19,206 |
| Battery | 4,000 × 1.10 = Rs 4,400 |
| X | −216 |
| **Offer** | **Floor: 0.12 × 0.78 × 37,484 = Rs 3,500** (parts route) |

- **If OLED-only repair is available:** 10,200 + 1,000 = Rs 11,200 × 1.10 = Rs 12,320. Then X = 23,390 − 12,320 − 4,400 = **Rs 6,500**.
- **Benchmark.** Envirofone's Faulty A55 pays 15% of top, which works out to about Rs 4,400 here [GL]. A broken mid-range Android has little left once the screen is paid for.

### Data Mobizilla should collect to replace the estimates

| Data | Replaces | How and how often |
|---|---|---|
| Own buy price, sale price, days to sell and grade for every phone | Buy ratios (Table 3), grade multipliers (Table 4), curve level | Log every transaction; review ratios quarterly once each tier has 20+ sales |
| Weekly median asks for the 30 most-traded models by storage (Hamrobazar, Sabko, Nayapurano, Facebook), excluding grey and sealed units | Curves (Tables 1-2), storage factor, live override, September and successor-launch steps | Weekly scrape; keep a time series around each launch |
| Kathmandu supplier quotes for genuine, OEM and copy screens, batteries, back glass, cameras and ports for those 30 models | Tables 6-7, especially every [IN]/[GL]/[EST] screen and battery cell | Three suppliers per part, refreshed monthly |
| Samsung Nepal and Xiaomi Nepal service-centre quotes, including labour and VAT, and whether OLED-only screen repair is offered | Samsung and Xiaomi rows; the Route A vs Route B gap in Example 3 | Phone or visit the New Road/Sundhara Samsung centres and a Xiaomi authorised centre |
| Resale price achieved for phones with "Unknown" or copy parts vs genuine | Table 5 non-genuine penalties (currently US/India figures) | Tag stock and compare sale prices after 6 months |
| Face ID restoration success rate and cost at Mobizilla's own lab | Face ID penalty (30%) | Track every attempt |
| Original Nepal launch prices and every official price change, by variant | P0 and the new-price index | Archive Gadgetbyte/NepaliTelecom struck-through prices monthly; fill gaps (iPhone 14 base, 15 Plus, 16 Plus, 16 Pro, Air, 17e, most Vivo/Oppo/Realme) |
| Parts-harvest value of phones bought on the floor | Parts floors f | Record parts recovered and their resale |
| Competitor quotes for the same phones (Sabko instant quote, exchange shops) | Buy ratios, seasonal adjustment | Mystery-shop 10 phones per quarter; repeat during Dashain/Tihar |
| MDMS grey-registration portal status | Unregistered-IMEI rule | Confirm with NTA before launch and every 6 months |

## Conclusion

The research changes where the uncertainty lies. Depreciation is less uncertain than it looked. For iPhones, three independent sources (Kathmandu asks, US resale and converted Indian buyback) land within a few points of each other, so the curve is good enough to quote from today. The large uncertainty sits in repair costs:

- **Screens drive the spread.** One cracked S24 Ultra is worth Rs 22,000 or Rs 40,500 depending on which screen part Mobizilla can source. Most Samsung, Xiaomi and newer-iPhone screen prices are still Indian or US conversions.
- **The quickest accuracy gain is a parts price sheet**, not more depreciation research. A sheet built from supplier quotes for the 30 most-traded models would turn half the [IN] and [EST] tags in Tables 6-7 into [NP].

The repair-cost method also gives Mobizilla a structural advantage over tier-based buyers. Online programmes treat a worn battery or a cracked back as "Faulty" and cut 45-55%. A shop that fits a Rs 5,000-12,000 battery, or lasers off back glass for under Rs 13,000, can pay noticeably more and still keep its margin, and it can show the customer the exact line item behind every rupee. The risk runs the other way on cheap Android phones. There, a fixed repair cost against a small resale value pushes offers to the parts floor. The formula should be allowed to say "come into the store" rather than quote a near-zero number online.
