package catalog

import "testing"

func TestDerivedPriceFields(t *testing.T) {
	mk := func(cat string, price int) Product {
		r := Row{p: Product{Category: cat, PriceNpr: price}, stock: 1}
		return r.Product()
	}
	if p := mk("laptops", 92000); p.PayOnDelivery || p.MonthlyNpr == nil || *p.MonthlyNpr != 7667 {
		t.Fatalf("laptop: %+v", p)
	}
	if p := mk("audio", 6800); p.PayOnDelivery || p.MonthlyNpr == nil || *p.MonthlyNpr != 567 {
		t.Fatalf("headphones get a monthly price regardless of amount: %+v", p)
	}
	for _, cat := range []string{"parts", "tools", "accessories"} {
		if p := mk(cat, 14500); !p.PayOnDelivery || p.MonthlyNpr != nil {
			t.Fatalf("%s must be pay on delivery: %+v", cat, p)
		}
	}
	if p := (&Row{p: Product{Category: "phones", PriceNpr: 1}}).Product(); p.InStock || p.Specs == nil {
		t.Fatal("zero stock must be inStock=false and specs non-nil")
	}
}

func TestEscapeLike(t *testing.T) {
	if got := EscapeLike(`50%_off\`); got != `50\%\_off\\` {
		t.Fatalf("got %q", got)
	}
}

func TestBuildUsesOnlyPlaceholders(t *testing.T) {
	cond, args, order := ListParams{Category: "phones", Q: "iphone'; DROP TABLE users;--", Sort: "nonsense", MaxPrice: 60000}.build()
	if len(args) != 6 || args[0] != "phones" || order != sortClauses["featured"] {
		t.Fatalf("args=%v order=%s", args, order)
	}
	for _, bad := range []string{"DROP", "iphone"} {
		for i := 0; i+len(bad) <= len(cond); i++ {
			if cond[i:i+len(bad)] == bad {
				t.Fatalf("user text leaked into SQL: %s", cond)
			}
		}
	}
}
