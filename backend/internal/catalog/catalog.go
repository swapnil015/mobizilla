// Package catalog serves products, categories and FAQs.
package catalog

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/httpx"
)

// Badge is the grade/condition pill on a product card.
type Badge struct {
	Label string `json:"label"`
	Tone  string `json:"tone"`
}

// Art describes the illustration the frontend draws when there is no photo.
type Art struct {
	Kind   string `json:"kind"`
	Screen string `json:"screen,omitempty"`
	Frame  string `json:"frame,omitempty"`
	Body   string `json:"body,omitempty"`
}

// Product is the list-item shape.
type Product struct {
	ID            string   `json:"id"`
	Slug          string   `json:"slug"`
	Title         string   `json:"title"`
	Category      string   `json:"category"`
	Brand         string   `json:"brand"`
	Badge         Badge    `json:"badge"`
	Specs         []string `json:"specs"`
	Highlight     string   `json:"highlight"`
	PriceNpr      int      `json:"priceNpr"`
	MrpNpr        int      `json:"mrpNpr"`
	MonthlyNpr    *int     `json:"monthlyNpr"`
	PayOnDelivery bool     `json:"payOnDelivery"`
	Art           Art      `json:"art"`
	Image         *string  `json:"image,omitempty"`
	InStock       bool     `json:"inStock"`
}

// Colour is a selectable colour swatch.
type Colour struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
}

// Variant is a priced configuration (e.g. RAM/storage).
type Variant struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	PriceNpr int    `json:"priceNpr"`
}

// SpecRow is one row of the spec table.
type SpecRow struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ProductDetail is the detail shape (list item plus detail fields).
type ProductDetail struct {
	Product
	FullTitle      string    `json:"fullTitle"`
	GradeLabel     string    `json:"gradeLabel"`
	Rating         float64   `json:"rating"`
	ReviewCount    int       `json:"reviewCount"`
	Stock          int       `json:"stock"`
	Colours        []Colour  `json:"colours"`
	Variants       []Variant `json:"variants"`
	Description    []string  `json:"description"`
	SpecTable      []SpecRow `json:"specTable"`
	InTheBox       []string  `json:"inTheBox"`
	WarrantyMonths int       `json:"warrantyMonths"`
	Images         []string  `json:"images"`
}

// FindVariant returns the variant with id, if any.
func (d *ProductDetail) FindVariant(id string) (Variant, bool) {
	for _, v := range d.Variants {
		if v.ID == id {
			return v, true
		}
	}
	return Variant{}, false
}

// ListColumns is the column list (table alias p) scanned by Row.
const ListColumns = `p.id::text, p.slug, p.title, p.category, p.brand, p.badge_label, p.badge_tone, p.specs,
	p.highlight, p.price_npr, p.mrp_npr, p.art, p.image, p.stock`

const detailColumns = ListColumns + `, p.full_title, p.grade_label, p.rating::float8, p.review_count, p.colours,
	p.variants, p.description, p.spec_table, p.in_the_box, p.warranty_months, p.images`

// Row is a scan target for ListColumns.
type Row struct {
	p     Product
	stock int
}

// Dest returns scan destinations matching ListColumns.
func (r *Row) Dest() []any {
	return []any{&r.p.ID, &r.p.Slug, &r.p.Title, &r.p.Category, &r.p.Brand, &r.p.Badge.Label, &r.p.Badge.Tone,
		&r.p.Specs, &r.p.Highlight, &r.p.PriceNpr, &r.p.MrpNpr, &r.p.Art, &r.p.Image, &r.stock}
}

// Product finalises derived fields (monthly price, pay-on-delivery, stock flag).
func (r *Row) Product() Product {
	p := r.p
	if p.Specs == nil {
		p.Specs = []string{}
	}
	p.InStock = r.stock > 0
	switch p.Category {
	case "parts", "tools", "accessories":
		p.PayOnDelivery = true
		p.MonthlyNpr = nil
	default:
		m := MonthlyPrice(p.PriceNpr)
		p.MonthlyNpr = &m
	}
	return p
}

// Stock returns the scanned stock.
func (r *Row) Stock() int { return r.stock }

// MonthlyPrice is round(price / 12) using integer arithmetic.
func MonthlyPrice(price int) int { return (price + 6) / 12 }

// Service runs catalogue queries.
type Service struct{ pool *pgxpool.Pool }

// NewService creates the catalogue service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// ListParams are validated query parameters for List.
type ListParams struct {
	Category string // "" = all, "picks" = featured
	Q        string
	Sort     string
	Limit    int
	Offset   int
	MaxPrice int // 0 = no limit (used by the assistant)
	InStock  bool
}

// Category whitelist (plus the virtual "picks").
var categories = map[string]bool{"phones": true, "laptops": true, "audio": true, "accessories": true, "parts": true, "tools": true}

// Sort whitelist: user input only ever selects one of these constant clauses.
var sortClauses = map[string]string{
	"featured":   "p.featured DESC, p.sort_order ASC, p.id ASC",
	"price_asc":  "p.price_npr ASC, p.sort_order ASC, p.id ASC",
	"price_desc": "p.price_npr DESC, p.sort_order ASC, p.id ASC",
	"newest":     "p.created_at DESC, p.sort_order ASC, p.id ASC",
}

// EscapeLike escapes LIKE wildcards so user text is matched literally.
func EscapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// build turns validated params into a WHERE clause, its args and an ORDER BY clause.
// Only constant SQL fragments are concatenated; all values are bind parameters.
func (lp ListParams) build() (string, []any, string) {
	where := []string{"TRUE"}
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "$?", "$"+strconv.Itoa(len(args))))
	}
	switch {
	case lp.Category == "picks":
		where = append(where, "p.featured")
	case lp.Category != "":
		add("p.category = $?", lp.Category)
	}
	// Each search word (max 6) must appear in the title, brand or specs.
	words := strings.Fields(lp.Q)
	if len(words) > 6 {
		words = words[:6]
	}
	for _, word := range words {
		// Every "$?" in one condition refers to the same (single) bound value.
		add(`(p.title ILIKE ('%' || $?::text || '%') ESCAPE '\'
		      OR p.brand ILIKE ('%' || $?::text || '%') ESCAPE '\'
		      OR array_to_string(p.specs, ' ') ILIKE ('%' || $?::text || '%') ESCAPE '\')`, EscapeLike(word))
	}
	if lp.MaxPrice > 0 {
		add("p.price_npr <= $?", lp.MaxPrice)
	}
	if lp.InStock {
		where = append(where, "p.stock > 0")
	}
	order, ok := sortClauses[lp.Sort]
	if !ok {
		order = sortClauses["featured"]
	}
	return strings.Join(where, " AND "), args, order
}

// List returns a page of products and the total match count.
func (s *Service) List(ctx context.Context, lp ListParams) ([]Product, int, error) {
	cond, args, order := lp.build()

	var total int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM products p WHERE "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, lp.Limit, lp.Offset)
	q := "SELECT " + ListColumns + " FROM products p WHERE " + cond + " ORDER BY " + order +
		" LIMIT $" + strconv.Itoa(len(args)-1) + " OFFSET $" + strconv.Itoa(len(args))
	items, err := s.query(ctx, q, args...)
	return items, total, err
}

// Search is List returning stock counts and no total (used by the assistant).
func (s *Service) Search(ctx context.Context, lp ListParams) ([]Stocked, error) {
	cond, args, order := lp.build()
	args = append(args, lp.Limit)
	return s.queryStocked(ctx, "SELECT "+ListColumns+" FROM products p WHERE "+cond+" ORDER BY "+order+" LIMIT $"+strconv.Itoa(len(args)), args...)
}

// Stocked is a product with its exact stock count (internal use, e.g. the assistant).
type Stocked struct {
	Product
	Stock int `json:"stock"`
}

func (s *Service) queryStocked(ctx context.Context, q string, args ...any) ([]Stocked, error) {
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Stocked{}
	for rows.Next() {
		var r Row
		if err := rows.Scan(r.Dest()...); err != nil {
			return nil, err
		}
		out = append(out, Stocked{Product: r.Product(), Stock: r.Stock()})
	}
	return out, rows.Err()
}

func (s *Service) query(ctx context.Context, q string, args ...any) ([]Product, error) {
	st, err := s.queryStocked(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	out := make([]Product, len(st))
	for i := range st {
		out[i] = st[i].Product
	}
	return out, nil
}

// All returns every product with stock counts (the catalogue is small).
func (s *Service) All(ctx context.Context) ([]Stocked, error) {
	return s.queryStocked(ctx, "SELECT "+ListColumns+" FROM products p ORDER BY p.sort_order, p.id LIMIT 500")
}

func (s *Service) detail(ctx context.Context, where string, arg any) (*ProductDetail, error) {
	var r Row
	d := &ProductDetail{}
	dest := append(r.Dest(), &d.FullTitle, &d.GradeLabel, &d.Rating, &d.ReviewCount, &d.Colours,
		&d.Variants, &d.Description, &d.SpecTable, &d.InTheBox, &d.WarrantyMonths, &d.Images)
	err := s.pool.QueryRow(ctx, "SELECT "+detailColumns+" FROM products p WHERE "+where, arg).Scan(dest...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.Product = r.Product()
	d.Stock = r.Stock()
	if d.Colours == nil {
		d.Colours = []Colour{}
	}
	if d.Variants == nil {
		d.Variants = []Variant{}
	}
	if d.Description == nil {
		d.Description = []string{}
	}
	if d.SpecTable == nil {
		d.SpecTable = []SpecRow{}
	}
	if d.InTheBox == nil {
		d.InTheBox = []string{}
	}
	if d.Images == nil {
		d.Images = []string{}
	}
	return d, nil
}

// BySlug loads a product detail or nil.
func (s *Service) BySlug(ctx context.Context, slug string) (*ProductDetail, error) {
	return s.detail(ctx, "p.slug = $1", slug)
}

// ByID loads a product detail or nil. id must already be a valid UUID string.
func (s *Service) ByID(ctx context.Context, id string) (*ProductDetail, error) {
	return s.detail(ctx, "p.id = $1", id)
}

// adjacent lists categories used to top up "related" when the same category is thin.
var adjacent = map[string][]string{
	"phones":      {"accessories", "audio", "parts"},
	"laptops":     {"accessories", "audio", "phones"},
	"audio":       {"accessories", "phones"},
	"accessories": {"audio", "phones", "parts"},
	"parts":       {"tools", "accessories"},
	"tools":       {"parts", "accessories"},
}

// Related returns up to 4 products from the same, then adjacent, categories.
func (s *Service) Related(ctx context.Context, p *ProductDetail) ([]Product, error) {
	out, err := s.query(ctx, "SELECT "+ListColumns+` FROM products p
		WHERE p.category = $1 AND p.id <> $2 ORDER BY (p.stock > 0) DESC, p.featured DESC, p.sort_order LIMIT 4`, p.Category, p.ID)
	if err != nil {
		return nil, err
	}
	for _, cat := range adjacent[p.Category] {
		if len(out) >= 4 {
			break
		}
		more, err := s.query(ctx, "SELECT "+ListColumns+` FROM products p
			WHERE p.category = $1 ORDER BY (p.stock > 0) DESC, p.featured DESC, p.sort_order LIMIT $2`, cat, 4-len(out))
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// ---------------------------------------------------------------- handlers

// Handlers serves the catalogue endpoints.
type Handlers struct{ svc *Service }

// NewHandlers creates catalogue handlers.
func NewHandlers(svc *Service) *Handlers { return &Handlers{svc: svc} }

// Register adds the routes to mux.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/categories", httpx.Handler(h.categories))
	mux.Handle("GET /api/products", httpx.Handler(h.list))
	mux.Handle("GET /api/products/{slug}", httpx.Handler(h.get))
	mux.Handle("GET /api/products/{slug}/related", httpx.Handler(h.related))
	mux.Handle("GET /api/faqs", httpx.Handler(h.faqs))
}

type category struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Label string `json:"label"`
}

func (h *Handlers) categories(w http.ResponseWriter, r *http.Request) error {
	counts := map[string]int{}
	rows, err := h.svc.pool.Query(r.Context(), `SELECT category, COALESCE(SUM(stock), 0)::int FROM products GROUP BY category`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var c string
		var n int
		if err := rows.Scan(&c, &n); err != nil {
			rows.Close()
			return err
		}
		counts[c] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	inStock := func(slug string) string { return strconv.Itoa(counts[slug]) + " in stock" }
	httpx.WriteJSON(w, http.StatusOK, []category{
		{Slug: "phones", Title: "Phones", Label: inStock("phones")},
		{Slug: "accessories", Title: "Accessories", Label: inStock("accessories")},
		{Slug: "parts", Title: "Spare parts", Label: "120+ models"},
		{Slug: "tools", Title: "Repair tools", Label: inStock("tools")},
	})
	return nil
}

type listResponse struct {
	Items []Product `json:"items"`
	Total int       `json:"total"`
}

func intParam(v *httpx.Validator, raw, field string, def, lo, hi int) int {
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < lo || n > hi {
		v.Fail(field, "invalid", field+" must be a number between "+strconv.Itoa(lo)+" and "+strconv.Itoa(hi))
		return def
	}
	return n
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) error {
	qv := r.URL.Query()
	var v httpx.Validator
	lp := ListParams{}
	lp.Category = strings.ToLower(strings.TrimSpace(qv.Get("category")))
	if lp.Category != "" && lp.Category != "picks" && !categories[lp.Category] {
		v.Fail("category", "invalid", "Unknown category")
	}
	q, ok := httpx.CleanLine(qv.Get("q"), 100)
	v.Check(ok, "q", "invalid", "Search text must be at most 100 characters")
	lp.Q = q
	lp.Sort = qv.Get("sort")
	if lp.Sort == "" {
		lp.Sort = "featured"
	}
	if _, ok := sortClauses[lp.Sort]; !ok {
		v.Fail("sort", "invalid", "sort must be featured, price_asc, price_desc or newest")
	}
	lp.Limit = intParam(&v, qv.Get("limit"), "limit", 24, 1, 48)
	lp.Offset = intParam(&v, qv.Get("offset"), "offset", 0, 0, 10000)
	if err := v.Err(); err != nil {
		return err
	}
	items, total, err := h.svc.List(r.Context(), lp)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse{Items: items, Total: total})
	return nil
}

func validSlug(s string) bool {
	if s == "" || len(s) > 100 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

func (h *Handlers) lookup(r *http.Request) (*ProductDetail, error) {
	slug := r.PathValue("slug")
	if !validSlug(slug) {
		return nil, httpx.NewError(http.StatusNotFound, "not_found", "Product not found")
	}
	p, err := h.svc.BySlug(r.Context(), slug)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, httpx.NewError(http.StatusNotFound, "not_found", "Product not found")
	}
	return p, nil
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) error {
	p, err := h.lookup(r)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, p)
	return nil
}

func (h *Handlers) related(w http.ResponseWriter, r *http.Request) error {
	p, err := h.lookup(r)
	if err != nil {
		return err
	}
	items, err := h.svc.Related(r.Context(), p)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

type faq struct {
	Q string `json:"q"`
	A string `json:"a"`
}

func (h *Handlers) faqs(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.pool.Query(r.Context(), `SELECT q, a FROM faqs ORDER BY sort, id`)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (faq, error) {
		var f faq
		err := row.Scan(&f.Q, &f.A)
		return f, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []faq{}
	}
	httpx.WriteJSON(w, http.StatusOK, out)
	return nil
}
