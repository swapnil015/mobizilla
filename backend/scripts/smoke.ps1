#requires -Version 7
<#
.SYNOPSIS
  End-to-end smoke test for the Mobizilla API. Run against a live server:
    docker compose up -d ; go run ./cmd/server   (in another terminal)
    pwsh ./scripts/smoke.ps1
.NOTES
  Each run uses a random X-Forwarded-For address (127.0.0.1 is a trusted proxy in
  development) so per-IP rate limits from earlier runs don't interfere.
  Orders decrement stock of the cheap, high-stock items (opening pick kit, 20 W charger).
  Reset the data with: docker compose down -v ; docker compose up -d
#>
param(
    [string]$BaseUrl = 'http://127.0.0.1:8080',
    [string]$Origin = 'http://localhost:3000'
)

$ErrorActionPreference = 'Stop'
$script:Pass = 0
$script:Fail = 0
$script:Failures = [System.Collections.Generic.List[string]]::new()
function New-ClientIp { "10.$(Get-Random -Minimum 1 -Maximum 254).$(Get-Random -Minimum 1 -Maximum 254).$(Get-Random -Minimum 1 -Maximum 254)" }
# A fresh client address per section keeps this test under the global 120 req/min/IP limit.
$script:FakeIp = New-ClientIp
$Run = Get-Random -Minimum 100000 -Maximum 999999

function Invoke-Api {
    param(
        [string]$Method, [string]$Path, $Body, $Session,
        [hashtable]$Headers = @{}, [switch]$NoCsrf, [switch]$NoOrigin,
        [string]$RawBody, [string]$ContentType = 'application/json; charset=utf-8'
    )
    $h = @{ 'X-Forwarded-For' = $script:FakeIp }
    if (-not $NoOrigin) { $h['Origin'] = $Origin }
    if ($Session -and $Session.Csrf -and -not $NoCsrf -and $Method -ne 'GET') { $h['X-CSRF-Token'] = $Session.Csrf }
    foreach ($k in $Headers.Keys) { $h[$k] = $Headers[$k] }
    $p = @{ Uri = "$BaseUrl$Path"; Method = $Method; Headers = $h; SkipHttpErrorCheck = $true }
    if ($Session) {
        # WebRequestSession remembers headers from earlier calls; start clean every time.
        $Session.Web.Headers.Clear()
        $p.WebSession = $Session.Web
    }
    if ($null -ne $Body) {
        $p.Body = [System.Text.Encoding]::UTF8.GetBytes((ConvertTo-Json -InputObject $Body -Depth 10 -Compress))
        $p.ContentType = $ContentType
    }
    elseif ($RawBody) {
        $p.Body = [System.Text.Encoding]::UTF8.GetBytes($RawBody)
        $p.ContentType = $ContentType
    }
    $r = Invoke-WebRequest @p
    $json = $null
    if ($r.Content) { try { $json = $r.Content | ConvertFrom-Json -Depth 20 } catch { } }
    [pscustomobject]@{ Status = [int]$r.StatusCode; Json = $json; Headers = $r.Headers; Raw = [string]$r.Content }
}

function Check([string]$Name, [bool]$Cond, [string]$Detail = '') {
    if ($Cond) { $script:Pass++; Write-Host "PASS  $Name" -ForegroundColor Green }
    else { $script:Fail++; $script:Failures.Add($Name); Write-Host "FAIL  $Name $Detail" -ForegroundColor Red }
}

function New-ApiSession {
    $s = [pscustomobject]@{ Web = [Microsoft.PowerShell.Commands.WebRequestSession]::new(); Csrf = $null }
    $r = Invoke-Api GET /api/session -Session $s
    $s.Csrf = $r.Json.csrfToken
    return $s
}

function Header([object]$resp, [string]$name) { $v = $resp.Headers[$name]; if ($v -is [array]) { $v[0] } else { $v } }

# Nepal date helpers
$NepalToday = [DateTime]::UtcNow.AddHours(5).AddMinutes(45).Date
$BookDate = $NepalToday.AddDays(1)
while ($BookDate.DayOfWeek -eq [DayOfWeek]::Saturday) { $BookDate = $BookDate.AddDays(1) }
$Saturday = $NepalToday.AddDays(1)
while ($Saturday.DayOfWeek -ne [DayOfWeek]::Saturday) { $Saturday = $Saturday.AddDays(1) }
$fmt = 'yyyy-MM-dd'

Write-Host "Mobizilla smoke test against $BaseUrl (fake client ips 10.x.x.x)" -ForegroundColor Cyan

# ------------------------------------------------------------------ basics
$r = Invoke-Api GET /healthz
Check 'healthz 200' ($r.Status -eq 200)

$r = Invoke-Api GET /api/nope
Check 'unknown route -> JSON 404' ($r.Status -eq 404 -and $r.Json.error.code -eq 'not_found')
Check 'security headers' ((Header $r 'X-Content-Type-Options') -eq 'nosniff' -and (Header $r 'X-Frame-Options') -eq 'DENY' -and
    (Header $r 'Content-Security-Policy') -like "default-src 'none'*" -and (Header $r 'Referrer-Policy') -eq 'strict-origin-when-cross-origin' -and
    (Header $r 'Cache-Control') -eq 'no-store' -and (Header $r 'Content-Type') -eq 'application/json; charset=utf-8')

# ------------------------------------------------------------------ session
$S1 = [pscustomobject]@{ Web = [Microsoft.PowerShell.Commands.WebRequestSession]::new(); Csrf = $null }
$r = Invoke-Api GET /api/session -Session $S1
$S1.Csrf = $r.Json.csrfToken
$cookie = [string](Header $r 'Set-Cookie')
Check 'session: guest created' ($r.Status -eq 200 -and $r.Json.csrfToken.Length -ge 40 -and $null -eq $r.Json.user -and $r.Json.cartCount -eq 0)
Check 'session cookie flags' ($cookie -match '^mz_session=' -and $cookie -match 'HttpOnly' -and $cookie -match 'SameSite=Lax' -and $cookie -match 'Path=/')
$r2 = Invoke-Api GET /api/session -Session $S1
Check 'session: same token on reuse' ($r2.Json.csrfToken -eq $S1.Csrf)

# ------------------------------------------------------------------ catalogue
$r = Invoke-Api GET /api/categories
Check 'categories' ($r.Status -eq 200 -and $r.Json.Count -eq 4 -and $r.Json[2].label -eq '120+ models' -and $r.Json[0].label -match '^\d+ in stock$')

$r = Invoke-Api GET '/api/products?category=picks'
Check 'products: picks' ($r.Status -eq 200 -and $r.Json.total -eq 4 -and $r.Json.items[0].slug -eq 'iphone-13-128-grade-a' -and $r.Json.items[0].priceNpr -eq 57500 -and $r.Json.items[0].monthlyNpr -eq 4792)
$hp = $r.Json.items | Where-Object slug -eq 'wireless-anc-headphones'
Check 'products: headphones monthly price (not pay on delivery)' ($hp.payOnDelivery -eq $false -and $hp.monthlyNpr -eq 567)

$r = Invoke-Api GET '/api/products?category=parts&sort=price_asc'
$prices = @($r.Json.items | ForEach-Object priceNpr)
Check 'products: parts pay on delivery, price_asc order' ($r.Status -eq 200 -and $r.Json.items[0].payOnDelivery -eq $true -and $null -eq $r.Json.items[0].monthlyNpr -and
    (($prices | Sort-Object) -join ',') -eq ($prices -join ','))

$r = Invoke-Api GET '/api/products?q=iphone%2013&limit=48'
Check 'products: search q=iphone 13' ($r.Status -eq 200 -and $r.Json.total -ge 3 -and @($r.Json.items | Where-Object { $_.title -notmatch 'iPhone 13' }).Count -eq 0)
$r = Invoke-Api GET '/api/products?q=%25%27%3B--'
Check 'products: SQL-ish search text is inert' ($r.Status -eq 200 -and $r.Json.total -eq 0)
$r = Invoke-Api GET '/api/products?sort=title%20desc'
Check 'products: sort whitelist -> 400' ($r.Status -eq 400 -and $r.Json.error.fields.sort -eq 'invalid')
$r = Invoke-Api GET '/api/products?limit=100'
Check 'products: limit > 48 -> 400' ($r.Status -eq 400)
$r = Invoke-Api GET '/api/products?category=cars'
Check 'products: unknown category -> 400' ($r.Status -eq 400)

$r = Invoke-Api GET '/api/products/macbook-pro-13-m1'
$mbp = $r.Json
Check 'product detail: MacBook' ($r.Status -eq 200 -and $mbp.fullTitle -eq 'MacBook Pro 13" with M1 chip' -and $mbp.variants.Count -eq 3 -and
    $mbp.variants[1].priceNpr -eq 104000 -and $mbp.rating -eq 4.6 -and $mbp.reviewCount -eq 150 -and $mbp.warrantyMonths -eq 12 -and
    $mbp.colours.Count -eq 2 -and $mbp.description.Count -eq 2 -and $mbp.images[0] -eq '/images/products/macbook-pro-m1.png' -and $mbp.specTable.Count -ge 5)
$r = Invoke-Api GET '/api/products/macbook-pro-13-m1/related'
Check 'product related: 4 items' ($r.Status -eq 200 -and $r.Json.Count -eq 4 -and @($r.Json | Where-Object slug -eq 'macbook-pro-13-m1').Count -eq 0)
$r = Invoke-Api GET '/api/products/does-not-exist'
Check 'product unknown -> 404' ($r.Status -eq 404)
$r = Invoke-Api GET '/api/products/..%2f..%2fetc'
Check 'product weird slug -> 404' ($r.Status -eq 404)

$r = Invoke-Api GET /api/faqs
Check 'faqs' ($r.Status -eq 200 -and $r.Json.Count -eq 5 -and $r.Json[0].q -eq "How is my phone's price worked out?")

$script:FakeIp = New-ClientIp
# ------------------------------------------------------------------ repairs
$r = Invoke-Api GET /api/repairs/services
$academy = $r.Json | Where-Object slug -eq 'academy'
$water = $r.Json | Where-Object slug -eq 'water-damage'
Check 'repair services' ($r.Status -eq 200 -and $r.Json.Count -eq 8 -and $r.Json[0].slug -eq 'broken-glass' -and $r.Json[0].priceFromNpr -eq 3500 -and
    $academy.featured -eq $true -and $academy.priceLabel -eq '[COURSE FEE]' -and $null -eq $water.priceFromNpr -and $water.priceLabel -eq 'Free diagnosis')
$r = Invoke-Api GET /api/repairs/catalog
Check 'repair catalog' ($r.Status -eq 200 -and $r.Json.brands.Count -eq 12 -and $r.Json.timeSlots.Count -eq 9 -and $r.Json.timeSlots[0] -eq '10:00 – 11:00' -and
    $r.Json.issues.Count -eq 10 -and $r.Json.issues[0].id -eq 'battery' -and $r.Json.vatRate -eq 0.13 -and $r.Json.warrantyDays -eq 90 -and $r.Json.models.Apple -contains 'iPhone 13')

$r = Invoke-Api POST /api/repairs/quote -Session $S1 -Body @{ brand = 'Apple'; model = 'iPhone 13'; issues = @('cracked-screen') }
Check 'repair quote: cracked screen = 3,955' ($r.Status -eq 200 -and $r.Json.partsLabourNpr -eq 3500 -and $r.Json.vatNpr -eq 455 -and $r.Json.totalNpr -eq 3955 -and
    $r.Json.estimatedLabel -eq '45 min' -and $r.Json.warrantyDays -eq 90 -and $r.Json.needsDiagnosis -eq $false)
$r = Invoke-Api POST /api/repairs/quote -Session $S1 -Body @{ brand = 'Apple'; model = 'iPhone 13'; issues = @('battery', 'water-damage') }
Check 'repair quote: water damage needs diagnosis' ($r.Status -eq 200 -and $r.Json.needsDiagnosis -eq $true -and $r.Json.partsLabourNpr -eq 1800 -and $r.Json.vatNpr -eq 234)
$r = Invoke-Api POST /api/repairs/quote -Session $S1 -Body @{ brand = 'Apple'; model = 'iPhone 13'; issues = @('free-iphone') }
Check 'repair quote: unknown issue -> 400' ($r.Status -eq 400)

$booking = @{ brand = 'Apple'; model = 'iPhone 13'; issues = @('cracked-screen'); notes = "Dropped it yesterday.`nTouch dead near the top."; mode = 'visit'
    date = $BookDate.ToString($fmt); timeSlot = '10:00 – 11:00'; name = 'Asha Shrestha'; phone = '9812345678' }
$r = Invoke-Api POST /api/repairs/bookings -Session $S1 -Body $booking
Check 'repair booking (full form) -> 201 MZR-' ($r.Status -eq 201 -and $r.Json.ref -match '^MZR-[2-9A-HJ-NP-Z]{6}$' -and $r.Json.quote.totalNpr -eq 3955) "status=$($r.Status) $($r.Raw)"
$r = Invoke-Api POST /api/repairs/bookings -Session $S1 -Body @{ brand = 'Samsung'; model = 'Galaxy S22'; issue = 'charging-port'; date = $BookDate.ToString($fmt); phone = '+977 980-1234567' }
Check 'repair booking (short form) -> 201' ($r.Status -eq 201 -and $r.Json.ref -match '^MZR-' -and $r.Json.quote.partsLabourNpr -eq 1200) "status=$($r.Status) $($r.Raw)"
$bad = $booking.Clone(); $bad.date = $Saturday.ToString($fmt)
$r = Invoke-Api POST /api/repairs/bookings -Session $S1 -Body $bad
Check 'repair booking on Saturday -> 400' ($r.Status -eq 400 -and $r.Json.error.fields.date -eq 'invalid')
$bad = $booking.Clone(); $bad.mode = 'pickup'
$r = Invoke-Api POST /api/repairs/bookings -Session $S1 -Body $bad
Check 'repair booking pickup without address -> 400' ($r.Status -eq 400 -and $r.Json.error.fields.address -eq 'required')
$bad = $booking.Clone(); $bad.phone = '01-4412345'
$r = Invoke-Api POST /api/repairs/bookings -Session $S1 -Body $bad
Check 'invalid phone -> 400 validation_failed' ($r.Status -eq 400 -and $r.Json.error.code -eq 'validation_failed' -and $r.Json.error.fields.phone -eq 'invalid' -and
    $r.Json.error.message -eq 'Phone must be a 10-digit Nepali mobile number')

# ------------------------------------------------------------------ trade-in
$r = Invoke-Api GET /api/tradein/catalog
$i13 = $r.Json.models.Apple | Where-Object id -eq 'iphone-13'
Check 'trade-in catalog' ($r.Status -eq 200 -and $r.Json.brands.Count -eq 8 -and $i13.storages[0] -eq '128 GB' -and $i13.platform -eq 'ios' -and
    $r.Json.conditions.Count -eq 4 -and $r.Json.questions.Count -eq 14 -and $r.Json.pricingVersion)
$r = Invoke-Api GET '/api/tradein/estimate?model=iphone-13&storage=128+GB'
$upTo = $r.Json.upToNpr
Check 'trade-in estimate iPhone 13 128 GB' ($r.Status -eq 200 -and $r.Json.status -eq 'ok' -and $upTo -gt 0 -and $upTo % 500 -eq 0 -and
    $r.Json.name -eq 'iPhone 13 · 128 GB' -and $r.Json.modelId -eq 'iphone-13') $r.Raw
$r = Invoke-Api GET '/api/tradein/estimate?model=iphone-99&storage=128+GB'
Check 'trade-in estimate unknown -> 404' ($r.Status -eq 404)
$r = Invoke-Api POST /api/tradein/quote -Session $S1 -Body @{ modelId = 'iphone-13'; storage = '128 GB'; condition = 'like_new' }
Check 'trade-in quick quote like_new tops out at the estimate' ($r.Status -eq 200 -and $r.Json.maxNpr -eq $upTo -and $r.Json.minNpr -lt $upTo -and $r.Json.condition -eq 'like_new') $r.Raw
$good = (Invoke-Api POST /api/tradein/quote -Session $S1 -Body @{ modelId = 'iphone-13'; storage = '128 GB'; condition = 'good' }).Json
Check 'trade-in quick quote good < like_new' ($good.status -eq 'ok' -and $good.maxNpr -lt $upTo -and $good.minNpr -le $good.maxNpr)
$answers = @{ powersOn = 'yes'; account = 'yes'; registered = 'yes'; liquid = 'no'; screen = 'light'; back = 'intact'; body = 'light'
    battery = '85'; biometrics = 'yes'; faults = @(); repairs = @(); extras = @('box', 'bill') }
$r = Invoke-Api POST /api/tradein/quote -Session $S1 -Body @{ modelId = 'iphone-13'; storage = '128 GB'; answers = $answers }
$sum = 0; foreach ($l in $r.Json.lines) { $sum += $l.amountNpr }
Check 'trade-in quote from answers: one price, grade B, lines add up' ($r.Status -eq 200 -and $r.Json.status -eq 'ok' -and $r.Json.grade -eq 'B' -and
    $r.Json.minNpr -eq $r.Json.maxNpr -and $sum -eq $r.Json.maxNpr -and $r.Json.maxNpr -le $good.maxNpr) $r.Raw
$exact = $r.Json.maxNpr
$bad = $answers.Clone(); $bad.battery = 'normal'
$r = Invoke-Api POST /api/tradein/quote -Session $S1 -Body @{ modelId = 'iphone-13'; storage = '128 GB'; answers = $bad }
Check 'trade-in Android battery answer on an iPhone -> 400' ($r.Status -eq 400 -and $r.Json.error.fields.'answers.battery' -eq 'invalid') $r.Raw
$locked = $answers.Clone(); $locked.account = 'no'
$r = Invoke-Api POST /api/tradein/quote -Session $S1 -Body @{ modelId = 'iphone-13'; storage = '128 GB'; answers = $locked }
Check 'trade-in account-locked phone -> rejected' ($r.Status -eq 200 -and $r.Json.status -eq 'rejected' -and $r.Json.reason)
$pickup = @{ name = 'Asha Shrestha'; phone = '9812345678'; address = 'Jhamsikhel, Lalitpur'; pickupDate = $BookDate.ToString($fmt); exchange = $false }
$r = Invoke-Api POST /api/tradein/requests -Session $S1 -Body (@{ modelId = 'iphone-13'; storage = '128 GB'; condition = 'good' } + $pickup)
Check 'trade-in request without answers -> 400' ($r.Status -eq 400 -and $r.Json.error.fields.answers -eq 'required') $r.Raw
$r = Invoke-Api POST /api/tradein/requests -Session $S1 -Body (@{ modelId = 'iphone-13'; storage = '128 GB'; answers = $locked } + $pickup)
Check 'trade-in request for a rejected phone -> 422' ($r.Status -eq 422 -and $r.Json.error.code -eq 'not_quotable') $r.Raw
$r = Invoke-Api POST /api/tradein/requests -Session $S1 -Body (@{ modelId = 'iphone-13'; storage = '128 GB'; answers = $answers } + $pickup)
Check 'trade-in request -> 201 MZS-, exact price locked 48 h' ($r.Status -eq 201 -and $r.Json.ref -match '^MZS-[2-9A-HJ-NP-Z]{6}$' -and $r.Json.maxNpr -eq $exact -and
    $r.Json.grade -eq 'B' -and $r.Raw -match '"lockedUntil":"([^"]+)"' -and ([DateTimeOffset]::Parse($Matches[1]) - [DateTimeOffset]::UtcNow).TotalHours -gt 47) "status=$($r.Status) $($r.Raw)"

$script:FakeIp = New-ClientIp
# ------------------------------------------------------------------ cart
$all = (Invoke-Api GET '/api/products?limit=48').Json.items
$ids = @{}; foreach ($p in $all) { $ids[$p.slug] = $p.id }

$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['iphone-13-128-grade-a']; variantId = $null; qty = 1 }
Check 'cart add iPhone 13' ($r.Status -eq 200 -and $r.Json.count -eq 1 -and $r.Json.subtotalNpr -eq 57500 -and $r.Json.items[0].unitPriceNpr -eq 57500)
$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['macbook-pro-13-m1']; variantId = '8-512'; qty = 1 }
$mbLine = $r.Json.items | Where-Object { $_.product.slug -eq 'macbook-pro-13-m1' }
Check 'cart add MacBook variant priced server-side' ($r.Status -eq 200 -and $mbLine.unitPriceNpr -eq 104000 -and $mbLine.variantLabel -eq '8 GB · 512 GB' -and $r.Json.subtotalNpr -eq 161500)
$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['macbook-pro-13-m1']; variantId = $null; qty = 1 }
Check 'cart add without required variant -> 400' ($r.Status -eq 400)
$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['iphone-13-128-grade-a']; qty = 1; priceNpr = 1 }
Check 'cart: client price field rejected (unknown field -> 400)' ($r.Status -eq 400 -and $r.Json.error.code -eq 'unknown_field')
$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['acer-predator-helios-neo-16']; variantId = $null; qty = 2 }
Check 'cart: more than stock -> 409' ($r.Status -eq 409 -and $r.Json.error.code -eq 'out_of_stock')
$r = Invoke-Api PATCH "/api/cart/items/$($mbLine.id)" -Session $S1 -Body @{ qty = 2 }
Check 'cart patch qty 2' ($r.Status -eq 200 -and $r.Json.subtotalNpr -eq (57500 + 2 * 104000) -and $r.Json.count -eq 3)
$r = Invoke-Api PATCH "/api/cart/items/$($mbLine.id)" -Session $S1 -Body @{ qty = 9 }
Check 'cart patch qty 9 -> 400' ($r.Status -eq 400)
$r = Invoke-Api PATCH "/api/cart/items/$($mbLine.id)" -Session $S1 -Body @{ qty = 0 }
Check 'cart patch qty 0 removes' ($r.Status -eq 200 -and $r.Json.items.Count -eq 1)
$iLine = $r.Json.items[0]
$r = Invoke-Api DELETE "/api/cart/items/$($iLine.id)" -Session $S1
Check 'cart delete' ($r.Status -eq 200 -and $r.Json.items.Count -eq 0 -and $r.Json.subtotalNpr -eq 0)
$r = Invoke-Api DELETE "/api/cart/items/$($iLine.id)" -Session $S1
Check 'cart delete again -> 404' ($r.Status -eq 404)
$other = New-ApiSession
$r = Invoke-Api POST /api/cart/items -Session $other -Body @{ productId = $ids['opening-pick-kit']; variantId = $null; qty = 1 }
$foreign = $r.Json.items[0].id
$r = Invoke-Api DELETE "/api/cart/items/$foreign" -Session $S1
Check "cart: cannot touch another session's item -> 404" ($r.Status -eq 404)

$script:FakeIp = New-ClientIp
# ------------------------------------------------------------------ auth
$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['opening-pick-kit']; variantId = $null; qty = 1 }
$email = "Asha.$Run@Example.com"
$password = "correct horse $Run"
$oldCsrf = $S1.Csrf
$r = Invoke-Api POST /api/auth/register -Session $S1 -Body @{ name = '  Asha   Shrestha '; email = $email; phone = '9812345678'; password = $password }
Check 'register -> 201, email lower-cased, name normalised' ($r.Status -eq 201 -and $r.Json.user.email -eq $email.ToLower() -and $r.Json.user.name -eq 'Asha Shrestha' -and $r.Json.csrfToken -ne $oldCsrf) "status=$($r.Status) $($r.Raw)"
$S1.Csrf = $r.Json.csrfToken
$r = Invoke-Api GET /api/session -Session $S1
Check 'register rotated session, kept cart' ($r.Json.user.email -eq $email.ToLower() -and $r.Json.cartCount -eq 1 -and $r.Json.csrfToken -eq $S1.Csrf)
$r = Invoke-Api POST /api/repairs/quote -Session $S1 -Headers @{ 'X-CSRF-Token' = $oldCsrf } -NoCsrf -Body @{ brand = 'Apple'; model = 'iPhone 13'; issues = @('battery') }
Check 'old CSRF token invalid after rotation -> 403' ($r.Status -eq 403)
$r = Invoke-Api POST /api/auth/register -Session $S1 -Body @{ name = 'Someone Else'; email = $email; phone = '9812345678'; password = 'another password 1' }
Check 'register duplicate email -> 409' ($r.Status -eq 409 -and $r.Json.error.code -eq 'email_taken')
$r = Invoke-Api POST /api/auth/register -Session $S1 -Body @{ name = 'Short Pw'; email = "short.$Run@example.com"; phone = '9812345678'; password = 'short' }
Check 'register short password -> 400' ($r.Status -eq 400 -and $r.Json.error.fields.password -eq 'too_short')

# ------------------------------------------------------------------ orders
$r = Invoke-Api POST /api/orders -Session $S1 -Body @{ name = 'Asha Shrestha'; phone = '9812345678'; email = $email; address = 'Lakeside, Pokhara'
    city = 'Pokhara, Butwal, Biratnagar'; paymentMethod = 'cod' }
$order = $r.Json
Check 'order (cod, Pokhara) -> 201 confirmed, delivery 300' ($r.Status -eq 201 -and $order.ref -match '^MZO-[2-9A-HJ-NP-Z]{6}$' -and $order.deliveryNpr -eq 300 -and
    $order.totalNpr -eq 950 -and $order.status -eq 'confirmed') "status=$($r.Status) $($r.Raw)"
$r = Invoke-Api GET /api/cart -Session $S1
Check 'order cleared the cart' ($r.Json.count -eq 0)
$r = Invoke-Api POST /api/orders -Session $S1 -Body @{ name = 'Asha Shrestha'; phone = '9812345678'; address = 'Thamel'; city = 'Kathmandu Valley'; paymentMethod = 'cod' }
Check 'order with empty cart -> 400' ($r.Status -eq 400 -and $r.Json.error.code -eq 'cart_empty')
$r = Invoke-Api GET "/api/orders/track?ref=$($order.ref)&phone=9812345678"
Check 'track order (ref + phone)' ($r.Status -eq 200 -and $r.Json.ref -eq $order.ref -and $r.Json.status -eq 'confirmed' -and $r.Json.totalNpr -eq 950)
$r = Invoke-Api GET "/api/orders/track?ref=$($order.ref)&phone=9800000000"
$r2 = Invoke-Api GET "/api/orders/track?ref=MZO-AAAAAA&phone=9812345678"
Check 'track: wrong phone and wrong ref give the same 404' ($r.Status -eq 404 -and $r2.Status -eq 404 -and $r.Raw -eq $r2.Raw)

# Save an item in the user's cart, log out, add as guest, log back in -> merged.
$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['opening-pick-kit']; variantId = $null; qty = 1 }
$r = Invoke-Api POST /api/auth/logout -Session $S1
Check 'logout -> 204' ($r.Status -eq 204)
$r = Invoke-Api GET /api/session -Session $S1
$S1.Csrf = $r.Json.csrfToken
Check 'after logout: new guest session' ($r.Status -eq 200 -and $null -eq $r.Json.user -and $r.Json.cartCount -eq 0)
$r = Invoke-Api POST /api/cart/items -Session $S1 -Body @{ productId = $ids['apple-20w-usb-c-charger']; variantId = $null; qty = 1 }

$r = Invoke-Api POST /api/auth/login -Session $S1 -Body @{ email = $email; password = 'wrong password!!' }
$r2 = Invoke-Api POST /api/auth/login -Session $S1 -Body @{ email = "nobody.$Run@example.com"; password = 'wrong password!!' }
Check 'login wrong password / unknown email -> identical 401' ($r.Status -eq 401 -and $r2.Status -eq 401 -and $r.Json.error.code -eq 'invalid_credentials' -and $r.Raw -eq $r2.Raw)
$r = Invoke-Api POST /api/auth/login -Session $S1 -Body @{ email = $email.ToUpper(); password = $password }
Check 'login -> 200' ($r.Status -eq 200 -and $r.Json.user.email -eq $email.ToLower()) "status=$($r.Status) $($r.Raw)"
$S1.Csrf = $r.Json.csrfToken
$r = Invoke-Api GET /api/session -Session $S1
Check 'login merged guest cart into saved cart' ($r.Json.cartCount -eq 2)
$r = Invoke-Api POST /api/orders -Session $S1 -Body @{ name = 'Asha Shrestha'; phone = '9812345678'; address = 'Baneshwor, Kathmandu'; city = 'Kathmandu Valley'; paymentMethod = 'esewa' }
Check 'order (esewa) -> pending_payment, free valley delivery' ($r.Status -eq 201 -and $r.Json.status -eq 'pending_payment' -and $r.Json.deliveryNpr -eq 0 -and $r.Json.totalNpr -eq 3250) "status=$($r.Status) $($r.Raw)"

$script:FakeIp = New-ClientIp
# ------------------------------------------------------------------ chat (rule-based fallback without ANTHROPIC_API_KEY)
$C = New-ApiSession
$r = Invoke-Api POST /api/chat -Session $C -Body @{ messages = @(@{ role = 'user'; content = 'Any iPhone 13 under Rs 60k?' }) }
Check 'chat: iPhone 13 under 60k' ($r.Status -eq 200 -and $r.Json.reply -match 'Grade A from Rs 57,500' -and $r.Json.reply -match 'Grade B from Rs 52,000' -and $r.Json.suggestions.Count -ge 1) $r.Json.reply
$r = Invoke-Api POST /api/chat -Session $C -Body @{ messages = @(@{ role = 'user'; content = 'Hey dAIno, price of iPhone 14?' }) }
Check 'chat: iPhone 14 price' ($r.Status -eq 200 -and $r.Json.reply -match 'Rs 90,000') $r.Json.reply
$r = Invoke-Api POST /api/chat -Session $C -Body @{ messages = @(@{ role = 'user'; content = 'Screen repair price for iPhone 12?' }) }
Check 'chat: screen repair price' ($r.Status -eq 200 -and $r.Json.reply -match 'Rs 3,500') $r.Json.reply
$r = Invoke-Api POST /api/chat -Session $C -Body @{ messages = @(@{ role = 'user'; content = "What's my iPhone 13 worth?" }) }
Check 'chat: trade-in value matches the quick quote' ($r.Status -eq 200 -and $r.Json.reply -match [regex]::Escape("Rs $('{0:N0}' -f $good.minNpr)") -and
    $r.Json.reply -match [regex]::Escape("Rs $('{0:N0}' -f $good.maxNpr)")) $r.Json.reply
$r = Invoke-Api POST /api/chat -Session $C -Body @{ messages = @(@{ role = 'user'; content = "Where is my order $($order.ref)? Phone 9812345678" }) }
Check 'chat: order tracking needs ref + phone' ($r.Status -eq 200 -and $r.Json.reply -match [regex]::Escape($order.ref) -and $r.Json.reply -match 'Rs 950') $r.Json.reply
$r = Invoke-Api POST /api/chat -Session $C -Body @{ messages = @(@{ role = 'user'; content = "Where is my order $($order.ref)? Phone 9800000001" }) }
Check 'chat: wrong phone reveals nothing' ($r.Status -eq 200 -and $r.Json.reply -notmatch 'Rs 950') $r.Json.reply
$r = Invoke-Api POST /api/chat -Session $C -Body @{ messages = @(@{ role = 'assistant'; content = 'hi' }) }
Check 'chat: last message must be user -> 400' ($r.Status -eq 400)

$script:FakeIp = New-ClientIp
# ------------------------------------------------------------------ negative / security
$N = New-ApiSession
$quote = @{ brand = 'Apple'; model = 'iPhone 13'; issues = @('battery') }
$r = Invoke-Api POST /api/repairs/quote -Session $N -NoCsrf -Body $quote
Check 'missing CSRF token -> 403' ($r.Status -eq 403 -and $r.Json.error.code -eq 'csrf_failed')
$r = Invoke-Api POST /api/repairs/quote -Session $N -NoCsrf -Headers @{ 'X-CSRF-Token' = $C.Csrf } -Body $quote
Check "another session's CSRF token -> 403" ($r.Status -eq 403)
$r = Invoke-Api POST /api/repairs/quote -Session $N -Headers @{ Origin = 'https://evil.example' } -Body $quote
Check 'bad Origin -> 403' ($r.Status -eq 403 -and $r.Json.error.code -eq 'origin_not_allowed')
$r = Invoke-Api POST /api/repairs/quote -Session $N -NoOrigin -Headers @{ Referer = 'https://evil.example/page' } -Body $quote
Check 'bad Referer (no Origin) -> 403' ($r.Status -eq 403)
$r = Invoke-Api POST /api/repairs/quote -Session $N -NoOrigin -Body $quote
Check 'no Origin and no Referer -> 403' ($r.Status -eq 403)
$r = Invoke-Api POST /api/repairs/quote -Session $N -NoOrigin -Headers @{ Referer = "$Origin/repair" } -Body $quote
Check 'good Referer (no Origin) -> 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Raw)"
$big = 'x' * 70000
$r = Invoke-Api POST /api/chat -Session $N -RawBody ('{"messages":[{"role":"user","content":"' + $big + '"}]}')
Check 'oversized body -> 413' ($r.Status -eq 413 -and $r.Json.error.code -eq 'payload_too_large')
$r = Invoke-Api POST /api/repairs/quote -Session $N -Body @{ brand = 'Apple'; model = 'iPhone 13'; issues = @('battery'); isAdmin = $true }
Check 'unknown JSON field -> 400' ($r.Status -eq 400 -and $r.Json.error.code -eq 'unknown_field')
$r = Invoke-Api POST /api/repairs/quote -Session $N -RawBody '{"brand":"Apple","model":"iPhone 13","issues":["battery"]}{"x":1}'
Check 'trailing JSON -> 400' ($r.Status -eq 400 -and $r.Json.error.code -eq 'invalid_json')
$r = Invoke-Api POST /api/repairs/quote -Session $N -RawBody 'brand=Apple' -ContentType 'application/x-www-form-urlencoded'
Check 'non-JSON content type -> 415' ($r.Status -eq 415)
$r = Invoke-Api POST /api/repairs/quote -Session $N -RawBody '{"brand":"Apple","model":"iPhone 13","issues":"battery"}'
Check 'wrong JSON type -> 400' ($r.Status -eq 400)
$r = Invoke-Api GET /api/session -Headers @{ Cookie = 'mz_session=AAAA' }
Check 'garbage session cookie -> fresh guest session' ($r.Status -eq 200 -and $null -eq $r.Json.user)

# Rate limit: login is 5 per 15 min per IP+email.
$L = New-ApiSession
$codes = @()
for ($i = 0; $i -lt 6; $i++) {
    $r = Invoke-Api POST /api/auth/login -Session $L -Body @{ email = "ratelimit.$Run@example.com"; password = 'nope nope nope' }
    $codes += $r.Status
}
Check 'login rate limit: 6th attempt -> 429 with Retry-After' (($codes[0..4] | Where-Object { $_ -ne 401 }).Count -eq 0 -and $codes[5] -eq 429 -and [int](Header $r 'Retry-After') -gt 0) ($codes -join ',')

# ------------------------------------------------------------------ summary
Write-Host ''
Write-Host ("Smoke test: {0} passed, {1} failed" -f $script:Pass, $script:Fail) -ForegroundColor ($(if ($script:Fail) { 'Red' } else { 'Green' }))
if ($script:Fail) { $script:Failures | ForEach-Object { Write-Host "  - $_" -ForegroundColor Red }; exit 1 }
exit 0
