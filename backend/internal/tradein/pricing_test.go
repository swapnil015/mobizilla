package tradein

import (
	"math"
	"testing"
	"time"
)

// dec2026 is the date the report's worked examples are priced at.
var dec2026 = time.Date(2026, 12, 15, 12, 0, 0, 0, nepal)

// clean is a working, unlocked phone with everything included and no faults.
func clean(p Platform) Answers {
	a := Answers{PowersOn: "yes", Account: "yes", Registered: "yes", Liquid: "no", Screen: "flawless", Back: "intact",
		Body: "flawless", Biometrics: "yes", Faults: []string{}, Repairs: []string{}, Extras: []string{"box", "bill", "charger"}}
	if p == IOS {
		a.Battery = "90"
	} else {
		a.Battery = "normal"
	}
	return a
}

func lineSum(r Result) int {
	s := 0
	for _, l := range r.Lines {
		s += l.AmountNpr
	}
	return s
}

// The six worked examples from "Used phone depreciation and damage maths" (December 2026).
func TestWorkedExamples(t *testing.T) {
	cases := []struct {
		name, model, storage string
		edit                 func(*Answers)
		wantV                float64
		want                 int
	}{
		{"iPhone 15 Pro Max, light wear, battery 82%", "iphone-15-pro-max", "256 GB", func(a *Answers) {
			a.Body, a.Battery = "light", "80"
		}, 109161, 76000},
		{"iPhone 13, light wear, cracked back, battery 87%, no box", "iphone-13", "128 GB", func(a *Answers) {
			a.Body, a.Battery, a.Back = "light", "85", "cracked"
			a.Extras = []string{"bill"}
		}, 43467, 22000},
		{"Galaxy S24 Ultra, cracked screen, light wear", "galaxy-s24-ultra", "256 GB", func(a *Answers) {
			a.Screen, a.Body = "cracked", "light"
		}, 102983, 22000},
		{"Redmi Note 14 Pro, light wear, no box", "redmi-note-14-pro", "256 GB", func(a *Answers) {
			a.Body, a.Battery = "light", "unknown"
			a.Extras = []string{"bill", "charger"}
		}, 27133, 18000},
		{"iPhone 16 Pro Max, Unknown display, no bill, battery 86%", "iphone-16-pro-max", "256 GB", func(a *Answers) {
			a.Battery = "85"
			a.Repairs = []string{"screen_non_genuine"}
			a.Extras = []string{"box"}
		}, 143569, 88000},
		{"Galaxy A55, cracked screen, visible wear, weak battery", "galaxy-a55", "256 GB", func(a *Answers) {
			a.Screen, a.Body, a.Battery = "cracked", "visible", "weak"
		}, 37484, 3500},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := FindModel(c.model)
			if m == nil {
				t.Fatalf("model %s missing", c.model)
			}
			v, _, ok := m.CurveValue(c.storage, dec2026)
			if !ok || math.Abs(v-c.wantV) > 2 {
				t.Errorf("V = %.0f, want %.0f", v, c.wantV)
			}
			a := clean(m.tier().Platform)
			c.edit(&a)
			if f := a.Invalid(m.tier().Platform); f != "" {
				t.Fatalf("answers invalid at %s", f)
			}
			r := m.Price(c.storage, a, dec2026)
			if r.Status != StatusOK || r.OfferNpr != c.want {
				t.Errorf("offer = %d (%s %s), want %d\n%+v", r.OfferNpr, r.Status, r.Reason, c.want, r.Lines)
			}
			if lineSum(r) != r.OfferNpr {
				t.Errorf("breakdown adds to %d, offer %d", lineSum(r), r.OfferNpr)
			}
		})
	}
}

func TestRetention(t *testing.T) {
	pro := Tiers["iphone-pro-max"].Curve
	cases := []struct {
		age  int
		want float64
	}{
		{0, 90}, {3, 90}, {12, 83}, {39, 46.75}, {60, 36}, {66, 33}, {200, 15},
	}
	for _, c := range cases {
		if got := Retention(pro, c.age); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Retention(%d) = %v, want %v", c.age, got, c.want)
		}
	}
	// A curve that ends below 15 % never climbs back up to the 15 % floor.
	if got := Retention(Tiers["infinix-tecno-itel"].Curve, 80); got != 8 {
		t.Errorf("budget tail = %v, want 8", got)
	}
}

func TestAgeMonths(t *testing.T) {
	if got := AgeMonths(Month{2023, 9}, dec2026); got != 39 {
		t.Errorf("got %d", got)
	}
	if got := AgeMonths(Month{2027, 1}, dec2026); got != 0 {
		t.Errorf("future launch: got %d", got)
	}
}

func TestStorageAndPriceIndex(t *testing.T) {
	m := FindModel("iphone-15-pro-max")
	base, _, _ := m.CurveValue("256 GB", dec2026)
	big, _, _ := m.CurveValue("1 TB", dec2026)
	// 39 months: k = 0.45, so 1 TB adds 45 % of its launch premium (309,500 / 233,500 − 1).
	want := base * (1 + 0.45*(309500.0/233500-1))
	if math.Abs(big-want) > 1 {
		t.Errorf("1 TB V = %.0f, want %.0f", big, want)
	}
	// A56: launch 65,999, now 71,999 (+9.1 %) → I = 1.0455.
	a56 := FindModel("galaxy-a56")
	v, age, _ := a56.CurveValue("256 GB", dec2026)
	r := Retention(Tiers["galaxy-a-mid"].Curve, age) / 100
	if math.Abs(v-65999*r*(1+0.5*(71999.0/65999-1))) > 1 {
		t.Errorf("A56 V = %.0f", v)
	}
}

func TestRejectionsAndManual(t *testing.T) {
	m := FindModel("iphone-13")
	cases := []struct {
		edit   func(*Answers)
		status string
	}{
		{func(a *Answers) { a.Account = "no" }, StatusRejected},
		{func(a *Answers) { a.Registered = "no" }, StatusRejected},
		{func(a *Answers) { a.PowersOn = "no" }, StatusManual},
		{func(a *Answers) { a.Liquid = "yes" }, StatusManual},
		{func(a *Answers) { a.Body = "bent" }, StatusManual},
		{func(a *Answers) { a.Registered = "unsure" }, StatusOK},
	}
	for i, c := range cases {
		a := clean(IOS)
		c.edit(&a)
		if r := m.Price("128 GB", a, dec2026); r.Status != c.status {
			t.Errorf("case %d: status %s, want %s", i, r.Status, c.status)
		}
	}
	a := clean(Android)
	a.Battery = "swollen"
	if r := FindModel("galaxy-s24").Price("128 GB", a, dec2026); r.Status != StatusManual {
		t.Errorf("swollen battery: %s", r.Status)
	}
	a = clean(Android)
	a.Screen = "cracked"
	if r := FindModel("galaxy-z-fold6").Price("256 GB", a, dec2026); r.Status != StatusManual {
		t.Errorf("foldable screen: %s", r.Status)
	}
}

func TestDeductionsOnlyLowerThePrice(t *testing.T) {
	m := FindModel("iphone-15")
	best := m.Price("128 GB", clean(IOS), dec2026).OfferNpr
	edits := []func(*Answers){
		func(a *Answers) { a.Screen = "light" },
		func(a *Answers) { a.Screen = "cracked" },
		func(a *Answers) { a.Back = "cracked" },
		func(a *Answers) { a.Battery = "below" },
		func(a *Answers) { a.Battery = "unknown" },
		func(a *Answers) { a.Biometrics = "no" },
		func(a *Answers) { a.Faults = []string{"rear_camera", "charging"} },
		func(a *Answers) { a.Repairs = []string{"board"} },
		func(a *Answers) { a.Extras = []string{} },
	}
	for i, e := range edits {
		a := clean(IOS)
		e(&a)
		r := m.Price("128 GB", a, dec2026)
		if r.Status != StatusOK || r.OfferNpr >= best || r.OfferNpr%500 != 0 || lineSum(r) != r.OfferNpr {
			t.Errorf("edit %d: offer %d (%s), best %d", i, r.OfferNpr, r.Status, best)
		}
	}
}

func TestFloorAndLowValue(t *testing.T) {
	// Everything broken still pays the parts floor.
	m := FindModel("iphone-14")
	a := clean(IOS)
	a.Screen, a.Back, a.Battery, a.Biometrics = "faulty", "cracked", "below", "no"
	a.Faults = FaultOrder
	r := m.Price("128 GB", a, dec2026)
	v, age, _ := m.CurveValue("128 GB", dec2026)
	if r.Status != StatusOK || r.OfferNpr != roundDown500(iPhoneFloor(age)*0.84*v) {
		t.Errorf("floor offer %d for V %.0f", r.OfferNpr, v)
	}
	if !r.Review {
		t.Error("floor offers need review")
	}
	// Anything worth under Rs 8,000 to us is quoted in the shop.
	if got := FindModel("redmi-note-13-pro").Price("256 GB", clean(Android), time.Date(2032, 1, 1, 0, 0, 0, 0, nepal)); got.Status != StatusManual {
		t.Errorf("low value: %s %d", got.Status, got.OfferNpr)
	}
}

func TestQuickPriceRange(t *testing.T) {
	m := FindModel("iphone-13")
	prev := math.MaxInt
	for _, c := range Conditions {
		lo, hi := m.QuickPrice("128 GB", c.ID, dec2026)
		if lo.Status != StatusOK || lo.OfferNpr > hi.OfferNpr || hi.OfferNpr > prev {
			t.Errorf("%s: %d–%d (prev max %d)", c.ID, lo.OfferNpr, hi.OfferNpr, prev)
		}
		prev = hi.OfferNpr
	}
}

func TestAnswersValidation(t *testing.T) {
	a := clean(IOS)
	if f := a.Invalid(IOS); f != "" {
		t.Fatalf("clean iOS invalid at %s", f)
	}
	if f := a.Invalid(Android); f != "battery" {
		t.Errorf("iOS battery band on Android: got %q", f)
	}
	b := clean(IOS)
	b.Extras = []string{"box", "box"}
	if f := b.Invalid(IOS); f != "extras" {
		t.Errorf("duplicate extra: got %q", f)
	}
	b = clean(IOS)
	b.Faults = []string{"antenna"}
	if f := b.Invalid(IOS); f != "faults" {
		t.Errorf("unknown fault: got %q", f)
	}
	b = clean(IOS)
	b.Screen = ""
	if f := b.Invalid(IOS); f != "screen" {
		t.Errorf("missing screen: got %q", f)
	}
}

func TestCatalogueIsSane(t *testing.T) {
	for _, m := range Catalogue {
		prev := 0
		for _, s := range m.Storages {
			if s.LaunchNpr <= prev {
				t.Errorf("%s: storage prices must rise (%s)", m.ID, s.Name)
			}
			prev = s.LaunchNpr
		}
		if c := m.costs(); c.Battery == 0 || c.Back == 0 || c.Port == 0 || c.RearCamera == 0 || (c.Screen == 0 && !m.ScreenManual) {
			t.Errorf("%s: missing repair costs %+v", m.ID, c)
		}
		if !storageRe.MatchString(m.Storages[0].Name) || !modelIDRe.MatchString(m.ID) {
			t.Errorf("%s: id or storage fails the request validators", m.ID)
		}
	}
}
