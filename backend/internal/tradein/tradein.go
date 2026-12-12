package tradein

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/auth"
	"mobizilla/backend/internal/db"
	"mobizilla/backend/internal/httpx"
	"mobizilla/backend/internal/refs"
	"mobizilla/backend/internal/repairs"
)

// Brands for the sell flow, in display order.
var Brands = []string{"Apple", "Samsung", "Xiaomi", "OnePlus", "Vivo", "Oppo", "Realme", "Other"}

// LockDuration is how long a trade-in quote is honoured.
const LockDuration = 48 * time.Hour

// nepal is Nepal time (UTC+5:45): phone ages are counted in Nepali calendar months.
var nepal = time.FixedZone("NPT", 5*3600+45*60)

// CatalogModel is a model as the sell flow lists it.
type CatalogModel struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Storages []string `json:"storages"`
	Platform Platform `json:"platform"`
}

// Service prices phones and stores pickup requests.
type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

// NewService creates the trade-in service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, now: func() time.Time { return time.Now().In(nepal) }}
}

// Sync upserts the catalogue into tradein_models (the table only anchors request foreign keys).
func Sync(ctx context.Context, pool *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for i, m := range Catalogue {
			if _, err := tx.Exec(ctx, `INSERT INTO tradein_models (id, brand, name, sort) VALUES ($1,$2,$3,$4)
				ON CONFLICT (id) DO UPDATE SET brand = EXCLUDED.brand, name = EXCLUDED.name, sort = EXCLUDED.sort`,
				m.ID, m.Brand, m.Name, i+1); err != nil {
				return err
			}
		}
		return nil
	})
}

// Models returns the catalogue grouped by brand (every brand key present).
func Models() map[string][]CatalogModel {
	out := make(map[string][]CatalogModel, len(Brands))
	for _, b := range Brands {
		out[b] = []CatalogModel{}
	}
	for _, m := range Catalogue {
		names := make([]string, len(m.Storages))
		for i, s := range m.Storages {
			names[i] = s.Name
		}
		out[m.Brand] = append(out[m.Brand], CatalogModel{ID: m.ID, Name: m.Name, Storages: names, Platform: m.tier().Platform})
	}
	return out
}

// QuoteResult is a priced phone as the API returns it.
type QuoteResult struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	MinNpr int    `json:"minNpr"`
	MaxNpr int    `json:"maxNpr"`
	// Grade is the cosmetic grade A–D (only for a full questionnaire).
	Grade string `json:"grade,omitempty"`
	// Condition echoes a quick condition.
	Condition      string `json:"condition,omitempty"`
	Review         bool   `json:"review"`
	Lines          []Line `json:"lines,omitempty"`
	PricingVersion string `json:"pricingVersion"`
}

func unknownModel() error {
	return httpx.Validation("Unknown model or storage", map[string]string{"modelId": "unknown", "storage": "unknown"})
}

// Quote prices a phone from a quick condition or a full questionnaire (validated by the caller).
func (s *Service) Quote(modelID, storage, condition string, answers *Answers) (*QuoteResult, error) {
	m := FindModel(modelID)
	if m == nil {
		return nil, unknownModel()
	}
	if _, ok := m.storage(storage); !ok {
		return nil, unknownModel()
	}
	now := s.now()
	out := &QuoteResult{Name: m.Name + " · " + storage, PricingVersion: PricingVersion}
	if answers != nil {
		r := m.Price(storage, *answers, now)
		out.Status, out.Reason, out.MinNpr, out.MaxNpr = r.Status, r.Reason, r.OfferNpr, r.OfferNpr
		out.Grade, out.Review, out.Lines = r.Grade, r.Review, r.Lines
		return out, nil
	}
	lo, hi := m.QuickPrice(storage, condition, now)
	out.Status, out.Reason, out.MinNpr, out.MaxNpr = hi.Status, hi.Reason, lo.OfferNpr, hi.OfferNpr
	out.Condition, out.Review = condition, hi.Review
	return out, nil
}

// UpTo is the best online offer for a model and storage (like new, everything included).
func (s *Service) UpTo(modelID, storage string) (*QuoteResult, error) {
	return s.Quote(modelID, storage, "like_new", nil)
}

// ---------------------------------------------------------------- handlers

// Handlers serves /api/tradein/*.
type Handlers struct {
	svc    *Service
	limits *httpx.Limits
	log    *slog.Logger
}

// NewHandlers creates trade-in handlers.
func NewHandlers(svc *Service, limits *httpx.Limits, log *slog.Logger) *Handlers {
	return &Handlers{svc: svc, limits: limits, log: log}
}

// Register adds routes.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/tradein/catalog", httpx.Handler(h.catalog))
	mux.Handle("GET /api/tradein/estimate", httpx.Handler(h.estimate))
	mux.Handle("POST /api/tradein/quote", httpx.Handler(h.quote))
	mux.Handle("POST /api/tradein/requests", httpx.Handler(h.request))
}

type catalogResponse struct {
	Brands         []string                  `json:"brands"`
	Models         map[string][]CatalogModel `json:"models"`
	Conditions     []Option                  `json:"conditions"`
	Questions      []Question                `json:"questions"`
	PricingVersion string                    `json:"pricingVersion"`
}

func (h *Handlers) catalog(w http.ResponseWriter, r *http.Request) error {
	httpx.WriteJSON(w, http.StatusOK, catalogResponse{Brands: Brands, Models: Models(), Conditions: Conditions,
		Questions: Questions, PricingVersion: PricingVersion})
	return nil
}

var (
	modelIDRe = regexp.MustCompile(`^[a-z0-9-]{1,60}$`)
	storageRe = regexp.MustCompile(`^[0-9]{1,4} (GB|TB)$`)
)

func validateModel(v *httpx.Validator, modelID, storage string) {
	v.Check(modelIDRe.MatchString(modelID), "modelId", "invalid", "Please pick a model")
	v.Check(storageRe.MatchString(storage), "storage", "invalid", "Please pick a storage size")
}

type estimateResponse struct {
	ModelID string `json:"modelId"`
	Name    string `json:"name"`
	UpToNpr int    `json:"upToNpr"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
}

func (h *Handlers) estimate(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	modelID := strings.TrimSpace(q.Get("model"))
	storage := strings.TrimSpace(q.Get("storage"))
	var v httpx.Validator
	validateModel(&v, modelID, storage)
	if err := v.Err(); err != nil {
		return err
	}
	res, err := h.svc.UpTo(modelID, storage)
	if err != nil {
		return httpx.NewError(http.StatusNotFound, "not_found", "We don't have a price for that model and storage yet")
	}
	httpx.WriteJSON(w, http.StatusOK, estimateResponse{ModelID: modelID, Name: res.Name, UpToNpr: res.MaxNpr, Status: res.Status, Reason: res.Reason})
	return nil
}

type quoteRequest struct {
	ModelID   string   `json:"modelId"`
	Storage   string   `json:"storage"`
	Condition string   `json:"condition"`
	Answers   *Answers `json:"answers"`
}

func validateQuote(v *httpx.Validator, req *quoteRequest, needAnswers bool) {
	validateModel(v, req.ModelID, req.Storage)
	switch {
	case req.Answers != nil && req.Condition != "":
		v.Fail("condition", "conflict", "Send either condition or answers, not both")
	case req.Answers != nil:
		platform := Android
		if m := FindModel(req.ModelID); m != nil {
			platform = m.tier().Platform
		}
		if f := req.Answers.Invalid(platform); f != "" {
			v.Fail("answers."+f, "invalid", "Please answer every condition question")
		}
	case needAnswers:
		v.Fail("answers", "required", "Please answer the condition questions")
	default:
		v.Check(ValidCondition(req.Condition), "condition", "invalid", "condition must be like_new, good, fair or cracked")
	}
}

func (h *Handlers) quote(w http.ResponseWriter, r *http.Request) error {
	var req quoteRequest
	if err := httpx.Decode(w, r, &req, 0); err != nil {
		return err
	}
	var v httpx.Validator
	validateQuote(&v, &req, false)
	if err := v.Err(); err != nil {
		return err
	}
	res, err := h.svc.Quote(req.ModelID, req.Storage, req.Condition, req.Answers)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, res)
	return nil
}

type requestBody struct {
	quoteRequest
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	PickupDate string `json:"pickupDate"`
	Exchange   bool   `json:"exchange"`
}

type requestResponse struct {
	Ref         string `json:"ref"`
	MinNpr      int    `json:"minNpr"`
	MaxNpr      int    `json:"maxNpr"`
	Grade       string `json:"grade"`
	Review      bool   `json:"review"`
	LockedUntil string `json:"lockedUntil"`
}

func (h *Handlers) request(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := httpx.Check(h.limits.TradeIn, httpx.ClientIPFrom(ctx).String()); err != nil {
		return err
	}
	var req requestBody
	if err := httpx.Decode(w, r, &req, 0); err != nil {
		return err
	}
	var v httpx.Validator
	validateQuote(&v, &req.quoteRequest, true)
	name, ok := httpx.CleanLine(req.Name, 80)
	v.Check(ok && len([]rune(name)) >= 2, "name", "invalid", "Please enter your full name (2-80 characters)")
	phone, ok := httpx.NormalizePhone(req.Phone)
	v.Check(ok, "phone", "invalid", "Phone must be a 10-digit Nepali mobile number")
	address, ok := httpx.CleanLine(req.Address, 300)
	v.Check(ok && len([]rune(address)) >= 5, "address", "invalid", "Please enter a pickup address (5-300 characters)")
	now := h.svc.now()
	date, msg := repairs.ValidateDate(req.PickupDate, now, 14, true)
	if msg != "" {
		v.Fail("pickupDate", "invalid", msg)
	}
	if err := v.Err(); err != nil {
		return err
	}

	// Re-compute on the server; whatever numbers the client showed are irrelevant.
	q, err := h.svc.Quote(req.ModelID, req.Storage, "", req.Answers)
	if err != nil {
		return err
	}
	if q.Status != StatusOK {
		return httpx.NewError(http.StatusUnprocessableEntity, "not_quotable", q.Reason)
	}
	breakdown, err := json.Marshal(q.Lines)
	if err != nil {
		return err
	}
	var userID *string
	if s := auth.FromContext(ctx); s != nil {
		userID = s.UserID
	}
	locked := now.Add(LockDuration).UTC().Truncate(time.Second)
	var ref string
	for attempt := 0; attempt < 5; attempt++ {
		ref = refs.New(refs.TradeIn)
		_, err = h.svc.pool.Exec(ctx, `INSERT INTO tradein_requests
			(ref, user_id, model_id, storage, condition, answers, name, phone, address, pickup_date, exchange,
			 min_npr, max_npr, locked_until, quote, pricing_version, needs_review)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
			ref, userID, req.ModelID, req.Storage, q.Grade, req.Answers, name, phone, address, date, req.Exchange,
			q.MinNpr, q.MaxNpr, locked, breakdown, q.PricingVersion, q.Review)
		if !db.IsUniqueViolation(err, "tradein_requests_ref_key") {
			break
		}
	}
	if err != nil {
		return err
	}
	h.log.Info("trade-in requested", "requestId", httpx.RequestIDFrom(ctx), "ref", ref, "phone", httpx.MaskPhone(phone),
		"offer", q.MaxNpr, "review", q.Review)
	httpx.WriteJSON(w, http.StatusCreated, requestResponse{Ref: ref, MinNpr: q.MinNpr, MaxNpr: q.MaxNpr, Grade: q.Grade,
		Review: q.Review, LockedUntil: locked.Format(time.RFC3339)})
	return nil
}

// ---------------------------------------------------------------- assistant

// PricedModel is a quotable model (for the assistant).
type PricedModel struct {
	ID       string
	Brand    string
	Name     string
	Storages []string
}

// AllPriced returns every quotable model.
func (s *Service) AllPriced(context.Context) ([]PricedModel, error) {
	out := make([]PricedModel, 0, len(Catalogue))
	for _, m := range Catalogue {
		pm := PricedModel{ID: m.ID, Brand: m.Brand, Name: m.Name}
		for _, st := range m.Storages {
			pm.Storages = append(pm.Storages, st.Name)
		}
		out = append(out, pm)
	}
	return out, nil
}
