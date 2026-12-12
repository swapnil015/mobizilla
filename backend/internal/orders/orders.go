// Package orders places orders from the session cart and serves order tracking.
package orders

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/auth"
	"mobizilla/backend/internal/cart"
	"mobizilla/backend/internal/catalog"
	"mobizilla/backend/internal/db"
	"mobizilla/backend/internal/httpx"
	"mobizilla/backend/internal/refs"
)

// DeliveryFee per city option (NPR).
var DeliveryFee = map[string]int{
	"Kathmandu Valley":            0,
	"Pokhara, Butwal, Biratnagar": 300,
	"Rest of Nepal":               500,
	"Store pickup":                0,
}

// PaymentMethods accepted. Online gateways are stubs until merchant credentials exist.
var PaymentMethods = map[string]bool{"cod": true, "esewa": true, "khalti": true, "fonepay": true}

// Service holds order data access.
type Service struct{ pool *pgxpool.Pool }

// NewService creates the order service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Tracking is the public tracking view.
type Tracking struct {
	Ref       string `json:"ref"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	TotalNpr  int    `json:"totalNpr"`
}

// Track returns the order only when both ref and phone match; nil otherwise.
func (s *Service) Track(ctx context.Context, ref, phone string) (*Tracking, error) {
	t := &Tracking{}
	var created time.Time
	err := s.pool.QueryRow(ctx, `SELECT ref, status, created_at, total_npr FROM orders WHERE ref = $1 AND phone = $2`, ref, phone).
		Scan(&t.Ref, &t.Status, &created, &t.TotalNpr)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.CreatedAt = created.UTC().Format(time.RFC3339)
	return t, nil
}

// ---------------------------------------------------------------- handlers

// Handlers serves /api/orders*.
type Handlers struct {
	svc    *Service
	limits *httpx.Limits
	log    *slog.Logger
}

// NewHandlers creates order handlers.
func NewHandlers(svc *Service, limits *httpx.Limits, log *slog.Logger) *Handlers {
	return &Handlers{svc: svc, limits: limits, log: log}
}

// Register adds routes.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.Handle("POST /api/orders", httpx.Handler(h.create))
	mux.Handle("GET /api/orders/track", httpx.Handler(h.track))
}

type createRequest struct {
	Name          string  `json:"name"`
	Phone         string  `json:"phone"`
	Email         *string `json:"email"`
	Address       string  `json:"address"`
	City          string  `json:"city"`
	PaymentMethod string  `json:"paymentMethod"`
}

type createResponse struct {
	Ref         string `json:"ref"`
	TotalNpr    int    `json:"totalNpr"`
	DeliveryNpr int    `json:"deliveryNpr"`
	Status      string `json:"status"`
}

type lockedLine struct {
	productID    string
	variantID    string
	qty          int
	title        string
	price        int
	stock        int
	variants     []catalog.Variant
	unitPrice    int
	variantLabel string
}

func (h *Handlers) create(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := httpx.Check(h.limits.Orders, httpx.ClientIPFrom(ctx).String()); err != nil {
		return err
	}
	sess := auth.FromContext(ctx)
	if sess == nil {
		return httpx.NewError(http.StatusForbidden, "csrf_failed", "Missing session. Reload the page and try again.")
	}
	var req createRequest
	if err := httpx.Decode(w, r, &req, 8<<10); err != nil {
		return err
	}
	var v httpx.Validator
	name, ok := httpx.CleanLine(req.Name, 80)
	v.Check(ok && len([]rune(name)) >= 2, "name", "invalid", "Please enter your full name (2-80 characters)")
	phone, ok := httpx.NormalizePhone(req.Phone)
	v.Check(ok, "phone", "invalid", "Phone must be a 10-digit Nepali mobile number")
	var email *string
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		e, ok := httpx.NormalizeEmail(*req.Email)
		v.Check(ok, "email", "invalid", "Please enter a valid email address")
		email = &e
	}
	delivery, cityOK := DeliveryFee[req.City]
	v.Check(cityOK, "city", "invalid", "Please pick a delivery area")
	address, ok := httpx.CleanLine(req.Address, 300)
	if !ok {
		v.Fail("address", "invalid", "Address must be at most 300 characters")
	} else if req.City != "Store pickup" && len([]rune(address)) < 5 {
		v.Fail("address", "required", "Please enter a delivery address")
	}
	v.Check(PaymentMethods[req.PaymentMethod], "paymentMethod", "invalid", "Please pick a payment method")
	if err := v.Err(); err != nil {
		return err
	}
	if sess.CartID == nil {
		return httpx.NewError(http.StatusBadRequest, "cart_empty", "Your cart is empty")
	}
	status := "pending_payment"
	if req.PaymentMethod == "cod" {
		status = "confirmed"
	}

	var resp createResponse
	err := pgx.BeginFunc(ctx, h.svc.pool, func(tx pgx.Tx) error {
		// Lock the cart's products (ordered by id to avoid deadlocks) and read
		// current prices + stock inside the transaction.
		rows, err := tx.Query(ctx, `
			SELECT ci.product_id::text, ci.variant_id, ci.qty, p.title, p.price_npr, p.stock, p.variants
			  FROM cart_items ci JOIN products p ON p.id = ci.product_id
			 WHERE ci.cart_id = $1
			 ORDER BY p.id
			   FOR UPDATE OF p`, *sess.CartID)
		if err != nil {
			return err
		}
		var lines []*lockedLine
		for rows.Next() {
			l := &lockedLine{}
			if err := rows.Scan(&l.productID, &l.variantID, &l.qty, &l.title, &l.price, &l.stock, &l.variants); err != nil {
				rows.Close()
				return err
			}
			lines = append(lines, l)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(lines) == 0 {
			return httpx.NewError(http.StatusBadRequest, "cart_empty", "Your cart is empty")
		}

		need := map[string]int{}
		stock := map[string]int{}
		titles := map[string]string{}
		subtotal := 0
		for _, l := range lines {
			price, label, ok := cart.UnitPrice(l.price, l.variants, l.variantID)
			if !ok {
				return httpx.NewError(http.StatusConflict, "cart_changed", "An item in your cart is no longer available in that configuration. Please review your cart.")
			}
			l.unitPrice = price
			if label != nil {
				l.variantLabel = *label
			}
			subtotal += price * l.qty
			need[l.productID] += l.qty
			stock[l.productID] = l.stock
			titles[l.productID] = l.title
		}
		ids := make([]string, 0, len(need))
		for id := range need {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			if need[id] > stock[id] {
				left := stock[id]
				msg := titles[id] + " is out of stock"
				if left > 0 {
					msg = "Only " + strconv.Itoa(left) + " × " + titles[id] + " left in stock"
				}
				return &httpx.Error{Status: http.StatusConflict, Code: "out_of_stock", Message: msg}
			}
		}

		total := subtotal + delivery
		var orderID, ref string
		for attempt := 0; ; attempt++ {
			ref = refs.New(refs.Order)
			// Savepoint so a ref collision does not abort the whole transaction.
			err := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
				return sp.QueryRow(ctx, `INSERT INTO orders
					(ref, user_id, name, phone, email, address, city, payment_method, status, subtotal_npr, delivery_npr, total_npr)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id::text`,
					ref, sess.UserID, name, phone, email, address, req.City, req.PaymentMethod, status, subtotal, delivery, total).Scan(&orderID)
			})
			if err == nil {
				break
			}
			if !db.IsUniqueViolation(err, "orders_ref_key") || attempt >= 4 {
				return err
			}
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx, `INSERT INTO order_items
				(order_id, product_id, variant_id, title, variant_label, unit_price_npr, qty, line_npr)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				orderID, l.productID, l.variantID, l.title, l.variantLabel, l.unitPrice, l.qty, l.unitPrice*l.qty); err != nil {
				return err
			}
		}
		for _, id := range ids {
			if _, err := tx.Exec(ctx, `UPDATE products SET stock = stock - $1 WHERE id = $2`, need[id], id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, *sess.CartID); err != nil {
			return err
		}
		resp = createResponse{Ref: ref, TotalNpr: total, DeliveryNpr: delivery, Status: status}
		return nil
	})
	if err != nil {
		return err
	}
	h.log.Info("order placed", "requestId", httpx.RequestIDFrom(ctx), "ref", resp.Ref, "totalNpr", resp.TotalNpr,
		"payment", req.PaymentMethod, "phone", httpx.MaskPhone(phone))
	httpx.WriteJSON(w, http.StatusCreated, resp)
	return nil
}

func trackNotFound() error {
	return httpx.NewError(http.StatusNotFound, "not_found", "We couldn't find an order with that reference and phone number")
}

func (h *Handlers) track(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := httpx.Check(h.limits.Track, httpx.ClientIPFrom(ctx).String()); err != nil {
		return err
	}
	q := r.URL.Query()
	ref := strings.ToUpper(strings.TrimSpace(q.Get("ref")))
	phone, ok := httpx.NormalizePhone(q.Get("phone"))
	// Malformed input gets the same 404 as a mismatch: no oracle for which part was wrong.
	if !ok || !refs.ValidOrder(ref) {
		return trackNotFound()
	}
	t, err := h.svc.Track(ctx, ref, phone)
	if err != nil {
		return err
	}
	if t == nil {
		return trackNotFound()
	}
	httpx.WriteJSON(w, http.StatusOK, t)
	return nil
}
