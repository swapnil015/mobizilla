package repairs

import (
	"testing"
	"time"
)

func ip(v int) *int { return &v }

func TestComputeQuote(t *testing.T) {
	screen := Issue{ID: "cracked-screen", Title: "Cracked screen", PriceFromNpr: ip(3500), Minutes: ip(45)}
	battery := Issue{ID: "battery", Title: "Dead or draining battery", PriceFromNpr: ip(1800), Minutes: ip(30)}
	water := Issue{ID: "water-damage", Title: "Water damage", Minutes: ip(1440)}
	other := Issue{ID: "something-else", Title: "Something else"}

	q := ComputeQuote([]Issue{screen})
	if q.PartsLabourNpr != 3500 || q.VatNpr != 455 || q.TotalNpr != 3955 || q.EstimatedMinutes != 45 || q.EstimatedLabel != "45 min" || q.NeedsDiagnosis || q.WarrantyDays != 90 {
		t.Fatalf("cracked screen quote wrong: %+v", q)
	}

	q = ComputeQuote([]Issue{screen, battery})
	if q.PartsLabourNpr != 5300 || q.VatNpr != 689 || q.TotalNpr != 5989 || q.EstimatedLabel != "1 h 15 min" || len(q.Lines) != 2 {
		t.Fatalf("two-issue quote wrong: %+v", q)
	}

	q = ComputeQuote([]Issue{battery, water})
	if q.PartsLabourNpr != 1800 || q.VatNpr != 234 || !q.NeedsDiagnosis || q.Lines[1].PriceNpr != 0 {
		t.Fatalf("water damage must add 0 and need diagnosis: %+v", q)
	}

	q = ComputeQuote([]Issue{other})
	if q.TotalNpr != 0 || !q.NeedsDiagnosis || q.EstimatedLabel != "After diagnosis" {
		t.Fatalf("something-else quote wrong: %+v", q)
	}
}

func TestVATRounding(t *testing.T) {
	cases := map[int]int{0: 0, 100: 13, 1000: 130, 1100: 143, 1150: 150 /* 149.5 -> 150 */, 3500: 455, 1: 0, 4: 1 /* 0.52 */}
	for in, want := range cases {
		if got := VAT(in); got != want {
			t.Errorf("VAT(%d)=%d want %d", in, got, want)
		}
	}
}

func TestDurationLabel(t *testing.T) {
	cases := map[int]string{30: "30 min", 60: "1 h", 75: "1 h 15 min", 1440: "24 h", 0: "After diagnosis"}
	for in, want := range cases {
		if got := DurationLabel(in); got != want {
			t.Errorf("DurationLabel(%d)=%q want %q", in, got, want)
		}
	}
}

func TestValidateDate(t *testing.T) {
	// Thursday 10 Dec 2026, 12:00 Nepal time.
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, nepal)
	ok := []string{"2026-12-10", "2026-12-11", "2027-01-08"}
	for _, d := range ok {
		if _, msg := ValidateDate(d, now, 30, true); msg != "" {
			t.Errorf("%s should be valid: %s", d, msg)
		}
	}
	bad := []string{"2026-12-09", "2026-12-12" /* Saturday */, "2027-01-10", "12/12/2026", "2026-13-01", ""}
	for _, d := range bad {
		if _, msg := ValidateDate(d, now, 30, true); msg == "" {
			t.Errorf("%s should be rejected", d)
		}
	}
}

func TestTimeSlots(t *testing.T) {
	if len(TimeSlots) != 9 || TimeSlots[0] != "10:00 – 11:00" || TimeSlots[8] != "18:00 – 19:00" {
		t.Fatalf("time slots wrong: %v", TimeSlots)
	}
}
