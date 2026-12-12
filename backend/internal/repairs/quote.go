// Package repairs serves the repair-lab catalogue, quotes and bookings.
package repairs

import "strconv"

// VATPercent is Nepal's VAT rate (13 %).
const VATPercent = 13

// WarrantyDays on every repair.
const WarrantyDays = 90

// Issue is a repairable problem with a starting price.
type Issue struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	PriceFromNpr *int    `json:"priceFromNpr"`
	Minutes      *int    `json:"minutes"`
	Label        *string `json:"label"`
}

// QuoteLine is one priced issue.
type QuoteLine struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	PriceNpr int    `json:"priceNpr"`
}

// Quote is the server-computed estimate.
type Quote struct {
	Lines            []QuoteLine `json:"lines"`
	PartsLabourNpr   int         `json:"partsLabourNpr"`
	VatNpr           int         `json:"vatNpr"`
	TotalNpr         int         `json:"totalNpr"`
	EstimatedMinutes int         `json:"estimatedMinutes"`
	EstimatedLabel   string      `json:"estimatedLabel"`
	WarrantyDays     int         `json:"warrantyDays"`
	NeedsDiagnosis   bool        `json:"needsDiagnosis"`
}

// VAT returns round(amount * 13 / 100) with half-up rounding in integer maths.
func VAT(amount int) int { return (amount*VATPercent + 50) / 100 }

// ComputeQuote prices the given issues. Issues without a fixed price add 0 and
// flag the quote as needing diagnosis. Durations are summed.
func ComputeQuote(issues []Issue) Quote {
	q := Quote{Lines: make([]QuoteLine, 0, len(issues)), WarrantyDays: WarrantyDays}
	for _, is := range issues {
		price := 0
		if is.PriceFromNpr != nil {
			price = *is.PriceFromNpr
		} else {
			q.NeedsDiagnosis = true
		}
		if is.Minutes != nil {
			q.EstimatedMinutes += *is.Minutes
		}
		q.Lines = append(q.Lines, QuoteLine{ID: is.ID, Title: is.Title, PriceNpr: price})
		q.PartsLabourNpr += price
	}
	q.VatNpr = VAT(q.PartsLabourNpr)
	q.TotalNpr = q.PartsLabourNpr + q.VatNpr
	q.EstimatedLabel = DurationLabel(q.EstimatedMinutes)
	return q
}

// DurationLabel renders minutes as "45 min", "1 h", "1 h 30 min", "24 h".
func DurationLabel(m int) string {
	switch {
	case m <= 0:
		return "After diagnosis"
	case m < 60:
		return strconv.Itoa(m) + " min"
	case m%60 == 0:
		return strconv.Itoa(m/60) + " h"
	default:
		return strconv.Itoa(m/60) + " h " + strconv.Itoa(m%60) + " min"
	}
}
