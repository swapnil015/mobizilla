package tradein

// Trade-in pricing engine.
//
// The method and every constant in this file come from the research report
// reports/Used phone depreciation and damage maths.md (December 2026):
//
//	V     = P0 × R(age) × S × I            curve value, capped at 0.90 × current new price
//	V'    = V × Π(1 − p)                   value penalties (non-genuine parts, Face ID, box, bill…)
//	X     = b × G × V' − 1.10 × ΣC − flat  buy ratio, cosmetic grade, repair bill (+10 % buffer)
//	Offer = max(X, f × b × V), rounded down to Rs 500
//
// Most constants are estimates until Mobizilla replaces them with its own buying,
// selling and repair records (see the report's "Data Mobizilla should collect").

import (
	"fmt"
	"math"
	"time"
)

// PricingVersion is stored with every locked quote so old requests can be explained later.
const PricingVersion = "2026-12-research-v1"

// Platform is the phone's operating system family.
type Platform string

const (
	IOS     Platform = "ios"
	Android Platform = "android"
)

type gradeClass int

const (
	flagship gradeClass = iota
	midRange
	budget
)

// gradeMultiplier is Table 4: cosmetic grade multiplier G by segment.
var gradeMultiplier = map[gradeClass]map[string]float64{
	flagship: {"A": 1.00, "B": 0.93, "C": 0.85, "D": 0.70},
	midRange: {"A": 1.00, "B": 0.91, "C": 0.80, "D": 0.63},
	budget:   {"A": 1.00, "B": 0.88, "C": 0.72, "D": 0.55},
}

var gradeLabel = map[string]string{"A": "like new", "B": "light wear", "C": "visible wear", "D": "heavy wear"}

// RepairCosts are Kathmandu repair costs in NPR (part + labour, before the 10 % buffer).
// Zero fields on a model inherit the tier's value.
type RepairCosts struct {
	Screen, Battery, Back, RearCamera, FrontCamera, Speaker, Earpiece, Microphone, Port, Button, Fingerprint int
}

func (c RepairCosts) merge(over RepairCosts) RepairCosts {
	pick := func(a, b int) int {
		if b > 0 {
			return b
		}
		return a
	}
	return RepairCosts{
		Screen: pick(c.Screen, over.Screen), Battery: pick(c.Battery, over.Battery), Back: pick(c.Back, over.Back),
		RearCamera: pick(c.RearCamera, over.RearCamera), FrontCamera: pick(c.FrontCamera, over.FrontCamera),
		Speaker: pick(c.Speaker, over.Speaker), Earpiece: pick(c.Earpiece, over.Earpiece),
		Microphone: pick(c.Microphone, over.Microphone), Port: pick(c.Port, over.Port),
		Button: pick(c.Button, over.Button), Fingerprint: pick(c.Fingerprint, over.Fingerprint),
	}
}

// Tier groups phones that lose value at the same rate.
type Tier struct {
	ID       string
	Platform Platform
	// Curve is retention as % of the Nepal launch price at 3, 6, 12, 18, 24, 36, 48 and 60 months
	// (Tables 1 and 2: asking level, Grade A, healthy battery, base storage).
	Curve    [8]float64
	BuyRatio float64 // Table 3
	class    gradeClass
	floor    func(ageMonths int) float64 // parts-floor factor f
	costs    RepairCosts                 // defaults; iPhone models override the big parts
}

var curveAges = [8]float64{3, 6, 12, 18, 24, 36, 48, 60}

// iPhone small parts, all models (report: "Small iPhone parts").
var iPhoneSmallParts = RepairCosts{FrontCamera: 5000, Speaker: 4000, Earpiece: 4500, Microphone: 3500, Button: 3500}

func iPhoneFloor(age int) float64 {
	if age <= 48 {
		return 0.35
	}
	return 0.25
}

func galaxyFlagshipFloor(age int) float64 {
	if age <= 24 {
		return 0.25
	}
	return 0.15
}

func constFloor(f float64) func(int) float64 { return func(int) float64 { return f } }

// air: the report sets Air = Plus × 0.95 from 24 months on.
var airTail = func(plus [8]float64) [8]float64 {
	out := [8]float64{75, 72, 68, 60, 0, 0, 0, 0}
	for i := 4; i < 8; i++ {
		out[i] = math.Round(plus[i]*0.95*10) / 10
	}
	return out
}([8]float64{78, 75, 70, 63, 56, 42, 34, 30})

// Tiers, keyed by ID.
var Tiers = map[string]*Tier{
	// iPhones (Table 1). b = 0.84 for every iPhone.
	"iphone-pro-max": {ID: "iphone-pro-max", Platform: IOS, Curve: [8]float64{90, 87, 83, 74, 66, 49, 40, 36}, BuyRatio: 0.84, class: flagship, floor: iPhoneFloor, costs: iPhoneSmallParts},
	"iphone-pro":     {ID: "iphone-pro", Platform: IOS, Curve: [8]float64{88, 85, 80, 72, 64, 47, 37, 33}, BuyRatio: 0.84, class: flagship, floor: iPhoneFloor, costs: iPhoneSmallParts},
	"iphone":         {ID: "iphone", Platform: IOS, Curve: [8]float64{84, 81, 76, 68, 60, 47, 36, 33}, BuyRatio: 0.84, class: flagship, floor: iPhoneFloor, costs: iPhoneSmallParts},
	"iphone-plus":    {ID: "iphone-plus", Platform: IOS, Curve: [8]float64{78, 75, 70, 63, 56, 42, 34, 30}, BuyRatio: 0.84, class: flagship, floor: iPhoneFloor, costs: iPhoneSmallParts},
	"iphone-air":     {ID: "iphone-air", Platform: IOS, Curve: airTail, BuyRatio: 0.84, class: flagship, floor: iPhoneFloor, costs: iPhoneSmallParts},

	// Android (Table 2 curves, Table 3 buy ratios, Table 7 repair costs).
	"galaxy-s-ultra": {ID: "galaxy-s-ultra", Platform: Android, Curve: [8]float64{90, 85, 78, 71, 64, 54, 37, 27}, BuyRatio: 0.80, class: flagship, floor: galaxyFlagshipFloor,
		costs: RepairCosts{Battery: 7500, Back: 7500, Port: 3500, RearCamera: 15000, FrontCamera: 3000, Speaker: 2000, Earpiece: 2000, Microphone: 2000, Button: 1000, Fingerprint: 4000}},
	"galaxy-s": {ID: "galaxy-s", Platform: Android, Curve: [8]float64{88, 83, 78, 73, 67, 54, 38, 26}, BuyRatio: 0.80, class: flagship, floor: galaxyFlagshipFloor,
		costs: RepairCosts{Battery: 6500, Back: 6500, Port: 3000, RearCamera: 8000, FrontCamera: 2500, Speaker: 1500, Earpiece: 1500, Microphone: 1500, Button: 1000, Fingerprint: 3000}},
	"galaxy-z": {ID: "galaxy-z", Platform: Android, Curve: [8]float64{78, 72, 64, 59, 55, 42, 28, 18}, BuyRatio: 0.72, class: flagship, floor: galaxyFlagshipFloor,
		costs: RepairCosts{Battery: 7500, Back: 7500, Port: 3500, RearCamera: 15000, FrontCamera: 3000, Speaker: 2000, Earpiece: 2000, Microphone: 2000, Button: 1000, Fingerprint: 4000}},
	"galaxy-a-mid": {ID: "galaxy-a-mid", Platform: Android, Curve: [8]float64{88, 84, 78, 75, 70, 56, 40, 28}, BuyRatio: 0.78, class: midRange, floor: constFloor(0.12),
		costs: RepairCosts{Battery: 4000, Back: 3000, Port: 1500, RearCamera: 4000, FrontCamera: 2000, Speaker: 1000, Earpiece: 1000, Microphone: 1000, Button: 1000, Fingerprint: 1500}},
	"redmi-note": {ID: "redmi-note", Platform: Android, Curve: [8]float64{87, 83, 77, 72, 67, 51, 35, 24}, BuyRatio: 0.76, class: midRange, floor: constFloor(0.12),
		costs: RepairCosts{Battery: 3000, Back: 2000, Port: 1000, RearCamera: 3500, FrontCamera: 1500, Speaker: 500, Earpiece: 500, Microphone: 500, Button: 800, Fingerprint: 800}},
	"oneplus": {ID: "oneplus", Platform: Android, Curve: [8]float64{86, 81, 73, 66, 59, 48, 36, 25}, BuyRatio: 0.76, class: flagship, floor: constFloor(0.15),
		costs: RepairCosts{Battery: 6000, Back: 5000, Port: 3000, RearCamera: 10000, FrontCamera: 2500, Speaker: 1500, Earpiece: 1500, Microphone: 1500, Button: 1000, Fingerprint: 2500}},
	"vivo-oppo-realme-mid": {ID: "vivo-oppo-realme-mid", Platform: Android, Curve: [8]float64{80, 73, 63, 56, 50, 39, 28, 18}, BuyRatio: 0.70, class: midRange, floor: constFloor(0.12),
		costs: RepairCosts{Battery: 4300, Back: 4600, Port: 1500, RearCamera: 6400, FrontCamera: 2500, Speaker: 1000, Earpiece: 1000, Microphone: 1000, Button: 1000, Fingerprint: 1500}},
	"budget": {ID: "budget", Platform: Android, Curve: [8]float64{76, 69, 59, 52, 46, 34, 23, 14}, BuyRatio: 0.70, class: budget, floor: constFloor(0.08),
		costs: RepairCosts{Battery: 3500, Back: 2000, Port: 1000, RearCamera: 2000, FrontCamera: 1200, Speaker: 800, Earpiece: 800, Microphone: 800, Button: 600, Fingerprint: 1200}},
	"infinix-tecno-itel": {ID: "infinix-tecno-itel", Platform: Android, Curve: [8]float64{72, 64, 52, 45, 38, 26, 15, 8}, BuyRatio: 0.62, class: budget, floor: constFloor(0.08),
		costs: RepairCosts{Battery: 2500, Back: 1500, Port: 800, RearCamera: 1500, FrontCamera: 1000, Speaker: 600, Earpiece: 600, Microphone: 600, Button: 600, Fingerprint: 800}},
}

// Month is a calendar month (launch dates).
type Month struct{ Year, Month int }

// StorageOption is one storage variant and its Nepal launch price.
type StorageOption struct {
	Name      string
	LaunchNpr int
}

// Model is a phone we quote online.
type Model struct {
	ID, Brand, Name string
	Tier            string
	// Launch is the iPhone's global September launch, or the Android phone's Nepal launch month.
	Launch Month
	// Storages, base variant first. LaunchNpr is the official Nepal launch price (or a labelled estimate).
	Storages []StorageOption
	// CurrentNpr is today's official Nepal price of the base variant. Set it only while the model is still
	// sold officially AND its price rose, or fell by more than 15 % (routine successor cuts are in the curve).
	CurrentNpr int
	// ChargerInBox: a charger shipped in the box, so a missing one is deducted.
	ChargerInBox bool
	// FrontBackBundle: front and back glass together cost 0.87 × (screen + back) (iPhone 16/17).
	FrontBackBundle bool
	// ScreenManual: screen damage needs a hands-on quote (foldable inner screens).
	ScreenManual bool
	// NonGenuineScreenPenalty: value penalty for a non-original screen (0 = platform default).
	NonGenuineScreenPenalty float64
	Costs                   RepairCosts
	// Source documents where the launch prices come from.
	Source string
}

func (m *Model) tier() *Tier { return Tiers[m.Tier] }

func (m *Model) costs() RepairCosts { return m.tier().costs.merge(m.Costs) }

func (m *Model) storage(name string) (StorageOption, bool) {
	for _, s := range m.Storages {
		if s.Name == name {
			return s, true
		}
	}
	return StorageOption{}, false
}

// AgeMonths is the whole number of months from launch to now (never negative).
func AgeMonths(launch Month, now time.Time) int {
	a := (now.Year()-launch.Year)*12 + int(now.Month()) - launch.Month
	if a < 0 {
		return 0
	}
	return a
}

// Retention is the % of launch price kept at the given age, interpolated linearly between curve points.
// Past 60 months it falls 0.5 point a month, never below min(15, value at 60).
func Retention(curve [8]float64, age int) float64 {
	a := float64(age)
	if a <= curveAges[0] {
		return curve[0]
	}
	for i := 0; i < len(curveAges)-1; i++ {
		if a <= curveAges[i+1] {
			t := (a - curveAges[i]) / (curveAges[i+1] - curveAges[i])
			return curve[i] + t*(curve[i+1]-curve[i])
		}
	}
	r := curve[7] - 0.5*(a-60)
	return math.Max(r, math.Min(15, curve[7]))
}

// Line is one step of the price breakdown shown to the customer. The lines add up to the offer.
type Line struct {
	Label     string `json:"label"`
	AmountNpr int    `json:"amountNpr"`
}

// Result statuses.
const (
	StatusOK       = "ok"       // an online offer
	StatusManual   = "manual"   // needs a hands-on quote in the shop
	StatusRejected = "rejected" // we can't buy it
)

// Result is a priced phone.
type Result struct {
	Status   string
	Reason   string
	OfferNpr int
	Grade    string
	Review   bool // a technician double-checks before pickup
	Lines    []Line
}

func roundDown500(x float64) int {
	if x <= 0 {
		return 0
	}
	return int(math.Floor(x/500)) * 500
}

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func manual(reason string) Result   { return Result{Status: StatusManual, Reason: reason} }
func rejected(reason string) Result { return Result{Status: StatusRejected, Reason: reason} }

// CurveValue returns V for a storage variant at a given time (before any condition adjustments).
func (m *Model) CurveValue(storage string, now time.Time) (float64, int, bool) {
	st, ok := m.storage(storage)
	if !ok || len(m.Storages) == 0 {
		return 0, 0, false
	}
	t := m.tier()
	p0 := float64(m.Storages[0].LaunchNpr)
	pv := float64(st.LaunchNpr)
	age := AgeMonths(m.Launch, now)
	r := Retention(t.Curve, age) / 100

	// Storage factor S = 1 + k × (variant price ÷ base price − 1).
	k := 0.3
	switch {
	case t.class == budget:
		k = 0.8
	case age <= 24:
		k = 0.6
	case age <= 48:
		k = 0.45
	}
	s := 1 + k*(pv/p0-1)

	// New-price index I, only for moves larger than 5 %, clamped to 0.90–1.10.
	i := 1.0
	if m.CurrentNpr > 0 {
		ratio := float64(m.CurrentNpr) / p0
		if math.Abs(ratio-1) > 0.05 {
			i = clamp(1+0.5*(ratio-1), 0.90, 1.10)
		}
	}
	v := p0 * r * s * i
	// Never value a used phone above 90 % of what the same variant costs new today.
	if m.CurrentNpr > 0 {
		v = math.Min(v, 0.90*float64(m.CurrentNpr)*pv/p0)
	}
	return v, age, true
}

// gradeOf is the worst cosmetic grade of the parts we are not replacing.
func gradeOf(a Answers) string {
	rank := map[string]int{"A": 0, "B": 1, "C": 2, "D": 3}
	grade := "A"
	worse := func(g string) {
		if rank[g] > rank[grade] {
			grade = g
		}
	}
	switch a.Screen {
	case "light":
		worse("B")
	case "visible":
		worse("C")
	}
	switch a.Body {
	case "light":
		worse("B")
	case "visible":
		worse("C")
	case "heavy":
		worse("D")
	}
	return grade
}

// Price computes the offer for a fully answered questionnaire. Answers must already be validated.
func (m *Model) Price(storage string, a Answers, now time.Time) Result {
	t := m.tier()
	switch {
	case a.Account == "no":
		return rejected("We can't buy a phone that is still locked to an iCloud or Google account. Sign out, reset it, then get your quote.")
	case a.Registered == "no":
		return rejected("We only buy phones registered with NTA: unregistered phones can be blocked from Nepali networks.")
	case a.PowersOn == "no":
		return manual("A phone that doesn't switch on needs a hands-on parts quote. Bring it to the shop or message us on WhatsApp.")
	case a.Liquid == "yes":
		return manual("Liquid damage needs a technician's check before we can price it. Bring it to the shop or message us on WhatsApp.")
	case a.Body == "bent":
		return manual("A bent phone needs a hands-on parts quote. Bring it to the shop or message us on WhatsApp.")
	case a.Battery == "swollen":
		return manual("A swollen battery is a safety risk: keep the phone out of your pocket and bring it to the shop so we can quote it safely.")
	case m.ScreenManual && (a.Screen == "cracked" || a.Screen == "faulty"):
		return manual("Foldable screen damage needs a hands-on quote. Bring it to the shop or message us on WhatsApp.")
	}

	v, age, ok := m.CurveValue(storage, now)
	if !ok {
		return manual("We don't have an online price for that variant yet.")
	}
	b := t.BuyRatio
	if b*v < 8000 {
		return manual("This phone's value is too low for an online quote. We'll price it in the shop.")
	}
	c := m.costs()
	grade := gradeOf(a)
	g := gradeMultiplier[t.class][grade]
	res := Result{Status: StatusOK, Grade: grade}
	top := b * v
	res.Lines = append(res.Lines, Line{fmt.Sprintf("Like-new price for a %d-month-old %s · %s", age, m.Name, storage), int(math.Round(top))})
	if grade != "A" {
		res.Lines = append(res.Lines, Line{fmt.Sprintf("Condition grade %s (%s)", grade, gradeLabel[grade]), -int(math.Round(b * (1 - g) * v))})
	}

	// Value penalties shrink what the phone resells for: V' = V × Π(1 − p).
	vp := v
	penalty := func(label string, drop float64) {
		drop = clamp(drop, 0, vp)
		vp -= drop
		res.Lines = append(res.Lines, Line{label, -int(math.Round(b * g * drop))})
	}
	screenReplaced := a.Screen == "cracked" || a.Screen == "faulty"
	if has(a.Repairs, "screen_non_genuine") && !screenReplaced {
		p := m.NonGenuineScreenPenalty
		if p == 0 {
			p = 0.15
			if t.Platform == IOS {
				p = 0.20
			}
		}
		// Never charge more than fitting a genuine screen would cost.
		penalty("Non-original screen fitted", math.Min(p*vp, float64(c.Screen)))
	}
	if has(a.Repairs, "genuine_parts") {
		penalty("Parts replaced with genuine parts", 0.03*vp)
	}
	if has(a.Repairs, "board") {
		penalty("Past motherboard repair", 0.10*vp)
		res.Review = true
	}
	if t.Platform == IOS && a.Biometrics == "no" {
		penalty("Face ID / Touch ID not working", math.Max(0.30*vp, 10000))
	}
	if !has(a.Extras, "box") {
		penalty("No box", clamp(0.025*vp, 500, 3000))
	}
	if !has(a.Extras, "bill") {
		penalty("No bill", math.Min(0.03*vp, 5000))
	}

	// Repairs: cash we spend, plus a 10 % buffer for labour, failed parts and retesting.
	var repairs float64
	repair := func(label string, cost float64) {
		if cost <= 0 {
			return
		}
		amt := 1.10 * cost
		repairs += amt
		res.Lines = append(res.Lines, Line{label, -int(math.Round(amt))})
	}
	backCracked := a.Back == "cracked"
	switch {
	case screenReplaced && backCracked && m.FrontBackBundle:
		repair("Screen and back glass replacement", 0.87*float64(c.Screen+c.Back))
	default:
		if screenReplaced {
			repair("Screen replacement", float64(c.Screen))
		}
		if backCracked {
			repair("Back glass replacement", float64(c.Back))
		}
	}
	batteryShare, batteryLabel := m.batteryShare(a.Battery, age)
	if has(a.Repairs, "battery_non_genuine") {
		batteryShare, batteryLabel = 1, "Battery replacement (non-original battery fitted)"
	}
	repair(batteryLabel, batteryShare*float64(c.Battery))
	if t.Platform == Android && a.Biometrics == "no" {
		repair("Fingerprint sensor repair", float64(c.Fingerprint))
	}
	faultCost := map[string]struct {
		label string
		cost  int
	}{
		"rear_camera":  {"Rear camera repair", c.RearCamera},
		"front_camera": {"Front camera repair", c.FrontCamera},
		"speaker":      {"Loudspeaker repair", c.Speaker},
		"earpiece":     {"Earpiece repair", c.Earpiece},
		"microphone":   {"Microphone repair", c.Microphone},
		"charging":     {"Charging port repair", c.Port},
		"buttons":      {"Button repair", c.Button},
	}
	for _, f := range FaultOrder {
		if has(a.Faults, f) {
			repair(faultCost[f].label, float64(faultCost[f].cost))
		}
	}

	x := b*g*vp - repairs
	if m.ChargerInBox && !has(a.Extras, "charger") {
		flat := 1000.0
		if t.class == budget {
			flat = 500
		}
		x -= flat
		res.Lines = append(res.Lines, Line{"No original charger", -int(flat)})
	}

	// Keep at least Rs 2,500 between the fixed phone's resale value and what we pay.
	if margin := g*vp - repairs - x; margin < 2500 {
		x -= 2500 - margin
		res.Lines = append(res.Lines, Line{"Minimum handling margin", -int(math.Round(2500 - margin))})
	}
	if repairs > 0.40*b*g*vp || age > 60 {
		res.Review = true
	}

	// Parts floor: even a heavily damaged phone that powers on and is unlocked is worth its parts.
	f := t.floor(age)
	if t.Platform == Android && age > 60 {
		f = 0.08
	}
	if floor := f * b * v; x < floor {
		res.Lines = append(res.Lines, Line{"Parts value (minimum offer)", int(math.Round(floor - x))})
		x = floor
		res.Review = true
	}

	res.OfferNpr = roundDown500(x)
	if res.OfferNpr <= 0 {
		return manual("This phone needs a hands-on quote. Bring it to the shop or message us on WhatsApp.")
	}
	// Make the lines add up exactly to the offer.
	sum := 0
	for _, l := range res.Lines {
		sum += l.AmountNpr
	}
	if d := res.OfferNpr - sum; d != 0 {
		res.Lines = append(res.Lines, Line{"Rounded down to the nearest Rs 500", d})
	}
	return res
}

// batteryShare is the share of a battery replacement we deduct (iPhone bands, Android age rules).
func (m *Model) batteryShare(answer string, age int) (float64, string) {
	if m.tier().Platform == IOS {
		switch answer {
		case "90":
			return 0, ""
		case "85":
			return 0.35, "Battery health 85–89% (part of a battery replacement)"
		case "80":
			return 0.70, "Battery health 80–84% (most of a battery replacement)"
		case "below":
			return 1, "Battery below 80% or \"Service\" (battery replacement)"
		default: // "unknown": assume the 80–84% band; the check at pickup can only raise the price
			return 0.70, "Battery health not known (assumed 80–84%)"
		}
	}
	switch answer {
	case "normal":
		if age <= 36 {
			return 0, ""
		}
		return 0.35, "Battery over 3 years old (part of a battery replacement)"
	case "weak":
		return 1, "Weak battery (battery replacement)"
	default: // "unknown"
		switch {
		case age <= 24:
			return 0, ""
		case age <= 36:
			return 0.35, "Battery health not known (part of a battery replacement)"
		default:
			return 1, "Battery health not known on an older phone (battery replacement)"
		}
	}
}
