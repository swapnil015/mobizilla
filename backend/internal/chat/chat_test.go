package chat

import (
	"testing"

	"mobizilla/backend/internal/tradein"
)

func TestFormatNPR(t *testing.T) {
	cases := map[int]string{0: "0", 950: "950", 1100: "1,100", 57500: "57,500", 100000: "1,00,000", 104000: "1,04,000", 1234567: "12,34,567", 12345678: "1,23,45,678"}
	for in, want := range cases {
		if got := FormatNPR(in); got != want {
			t.Errorf("FormatNPR(%d)=%q want %q", in, got, want)
		}
	}
	if Rs(57500) != "Rs 57,500" {
		t.Error(Rs(57500))
	}
}

func TestParseBudget(t *testing.T) {
	cases := map[string]int{
		"Any iPhone 13 under Rs 60k?": 60000,
		"below 1 lakh please":         100000,
		"under Rs. 45,000":            45000,
		"budget is 30000":             30000,
		"something under 60":          60000,
		"iPhone 13 price":             0,
	}
	for in, want := range cases {
		if got, _ := parseBudget(in); got != want {
			t.Errorf("parseBudget(%q)=%d want %d", in, got, want)
		}
	}
}

func TestFindTradeInModel(t *testing.T) {
	models := []tradein.PricedModel{
		{ID: "iphone-13", Name: "iPhone 13"}, {ID: "iphone-13-pro", Name: "iPhone 13 Pro"}, {ID: "galaxy-s21", Name: "Galaxy S21"},
	}
	cases := map[string]string{
		"What's my Galaxy S21 worth?":      "galaxy-s21",
		"sell my s21":                      "galaxy-s21",
		"how much for iphone 13 pro 256gb": "iphone-13-pro",
		"iPhone 13":                        "iphone-13",
		"sell my nokia 3310":               "",
	}
	for in, want := range cases {
		got := findTradeInModel(models, in)
		id := ""
		if got != nil {
			id = got.ID
		}
		if id != want {
			t.Errorf("%q: got %q want %q", in, id, want)
		}
	}
}
