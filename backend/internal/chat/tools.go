package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"mobizilla/backend/internal/catalog"
	"mobizilla/backend/internal/httpx"
	"mobizilla/backend/internal/orders"
	"mobizilla/backend/internal/refs"
	"mobizilla/backend/internal/repairs"
	"mobizilla/backend/internal/tradein"
)

// KB is the read-only knowledge layer the assistant (Claude tools and the
// rule-based fallback) uses. Nothing here can write to the database.
type KB struct {
	Catalog *catalog.Service
	Repairs *repairs.Service
	TradeIn *tradein.Service
	Orders  *orders.Service
}

// toolDefs are the Claude tool definitions (JSON schema).
var toolDefs = []map[string]any{
	{
		"name":        "search_products",
		"description": "Search Mobizilla's live catalogue (refurbished phones, laptops, audio, accessories, spare parts, repair tools). Returns matching products with grade, price in NPR and exact stock count. Always call this before stating any price or availability.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":         map[string]any{"type": "string", "description": "Words to match in title/brand/specs, e.g. \"iPhone 13\" or \"MacBook\". Max 80 characters."},
				"category":      map[string]any{"type": "string", "enum": []string{"phones", "laptops", "audio", "accessories", "parts", "tools"}},
				"max_price_npr": map[string]any{"type": "integer", "description": "Only products at or below this price (NPR)."},
				"in_stock_only": map[string]any{"type": "boolean"},
			},
			"required":             []string{"query"},
			"additionalProperties": false,
		},
	},
	{
		"name":        "get_repair_price",
		"description": "Get repair-lab prices: starting price (NPR, before 13% VAT), typical duration and warranty for issues like cracked screen, battery, charging port, water damage, camera.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"issue":  map[string]any{"type": "string", "description": "Optional keyword for the problem, e.g. \"screen\" or \"battery\". Omit to list all issues."},
				"device": map[string]any{"type": "string", "description": "Optional device model, e.g. \"iPhone 12\"."},
			},
			"additionalProperties": false,
		},
	},
	{
		"name":        "get_tradein_quote",
		"description": "Get what Mobizilla pays for a used phone (sell or exchange): the 'up to' price per storage size and the price range for each condition (like_new, good, fair, cracked).",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"model":   map[string]any{"type": "string", "description": "Phone model, e.g. \"iPhone 13\" or \"Galaxy S21\"."},
				"storage": map[string]any{"type": "string", "description": "Optional storage like \"128 GB\"."},
			},
			"required":             []string{"model"},
			"additionalProperties": false,
		},
	},
	{
		"name":        "track_order",
		"description": "Look up an order's status. Requires BOTH the order reference (MZO-XXXXXX) and the phone number used at checkout. Ask the customer for whichever is missing; never guess.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"ref":   map[string]any{"type": "string", "description": "Order reference, e.g. MZO-7KQ2X9."},
				"phone": map[string]any{"type": "string", "description": "10-digit Nepali mobile number, e.g. 98XXXXXXXX."},
			},
			"required":             []string{"ref", "phone"},
			"additionalProperties": false,
		},
	},
}

// strictUnmarshal decodes tool input, rejecting unknown fields.
func strictUnmarshal(raw json.RawMessage, dst any) error {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// RunTool executes one tool call and returns a JSON result string.
func (kb *KB) RunTool(ctx context.Context, name string, input json.RawMessage) (string, error) {
	if len(input) > 4<<10 {
		return "", errors.New("input too large")
	}
	var out any
	var err error
	switch name {
	case "search_products":
		var in struct {
			Query       string `json:"query"`
			Category    string `json:"category"`
			MaxPriceNpr int    `json:"max_price_npr"`
			InStockOnly bool   `json:"in_stock_only"`
		}
		if err := strictUnmarshal(input, &in); err != nil {
			return "", errors.New("invalid input")
		}
		out, err = kb.searchProducts(ctx, in.Query, in.Category, in.MaxPriceNpr, in.InStockOnly)
	case "get_repair_price":
		var in struct {
			Issue  string `json:"issue"`
			Device string `json:"device"`
		}
		if err := strictUnmarshal(input, &in); err != nil {
			return "", errors.New("invalid input")
		}
		out, err = kb.repairPrices(ctx, in.Issue)
	case "get_tradein_quote":
		var in struct {
			Model   string `json:"model"`
			Storage string `json:"storage"`
		}
		if err := strictUnmarshal(input, &in); err != nil {
			return "", errors.New("invalid input")
		}
		out, err = kb.tradeInQuote(ctx, in.Model, in.Storage)
	case "track_order":
		var in struct {
			Ref   string `json:"ref"`
			Phone string `json:"phone"`
		}
		if err := strictUnmarshal(input, &in); err != nil {
			return "", errors.New("invalid input")
		}
		out, err = kb.trackOrder(ctx, in.Ref, in.Phone)
	default:
		return "", fmt.Errorf("unknown tool")
	}
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(out)
	return string(b), err
}

type productHit struct {
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	Category  string `json:"category"`
	Grade     string `json:"grade"`
	PriceNpr  int    `json:"priceNpr"`
	MrpNpr    int    `json:"mrpNpr"`
	Stock     int    `json:"stock"`
	Highlight string `json:"highlight"`
	URL       string `json:"url"`
}

var validCategories = map[string]bool{"phones": true, "laptops": true, "audio": true, "accessories": true, "parts": true, "tools": true}

func (kb *KB) searchProducts(ctx context.Context, query, category string, maxPrice int, inStock bool) (any, error) {
	q, ok := httpx.CleanLine(query, 80)
	if !ok {
		return nil, errors.New("query too long")
	}
	if category != "" && !validCategories[category] {
		category = ""
	}
	if maxPrice < 0 || maxPrice > 10_000_000 {
		maxPrice = 0
	}
	items, err := kb.Catalog.Search(ctx, catalog.ListParams{Category: category, Q: q, Sort: "price_asc", Limit: 10, MaxPrice: maxPrice, InStock: inStock})
	if err != nil {
		return nil, err
	}
	hits := make([]productHit, 0, len(items))
	for _, p := range items {
		hits = append(hits, productHit{Title: p.Title, Slug: p.Slug, Category: p.Category, Grade: p.Badge.Label, PriceNpr: p.PriceNpr,
			MrpNpr: p.MrpNpr, Stock: p.Stock, Highlight: p.Highlight, URL: "/products/" + p.Slug})
	}
	return map[string]any{"results": hits, "count": len(hits)}, nil
}

type repairHit struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	PriceFromNpr *int   `json:"priceFromNpr"`
	Duration     string `json:"duration"`
	Note         string `json:"note,omitempty"`
}

func (kb *KB) repairPrices(ctx context.Context, issue string) (any, error) {
	all, err := kb.Repairs.Issues(ctx)
	if err != nil {
		return nil, err
	}
	key := strings.ToLower(strings.TrimSpace(issue))
	if len(key) > 60 {
		key = key[:60]
	}
	var hits []repairHit
	for _, is := range all {
		if key != "" && !issueMatches(is, key) {
			continue
		}
		h := repairHit{ID: is.ID, Title: is.Title, PriceFromNpr: is.PriceFromNpr, Duration: "after diagnosis"}
		if is.Minutes != nil {
			h.Duration = repairs.DurationLabel(*is.Minutes)
		}
		if is.Label != nil {
			h.Note = *is.Label
		}
		hits = append(hits, h)
	}
	if len(hits) == 0 { // unknown keyword: return everything
		return kb.repairPrices(ctx, "")
	}
	return map[string]any{"issues": hits, "vatPercent": repairs.VATPercent, "warrantyDays": repairs.WarrantyDays,
		"notes": "Prices are starting prices before 13% VAT. Diagnosis is free. Lab open Sun–Fri 10:00–19:00. Book at /repair."}, nil
}

func issueMatches(is repairs.Issue, key string) bool {
	t := strings.ToLower(is.Title + " " + is.ID)
	for _, w := range strings.Fields(key) {
		if strings.Contains(t, w) {
			return true
		}
		for _, kw := range issueKeywords[is.ID] {
			if strings.Contains(w, kw) || (strings.Contains(kw, w) && len(w) >= 4) {
				return true
			}
		}
	}
	return false
}

type tradeInResult struct {
	Model    string           `json:"model"`
	Storages []tradeInStorage `json:"storages"`
	Note     string           `json:"note"`
}

type tradeInStorage struct {
	Storage    string            `json:"storage"`
	UpToNpr    int               `json:"upToNpr"`
	Conditions map[string][2]int `json:"conditionRangesNpr,omitempty"`
	Status     string            `json:"status,omitempty"`
	Reason     string            `json:"reason,omitempty"`
}

// findTradeInModel matches free text against trade-in model names (longest match wins).
func findTradeInModel(models []tradein.PricedModel, text string) *tradein.PricedModel {
	toks := tokenSet(text)
	var best *tradein.PricedModel
	bestLen := 0
	for i := range models {
		m := &models[i]
		nameToks := tokens(m.Name)
		all := len(nameToks) > 0
		for _, t := range nameToks {
			if !toks[t] {
				all = false
				break
			}
		}
		// Also accept "S21" for "Galaxy S21": every token except a leading brand-family word.
		if !all && len(nameToks) > 1 {
			all = true
			for _, t := range nameToks[1:] {
				if !toks[t] {
					all = false
					break
				}
			}
			if all && !hasDigit(nameToks[len(nameToks)-1]) {
				all = false
			}
		}
		if all && len(nameToks) > bestLen {
			best, bestLen = m, len(nameToks)
		}
		if strings.EqualFold(strings.TrimSpace(text), m.ID) {
			return m
		}
	}
	return best
}

func (kb *KB) tradeInQuote(ctx context.Context, model, storage string) (any, error) {
	models, err := kb.TradeIn.AllPriced(ctx)
	if err != nil {
		return nil, err
	}
	m := findTradeInModel(models, model)
	if m == nil {
		names := make([]string, 0, len(models))
		for _, x := range models {
			names = append(names, x.Name)
		}
		sort.Strings(names)
		return map[string]any{"found": false, "message": "No online price for that model. A human can quote it on WhatsApp.", "knownModels": names}, nil
	}
	res := tradeInResult{Model: m.Name, Note: "Ranges assume a working, unlocked, NTA-registered phone; the low end assumes no box or bill and a worn battery. Answering the questions on /sell gives one exact price with a line-by-line breakdown, locked for 48 hours and confirmed at pickup."}
	want := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(storage), " ", ""))
	for _, st := range m.Storages {
		if want != "" && strings.ReplaceAll(strings.ToUpper(st), " ", "") != want {
			continue
		}
		ts := tradeInStorage{Storage: st, Conditions: map[string][2]int{}}
		for _, c := range tradein.Conditions {
			q, err := kb.TradeIn.Quote(m.ID, st, c.ID, nil)
			if err != nil {
				return nil, err
			}
			if q.Status != tradein.StatusOK {
				if c.ID == "like_new" {
					ts.Status, ts.Reason, ts.Conditions = q.Status, q.Reason, nil
					break
				}
				continue
			}
			if c.ID == "like_new" {
				ts.UpToNpr = q.MaxNpr
			}
			ts.Conditions[c.ID] = [2]int{q.MinNpr, q.MaxNpr}
		}
		res.Storages = append(res.Storages, ts)
	}
	if len(res.Storages) == 0 && want != "" {
		return kb.tradeInQuote(ctx, m.Name, "")
	}
	return res, nil
}

var statusLabels = map[string]string{
	"pending_payment": "waiting for payment",
	"confirmed":       "confirmed and being prepared",
	"shipped":         "on the way",
	"delivered":       "delivered",
	"cancelled":       "cancelled",
}

func (kb *KB) trackOrder(ctx context.Context, ref, phone string) (any, error) {
	ref = strings.ToUpper(strings.TrimSpace(ref))
	p, ok := httpx.NormalizePhone(phone)
	notFound := map[string]any{"found": false, "message": "No order matches that reference and phone number."}
	if !ok || !refs.ValidOrder(ref) {
		return notFound, nil
	}
	t, err := kb.Orders.Track(ctx, ref, p)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return notFound, nil
	}
	return map[string]any{"found": true, "ref": t.Ref, "status": statusLabels[t.Status], "createdAt": t.CreatedAt, "totalNpr": t.TotalNpr}, nil
}
