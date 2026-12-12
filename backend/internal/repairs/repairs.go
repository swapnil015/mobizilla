package repairs

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/auth"
	"mobizilla/backend/internal/db"
	"mobizilla/backend/internal/httpx"
	"mobizilla/backend/internal/refs"
)

// Brands accepted by the booking form, in display order.
var Brands = []string{"Apple", "Samsung", "Xiaomi", "OnePlus", "Vivo", "Oppo", "Realme", "Google", "Nokia", "Motorola", "Huawei", "Other"}

// TimeSlots are hourly slots 10:00–19:00 (lab hours).
var TimeSlots = func() []string {
	var s []string
	for h := 10; h < 19; h++ {
		s = append(s, pad(h)+":00 – "+pad(h+1)+":00")
	}
	return s
}()

func pad(h int) string {
	if h < 10 {
		return "0" + strconv.Itoa(h)
	}
	return strconv.Itoa(h)
}

// Nepal has no DST: UTC+05:45 all year.
var nepal = time.FixedZone("NPT", 5*3600+45*60)

// Service holds repair data access.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates the repairs service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Issues returns all issues in display order.
func (s *Service) Issues(ctx context.Context) ([]Issue, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, title, price_from_npr, minutes, label FROM repair_issues ORDER BY sort, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Issue, error) {
		var i Issue
		err := r.Scan(&i.ID, &i.Title, &i.PriceFromNpr, &i.Minutes, &i.Label)
		return i, err
	})
}

var issueIDRe = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

// QuoteFor validates issue ids against the DB and prices them. It returns a
// validation error for unknown ids.
func (s *Service) QuoteFor(ctx context.Context, ids []string) (Quote, error) {
	all, err := s.Issues(ctx)
	if err != nil {
		return Quote{}, err
	}
	byID := make(map[string]Issue, len(all))
	for _, i := range all {
		byID[i.ID] = i
	}
	var picked []Issue
	for _, id := range ids {
		is, ok := byID[id]
		if !ok {
			return Quote{}, httpx.Validation("Unknown repair issue", map[string]string{"issues": "unknown"})
		}
		picked = append(picked, is)
	}
	return ComputeQuote(picked), nil
}

// ---------------------------------------------------------------- handlers

// Handlers serves /api/repairs/*.
type Handlers struct {
	svc    *Service
	limits *httpx.Limits
	log    *slog.Logger
	now    func() time.Time
}

// NewHandlers creates repair handlers.
func NewHandlers(svc *Service, limits *httpx.Limits, log *slog.Logger) *Handlers {
	return &Handlers{svc: svc, limits: limits, log: log, now: time.Now}
}

// Register adds routes.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/repairs/services", httpx.Handler(h.services))
	mux.Handle("GET /api/repairs/catalog", httpx.Handler(h.catalog))
	mux.Handle("POST /api/repairs/quote", httpx.Handler(h.quote))
	mux.Handle("POST /api/repairs/bookings", httpx.Handler(h.book))
}

type service struct {
	Slug         string  `json:"slug"`
	Group        string  `json:"group"`
	Kicker       string  `json:"kicker"`
	Title        string  `json:"title"`
	Summary      string  `json:"summary"`
	Duration     string  `json:"duration"`
	PriceFromNpr *int    `json:"priceFromNpr"`
	PriceLabel   *string `json:"priceLabel"`
	Featured     bool    `json:"featured"`
}

func (h *Handlers) services(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.pool.Query(r.Context(), `SELECT slug, grp, kicker, title, summary, duration, price_from_npr, price_label, featured
		FROM repair_services ORDER BY sort, slug`)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (service, error) {
		var s service
		err := r.Scan(&s.Slug, &s.Group, &s.Kicker, &s.Title, &s.Summary, &s.Duration, &s.PriceFromNpr, &s.PriceLabel, &s.Featured)
		return s, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []service{}
	}
	httpx.WriteJSON(w, http.StatusOK, out)
	return nil
}

type catalogResponse struct {
	Brands       []string            `json:"brands"`
	Models       map[string][]string `json:"models"`
	Issues       []Issue             `json:"issues"`
	TimeSlots    []string            `json:"timeSlots"`
	VatRate      float64             `json:"vatRate"`
	WarrantyDays int                 `json:"warrantyDays"`
}

func (h *Handlers) catalog(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	models := make(map[string][]string, len(Brands))
	for _, b := range Brands {
		models[b] = []string{}
	}
	rows, err := h.svc.pool.Query(ctx, `SELECT brand, name FROM repair_models ORDER BY brand, sort, name`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var b, n string
		if err := rows.Scan(&b, &n); err != nil {
			rows.Close()
			return err
		}
		models[b] = append(models[b], n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	issues, err := h.svc.Issues(ctx)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, catalogResponse{
		Brands: Brands, Models: models, Issues: issues, TimeSlots: TimeSlots,
		VatRate: float64(VATPercent) / 100, WarrantyDays: WarrantyDays,
	})
	return nil
}

func validBrand(b string) bool {
	for _, x := range Brands {
		if x == b {
			return true
		}
	}
	return false
}

// validateDevice checks brand/model/issues shared by quote and booking.
func validateDevice(v *httpx.Validator, brand, model string, issues []string) (string, []string) {
	v.Check(validBrand(brand), "brand", "invalid", "Please pick a brand")
	m, ok := httpx.CleanLine(model, 60)
	v.Check(ok && m != "", "model", "invalid", "Please pick a model")
	var ids []string
	seen := map[string]bool{}
	if len(issues) == 0 {
		v.Fail("issues", "required", "Pick at least one issue")
	} else if len(issues) > 10 {
		v.Fail("issues", "too_many", "Pick at most 10 issues")
	} else {
		for _, id := range issues {
			if !issueIDRe.MatchString(id) {
				v.Fail("issues", "invalid", "Unknown repair issue")
				break
			}
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return m, ids
}

type quoteRequest struct {
	Brand  string   `json:"brand"`
	Model  string   `json:"model"`
	Issues []string `json:"issues"`
}

func (h *Handlers) quote(w http.ResponseWriter, r *http.Request) error {
	var req quoteRequest
	if err := httpx.Decode(w, r, &req, 0); err != nil {
		return err
	}
	var v httpx.Validator
	_, ids := validateDevice(&v, req.Brand, req.Model, req.Issues)
	if err := v.Err(); err != nil {
		return err
	}
	q, err := h.svc.QuoteFor(r.Context(), ids)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, q)
	return nil
}

type bookingRequest struct {
	Brand    string   `json:"brand"`
	Model    string   `json:"model"`
	Issues   []string `json:"issues"`
	Issue    *string  `json:"issue"`
	Notes    string   `json:"notes"`
	Mode     string   `json:"mode"`
	Date     string   `json:"date"`
	TimeSlot string   `json:"timeSlot"`
	Name     string   `json:"name"`
	Phone    string   `json:"phone"`
	Address  string   `json:"address"`
}

type bookingResponse struct {
	Ref   string `json:"ref"`
	Quote Quote  `json:"quote"`
}

// ValidateDate checks YYYY-MM-DD is within today..today+maxDays (Nepal time) and,
// when closedSaturday, not a Saturday.
func ValidateDate(raw string, now time.Time, maxDays int, closedSaturday bool) (time.Time, string) {
	d, err := time.ParseInLocation("2006-01-02", raw, nepal)
	if err != nil {
		return time.Time{}, "Date must look like 2026-12-12"
	}
	n := now.In(nepal)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, nepal)
	if d.Before(today) {
		return time.Time{}, "Date cannot be in the past"
	}
	if d.After(today.AddDate(0, 0, maxDays)) {
		return time.Time{}, "Date must be within the next " + strconv.Itoa(maxDays) + " days"
	}
	if closedSaturday && d.Weekday() == time.Saturday {
		return time.Time{}, "The lab is closed on Saturdays (open Sun–Fri)"
	}
	return d, ""
}

func (h *Handlers) book(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := httpx.Check(h.limits.Booking, httpx.ClientIPFrom(ctx).String()); err != nil {
		return err
	}
	var req bookingRequest
	if err := httpx.Decode(w, r, &req, 0); err != nil {
		return err
	}
	var v httpx.Validator
	short := req.Issue != nil
	issues := req.Issues
	if short {
		if len(req.Issues) > 0 {
			v.Fail("issue", "conflict", "Send either issue or issues, not both")
		}
		issues = []string{*req.Issue}
	}
	model, ids := validateDevice(&v, req.Brand, req.Model, issues)

	notes, ok := httpx.CleanText(req.Notes, 1000)
	v.Check(ok, "notes", "invalid", "Notes must be at most 1000 characters")

	mode := req.Mode
	if mode == "" {
		mode = "visit"
	}
	v.Check(mode == "visit" || mode == "pickup", "mode", "invalid", "mode must be visit or pickup")

	now := h.now()
	date, msg := ValidateDate(req.Date, now, 30, true)
	if msg != "" {
		v.Fail("date", "invalid", msg)
	}

	slot := strings.TrimSpace(req.TimeSlot)
	if slot == "" {
		v.Check(short, "timeSlot", "required", "Please pick a time slot")
	} else {
		idx := -1
		for i, s := range TimeSlots {
			if s == slot {
				idx = i
			}
		}
		if idx < 0 {
			v.Fail("timeSlot", "invalid", "Please pick one of the listed time slots")
		} else if !date.IsZero() {
			// A slot today must not have started already.
			if start := date.Add(time.Duration(10+idx) * time.Hour); !start.After(now) {
				v.Fail("timeSlot", "past", "That time slot has already passed. Pick a later one.")
			}
		}
	}

	name, ok := httpx.CleanLine(req.Name, 80)
	if !ok || (name != "" && len([]rune(name)) < 2) {
		v.Fail("name", "invalid", "Please enter your full name (2-80 characters)")
	} else if name == "" && !short {
		v.Fail("name", "required", "Please enter your name")
	}

	phone, ok := httpx.NormalizePhone(req.Phone)
	v.Check(ok, "phone", "invalid", "Phone must be a 10-digit Nepali mobile number")

	address, ok := httpx.CleanLine(req.Address, 300)
	if !ok {
		v.Fail("address", "invalid", "Address must be at most 300 characters")
	} else if mode == "pickup" && len([]rune(address)) < 5 {
		v.Fail("address", "required", "Please enter a pickup address")
	}
	if err := v.Err(); err != nil {
		return err
	}

	q, err := h.svc.QuoteFor(ctx, ids)
	if err != nil {
		return err
	}
	var userID *string
	if s := auth.FromContext(ctx); s != nil {
		userID = s.UserID
	}

	var ref string
	for attempt := 0; attempt < 5; attempt++ {
		ref = refs.New(refs.Repair)
		_, err = h.svc.pool.Exec(ctx, `INSERT INTO repair_bookings
			(ref, user_id, brand, model, issues, notes, mode, booking_date, time_slot, name, phone, address,
			 parts_labour_npr, vat_npr, total_npr, needs_diagnosis)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
			ref, userID, req.Brand, model, ids, notes, mode, date, slot, name, phone, address,
			q.PartsLabourNpr, q.VatNpr, q.TotalNpr, q.NeedsDiagnosis)
		if !db.IsUniqueViolation(err, "repair_bookings_ref_key") {
			break
		}
	}
	if err != nil {
		return err
	}
	h.log.Info("repair booked", "requestId", httpx.RequestIDFrom(ctx), "ref", ref, "phone", httpx.MaskPhone(phone))
	httpx.WriteJSON(w, http.StatusCreated, bookingResponse{Ref: ref, Quote: q})
	return nil
}

// ModelNames returns every repairable model name (for the assistant's device matching).
func (s *Service) ModelNames(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT name FROM repair_models ORDER BY length(name) DESC, name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
