package chat

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"mobizilla/backend/internal/catalog"
	"mobizilla/backend/internal/httpx"
	"mobizilla/backend/internal/refs"
	"mobizilla/backend/internal/repairs"
	"mobizilla/backend/internal/tradein"
)

// Reply is the chat response.
type Reply struct {
	Reply       string   `json:"reply"`
	Suggestions []string `json:"suggestions"`
}

const humanSuggestion = "Talk to a human"

var defaultSuggestions = []string{"What's my Galaxy S24 worth?", "Screen repair price for iPhone 12?", "Where is my order?", humanSuggestion}

// tokens lower-cases text and splits it into alphanumeric words.
func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func tokenSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, t := range tokens(s) {
		m[t] = true
	}
	return m
}

func hasDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

func containsAny(text string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(text, w) {
			return true
		}
	}
	return false
}

var issueKeywords = map[string][]string{
	"battery":        {"battery", "drain", "draining", "backup", "ब्याट्री"},
	"cracked-screen": {"screen", "display", "glass", "crack", "touch", "स्क्रिन"},
	"water-damage":   {"water", "wet", "liquid", "rain", "पानी"},
	"power-button":   {"power button", "power key"},
	"ear-speaker":    {"ear speaker", "speaker", "can't hear", "cannot hear"},
	"charging-port":  {"charging port", "port", "not charging", "charging", "charger"},
	"microphone":     {"mic", "microphone"},
	"home-button":    {"home button"},
	"camera":         {"camera", "lens"},
}

// issueOrder makes multi-word keywords win over generic ones ("charging port" before "screen").
var issueOrder = []string{"power-button", "home-button", "ear-speaker", "microphone", "charging-port", "water-damage", "camera", "battery", "cracked-screen"}

var (
	budgetRe  = regexp.MustCompile(`(?i)(?:under|below|less than|within|upto|up to|max(?:imum)?|budget(?: of| is)?|<|भित्र)\s*(?:rs\.?|npr|रु\.?)?\s*([0-9][0-9,]*(?:\.[0-9]+)?)\s*(k|lakhs?|lacs?|l)?\b`)
	storageRe = regexp.MustCompile(`(?i)\b([0-9]{2,4})\s*(gb|tb)\b`)
	refRe     = regexp.MustCompile(`(?i)\bMZO-?([2-9A-HJ-NP-Z]{6})\b`)
	phoneRe   = regexp.MustCompile(`(?:\+?977[\s-]?)?(9[678][0-9]{8})`)
)

// parseBudget extracts "under Rs 60k" style limits; it returns the limit and the text without that phrase.
func parseBudget(text string) (int, string) {
	m := budgetRe.FindStringSubmatchIndex(text)
	if m == nil {
		return 0, text
	}
	num := strings.ReplaceAll(text[m[2]:m[3]], ",", "")
	f, err := strconv.ParseFloat(num, 64)
	if err != nil || f <= 0 {
		return 0, text
	}
	if m[4] >= 0 {
		switch strings.ToLower(text[m[4]:m[5]])[0] {
		case 'k':
			f *= 1000
		case 'l':
			f *= 100000
		}
	}
	if f < 100 { // "under 60" almost certainly means thousands
		f *= 1000
	}
	if f > 10_000_000 {
		return 0, text
	}
	return int(f), text[:m[0]] + " " + text[m[1]:]
}

var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an the any anything some do does did you u have has got is are was be in on of for to at by with and or
		stock available availability price prices cost costs how much what whats what's which rs npr k lakh under below less than within
		hey hi hello namaste dai daino dino please pls i me my we our your want need looking buy get show tell about there
		phone phones mobile mobiles one ones new used second hand refurbished cheap cheapest best good right now today it this that
		can could would will sell selling`) {
		stopwords[w] = true
	}
}

// productVocab gates categories that should only match when explicitly asked for.
var productVocab = map[string][]string{
	"accessories": {"case", "cover", "charger", "cable", "adapter", "accessor", "glass protector", "tempered"},
	"parts":       {"part", "display", "screen", "oled", "lcd", "battery", "port", "flex"},
	"tools":       {"tool", "screwdriver", "kit", "pick", "opening"},
}

var gradeOrder = map[string]int{"GRADE A": 0, "GRADE B": 1, "OPEN BOX": 2, "NEW": 3, "ORIGINAL": 4}

func prettyGrade(label string) string {
	switch label {
	case "GRADE A":
		return "Grade A"
	case "GRADE B":
		return "Grade B"
	case "OPEN BOX":
		return "Open box"
	case "NEW":
		return "New"
	case "ORIGINAL":
		return "Original"
	}
	return label
}

// Fallback answers from the database without an LLM.
func (kb *KB) Fallback(ctx context.Context, text string) (Reply, error) {
	t := strings.ToLower(text)
	switch {
	case containsAny(t, "human", "person", "agent", "whatsapp", "call you", "talk to someone", "staff", "manche"):
		return Reply{Reply: "Sure. Tap \"Talk to a human\" to chat with our team on WhatsApp. We reply Sun–Fri, 10:00–19:00.", Suggestions: []string{humanSuggestion}}, nil
	case containsAny(t, "hold one", "hold it", "reserve", "keep one", "hold for"):
		return Reply{Reply: "Happy to hold one for you for 24 hours. Send us the model on WhatsApp with your name, and we'll keep it aside until you can visit or pay.", Suggestions: []string{humanSuggestion}}, nil
	case refRe.MatchString(text) || containsAny(t, "my order", "track", "order status", "where is my", "delivery status", "अर्डर"):
		return kb.fallbackTrack(ctx, text)
	case containsAny(t, "sell", "worth", "trade", "exchange", "buy back", "buyback", "how much will you pay", "how much can i get", "बेच", "साट"):
		return kb.fallbackTradeIn(ctx, text)
	case containsAny(t, "repair", "fix", "broken", "crack", "replace", "not working", "dead", "water", "damage", "बिग्र", "मर्मत"):
		return kb.fallbackRepair(ctx, text)
	}
	if r, ok, err := kb.fallbackProducts(ctx, text); err != nil || ok {
		return r, err
	}
	if containsAny(t, "hi", "hello", "namaste", "hey", "नमस्ते") {
		return Reply{Reply: "Namaste! I'm dAIno. I can check live stock and prices, quote a trade-in, price a repair or find your order. What can I help with?", Suggestions: defaultSuggestions}, nil
	}
	return Reply{
		Reply:       "I can help with stock and prices, repair quotes, trade-in values and order tracking. For anything else, our team is a tap away on WhatsApp.",
		Suggestions: defaultSuggestions,
	}, nil
}

func (kb *KB) fallbackTrack(ctx context.Context, text string) (Reply, error) {
	m := refRe.FindStringSubmatch(text)
	p := phoneRe.FindStringSubmatch(text)
	if m == nil || p == nil {
		return Reply{Reply: "I can check that. Please send your order reference (it looks like MZO-7KQ2X9) and the phone number you used at checkout.", Suggestions: []string{humanSuggestion}}, nil
	}
	ref := refs.Order + strings.ToUpper(m[1])
	t, err := kb.Orders.Track(ctx, ref, p[1])
	if err != nil {
		return Reply{}, err
	}
	if t == nil {
		return Reply{Reply: "I couldn't find an order with that reference and phone number. Please double-check both, or talk to a human on WhatsApp.", Suggestions: []string{humanSuggestion}}, nil
	}
	created, _ := time.Parse(time.RFC3339, t.CreatedAt)
	return Reply{Reply: "Order " + t.Ref + " is " + statusLabels[t.Status] + ". Placed on " + created.In(nepalTZ).Format("2 Jan 2006") +
		", total " + Rs(t.TotalNpr) + ".", Suggestions: []string{humanSuggestion}}, nil
}

var nepalTZ = time.FixedZone("NPT", 5*3600+45*60)

func (kb *KB) fallbackTradeIn(ctx context.Context, text string) (Reply, error) {
	models, err := kb.TradeIn.AllPriced(ctx)
	if err != nil {
		return Reply{}, err
	}
	m := findTradeInModel(models, text)
	if m == nil {
		return Reply{Reply: "Which phone is it? Tell me the model and storage (e.g. \"iPhone 13 128 GB\") and I'll give you an instant price. Pickup is free inside the valley.",
			Suggestions: []string{"What's my Galaxy S24 worth?", humanSuggestion}}, nil
	}
	storage := m.Storages[0]
	if s := storageRe.FindStringSubmatch(text); s != nil {
		want := s[1] + " " + strings.ToUpper(s[2])
		for _, x := range m.Storages {
			if x == want {
				storage = x
			}
		}
	}
	q, err := kb.TradeIn.Quote(m.ID, storage, "good", nil)
	if err != nil {
		return Reply{}, err
	}
	if q.Status != tradein.StatusOK {
		return Reply{Reply: q.Reason, Suggestions: []string{humanSuggestion}}, nil
	}
	return Reply{
		Reply: "A " + m.Name + " · " + storage + " in good condition (light scratches, working, unlocked) gets about " + Rs(q.MinNpr) + "–" + Rs(q.MaxNpr) +
			" from us. Answer the questions on the Sell page for your exact price, locked for 48 hours.",
		Suggestions: []string{"Get my exact price", humanSuggestion},
	}, nil
}

func (kb *KB) fallbackRepair(ctx context.Context, text string) (Reply, error) {
	t := strings.ToLower(text)
	issues, err := kb.Repairs.Issues(ctx)
	if err != nil {
		return Reply{}, err
	}
	byID := map[string]repairs.Issue{}
	for _, is := range issues {
		byID[is.ID] = is
	}
	device := ""
	if names, err := kb.Repairs.ModelNames(ctx); err == nil {
		for _, n := range names { // longest first
			if strings.Contains(t, strings.ToLower(n)) {
				device = n
				break
			}
		}
	}
	for _, id := range issueOrder {
		is, ok := byID[id]
		if !ok || !containsAny(t, issueKeywords[id]...) {
			continue
		}
		forDevice := ""
		if device != "" {
			forDevice = " for your " + device
		}
		if is.PriceFromNpr == nil {
			msg := is.Title + forDevice + ": diagnosis is free"
			if is.Minutes != nil {
				msg += " and usually takes " + repairs.DurationLabel(*is.Minutes)
			}
			if id == "water-damage" {
				msg += ". Switch the phone off, don't charge it, and bring it in as soon as you can"
			}
			return Reply{Reply: msg + ". We'll call with a price before doing any work.", Suggestions: []string{"Book a repair", humanSuggestion}}, nil
		}
		msg := is.Title + " repair" + forDevice + " starts from " + Rs(*is.PriceFromNpr) + " (+13% VAT)"
		if is.Minutes != nil {
			msg += ", takes about " + repairs.DurationLabel(*is.Minutes)
		}
		return Reply{Reply: msg + " and comes with a 90-day warranty. Want to book a slot? The lab is open Sun–Fri, 10:00–19:00.",
			Suggestions: []string{"Book a repair", humanSuggestion}}, nil
	}
	return Reply{Reply: "What's wrong with it? For example: cracked screen from Rs 3,500, battery from Rs 1,800, charging port from Rs 1,200. Diagnosis is always free.",
		Suggestions: []string{"Screen repair price for iPhone 12?", humanSuggestion}}, nil
}

// fallbackProducts answers stock/price questions. ok=false when the text names no product.
func (kb *KB) fallbackProducts(ctx context.Context, text string) (Reply, bool, error) {
	budget, rest := parseBudget(text)
	lower := strings.ToLower(rest)
	var query []string
	for _, tk := range tokens(rest) {
		if !stopwords[tk] {
			query = append(query, tk)
		}
	}
	if len(query) == 0 {
		return Reply{}, false, nil
	}
	all, err := kb.Catalog.All(ctx)
	if err != nil {
		return Reply{}, false, err
	}
	allowed := func(cat string) bool {
		words, gated := productVocab[cat]
		return !gated || containsAny(lower, words...)
	}
	type scored struct {
		p     catalog.Stocked
		score int
	}
	var best []scored
	bestScore := 0
	var missingNumber string
	for _, p := range all {
		if !allowed(p.Category) {
			continue
		}
		set := tokenSet(p.Title + " " + p.Brand + " " + strings.Join(p.Specs, " "))
		score := 0
		ok := true
		for _, q := range query {
			if set[q] {
				score++
			} else if hasDigit(q) && len(q) <= 3 {
				// A model number the product doesn't have (iPhone 15 vs iPhone 13) disqualifies it.
				ok = false
				missingNumber = q
			}
		}
		if !ok || score == 0 {
			continue
		}
		switch {
		case score > bestScore:
			best, bestScore = []scored{{p, score}}, score
		case score == bestScore:
			best = append(best, scored{p, score})
		}
	}
	if len(best) == 0 {
		if missingNumber != "" {
			return Reply{Reply: "We don't have that model in stock right now. Tell me your budget and I'll suggest the closest checked phone, or ask a human on WhatsApp.",
				Suggestions: []string{humanSuggestion}}, true, nil
		}
		return Reply{}, false, nil
	}

	var inStock, overBudget []catalog.Stocked
	for _, s := range best {
		switch {
		case s.p.Stock <= 0:
		case budget > 0 && s.p.PriceNpr > budget:
			overBudget = append(overBudget, s.p)
		default:
			inStock = append(inStock, s.p)
		}
	}
	if len(inStock) == 0 {
		if len(overBudget) > 0 {
			sort.Slice(overBudget, func(i, j int) bool { return overBudget[i].PriceNpr < overBudget[j].PriceNpr })
			c := overBudget[0]
			return Reply{Reply: "Nothing under " + Rs(budget) + " right now. The closest is " + c.Title + " (" + prettyGrade(c.Badge.Label) + ") at " + Rs(c.PriceNpr) + ". Want me to hold it for 24 hours?",
				Suggestions: []string{"Hold one for 24 hours", humanSuggestion}}, true, nil
		}
		return Reply{Reply: "Sorry, " + best[0].p.Title + " is sold out right now. Want a human to tell you when it's back?",
			Suggestions: []string{humanSuggestion}}, true, nil
	}

	// Same title (e.g. Grade A and Grade B of one model): summarise by grade.
	sameTitle := true
	for _, p := range inStock[1:] {
		if p.Title != inStock[0].Title {
			sameTitle = false
		}
	}
	units := 0
	for _, p := range inStock {
		units += p.Stock
	}
	hold := " Want me to hold one for 24 hours?"
	if sameTitle {
		if len(inStock) == 1 {
			p := inStock[0]
			msg := "Yes: " + strconv.Itoa(p.Stock) + " in stock. " + p.Title + ", " + prettyGrade(p.Badge.Label) + ", is " + Rs(p.PriceNpr)
			if p.Highlight != "" {
				msg += " (" + p.Highlight + ")"
			}
			return Reply{Reply: msg + "." + hold, Suggestions: []string{"Hold one for 24 hours", humanSuggestion}}, true, nil
		}
		grades := map[string]int{}
		for _, p := range inStock {
			if cur, ok := grades[p.Badge.Label]; !ok || p.PriceNpr < cur {
				grades[p.Badge.Label] = p.PriceNpr
			}
		}
		labels := make([]string, 0, len(grades))
		for l := range grades {
			labels = append(labels, l)
		}
		sort.Slice(labels, func(i, j int) bool { return gradeOrder[labels[i]] < gradeOrder[labels[j]] })
		parts := make([]string, 0, len(labels))
		for _, l := range labels {
			parts = append(parts, prettyGrade(l)+" from "+Rs(grades[l]))
		}
		return Reply{Reply: "Yes: " + strconv.Itoa(units) + " in stock. " + strings.Join(parts, ", ") + "." + hold,
			Suggestions: []string{"Hold one for 24 hours", humanSuggestion}}, true, nil
	}
	sort.Slice(inStock, func(i, j int) bool { return inStock[i].PriceNpr < inStock[j].PriceNpr })
	if len(inStock) > 5 {
		inStock = inStock[:5]
	}
	lines := make([]string, 0, len(inStock))
	for _, p := range inStock {
		lines = append(lines, "• "+p.Title+", "+prettyGrade(p.Badge.Label)+": "+Rs(p.PriceNpr)+" ("+strconv.Itoa(p.Stock)+" in stock)")
	}
	head := "Here's what we have in stock"
	if budget > 0 {
		head += " under " + Rs(budget)
	}
	return Reply{Reply: head + ":\n" + strings.Join(lines, "\n") + "\n" + strings.TrimSpace(hold),
		Suggestions: []string{"Hold one for 24 hours", humanSuggestion}}, true, nil
}

// suggestionsFor picks follow-up chips for an LLM reply based on the user's last message.
func suggestionsFor(text string) []string {
	t := strings.ToLower(text)
	switch {
	case containsAny(t, "sell", "worth", "trade", "exchange"):
		return []string{"Get my exact price", humanSuggestion}
	case containsAny(t, "repair", "fix", "broken", "crack", "screen", "battery", "water"):
		return []string{"Book a repair", humanSuggestion}
	case containsAny(t, "order", "track"):
		return []string{humanSuggestion}
	case containsAny(t, "price", "stock", "have", "under", "iphone", "galaxy", "macbook", "laptop", "phone"):
		return []string{"Hold one for 24 hours", humanSuggestion}
	}
	return []string{humanSuggestion}
}

// sanitizeReply trims model output to a sane size and strips control characters.
func sanitizeReply(s string) string {
	s = strings.TrimSpace(s)
	if cl, ok := httpx.CleanText(s, 4000); ok {
		s = cl
	}
	r := []rune(s)
	if len(r) > 2000 {
		s = string(r[:2000]) + "…"
	}
	return s
}
