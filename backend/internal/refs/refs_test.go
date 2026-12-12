package refs

import (
	"regexp"
	"testing"
)

func TestNew(t *testing.T) {
	re := regexp.MustCompile(`^MZO-[2-9A-HJ-NP-Z]{6}$`)
	seen := map[string]bool{}
	for i := 0; i < 2000; i++ {
		r := New(Order)
		if !re.MatchString(r) || !ValidOrder(r) {
			t.Fatalf("bad ref %q", r)
		}
		seen[r] = true
	}
	if len(seen) < 1990 {
		t.Fatalf("too many collisions: %d unique of 2000", len(seen))
	}
	for _, bad := range []string{"MZO-0OI1AB", "mzo-ABCDEF", "MZO-ABCDE", "MZR-ABCDEF"} {
		if ValidOrder(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}
