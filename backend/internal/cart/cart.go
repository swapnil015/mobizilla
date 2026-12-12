// Package cart serves the session cart. Prices are always read from the
// products table at request time; the cart stores only product, variant and qty.
package cart

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/auth"
	"mobizilla/backend/internal/catalog"
	"mobizilla/backend/internal/httpx"
)

// MaxQty per line and MaxLines per cart.
const (
	MaxQty   = 5
	MaxLines = 20
)

// Line is one cart line.
type Line struct {
	ID           string          `json:"id"`
	Product      catalog.Product `json:"product"`
	VariantID    *string         `json:"variantId"`
	VariantLabel *string         `json:"variantLabel"`
	UnitPriceNpr int             `json:"unitPriceNpr"`
	Qty          int             `json:"qty"`
	LineNpr      int             `json:"lineNpr"`
}

// Cart is the cart response.
type Cart struct {
	Items       []Line `json:"items"`
	SubtotalNpr int    `json:"subtotalNpr"`
	Count       int    `json:"count"`
}

// Service implements cart operations.
type Service struct {
	pool    *pgxpool.Pool
	catalog *catalog.Service
}

// NewService creates the cart service.
func NewService(pool *pgxpool.Pool, cat *catalog.Service) *Service {
	return &Service{pool: pool, catalog: cat}
}

// UnitPrice resolves the server-side unit price for product+variant.
func UnitPrice(price int, variants []catalog.Variant, variantID string) (int, *string, bool) {
	if variantID == "" {
		return price, nil, true
	}
	for _, v := range variants {
		if v.ID == variantID {
			l := v.Label
			return v.PriceNpr, &l, true
		}
	}
	return 0, nil, false
}

// Load returns the cart for cartID (empty cart when nil).
func (s *Service) Load(ctx context.Context, cartID *string) (*Cart, error) {
	c := &Cart{Items: []Line{}}
	if cartID == nil {
		return c, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT ci.id::text, ci.variant_id, ci.qty, p.variants, `+catalog.ListColumns+`
		FROM cart_items ci JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1 ORDER BY ci.created_at, ci.id`, *cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			l        Line
			variant  string
			variants []catalog.Variant
			pr       catalog.Row
		)
		dest := append([]any{&l.ID, &variant, &l.Qty, &variants}, pr.Dest()...)
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		l.Product = pr.Product()
		price, label, ok := UnitPrice(l.Product.PriceNpr, variants, variant)
		if !ok {
			// Variant no longer offered: fall back to the base price.
			price = l.Product.PriceNpr
		}
		if variant != "" {
			v := variant
			l.VariantID = &v
		}
		l.VariantLabel = label
		l.UnitPriceNpr = price
		l.LineNpr = price * l.Qty
		c.Items = append(c.Items, l)
		c.SubtotalNpr += l.LineNpr
		c.Count += l.Qty
	}
	return c, rows.Err()
}

// ensureCart returns the session's cart id, creating and linking one if needed.
func (s *Service) ensureCart(ctx context.Context, sess *auth.Session) (string, error) {
	if sess.CartID != nil {
		return *sess.CartID, nil
	}
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if sess.UserID != nil {
			if err := tx.QueryRow(ctx, `INSERT INTO carts (user_id) VALUES ($1)
				ON CONFLICT (user_id) DO UPDATE SET user_id = EXCLUDED.user_id RETURNING id::text`, *sess.UserID).Scan(&id); err != nil {
				return err
			}
		} else if err := tx.QueryRow(ctx, `INSERT INTO carts DEFAULT VALUES RETURNING id::text`).Scan(&id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE sessions SET cart_id = $1 WHERE id = $2`, id, sess.ID)
		return err
	})
	if err != nil {
		return "", err
	}
	sess.CartID = &id
	return id, nil
}

// ---------------------------------------------------------------- handlers

// Handlers serves /api/cart*.
type Handlers struct{ svc *Service }

// NewHandlers creates cart handlers.
func NewHandlers(svc *Service) *Handlers { return &Handlers{svc: svc} }

// Register adds routes.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/cart", httpx.Handler(h.get))
	mux.Handle("POST /api/cart/items", httpx.Handler(h.add))
	mux.Handle("PATCH /api/cart/items/{id}", httpx.Handler(h.update))
	mux.Handle("DELETE /api/cart/items/{id}", httpx.Handler(h.remove))
}

func (h *Handlers) respond(w http.ResponseWriter, r *http.Request, cartID *string) error {
	c, err := h.svc.Load(r.Context(), cartID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, c)
	return nil
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) error {
	var cartID *string
	if s := auth.FromContext(r.Context()); s != nil {
		cartID = s.CartID
	}
	return h.respond(w, r, cartID)
}

func requireSession(r *http.Request) (*auth.Session, error) {
	s := auth.FromContext(r.Context())
	if s == nil {
		return nil, httpx.NewError(http.StatusForbidden, "csrf_failed", "Missing session. Reload the page and try again.")
	}
	return s, nil
}

type addRequest struct {
	ProductID string  `json:"productId"`
	VariantID *string `json:"variantId"`
	Qty       *int    `json:"qty"`
}

func outOfStock(left int) error {
	if left <= 0 {
		return httpx.NewError(http.StatusConflict, "out_of_stock", "Sorry, this item is out of stock")
	}
	return httpx.NewError(http.StatusConflict, "out_of_stock", "Only "+strconv.Itoa(left)+" left in stock")
}

func (h *Handlers) add(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	sess, err := requireSession(r)
	if err != nil {
		return err
	}
	var req addRequest
	if err := httpx.Decode(w, r, &req, 4<<10); err != nil {
		return err
	}
	var v httpx.Validator
	v.Check(httpx.IsUUID(req.ProductID), "productId", "invalid", "Unknown product")
	v.Check(req.Qty != nil && *req.Qty >= 1 && *req.Qty <= MaxQty, "qty", "invalid", "Quantity must be between 1 and 5")
	if req.VariantID != nil {
		v.Check(len(*req.VariantID) >= 1 && len(*req.VariantID) <= 40, "variantId", "invalid", "Unknown variant")
	}
	if err := v.Err(); err != nil {
		return err
	}
	p, err := h.svc.catalog.ByID(ctx, req.ProductID)
	if err != nil {
		return err
	}
	if p == nil {
		return httpx.NewError(http.StatusNotFound, "not_found", "Product not found")
	}
	variant := ""
	switch {
	case len(p.Variants) > 0 && req.VariantID == nil:
		return httpx.Validation("Please choose a configuration", map[string]string{"variantId": "required"})
	case len(p.Variants) > 0:
		if _, ok := p.FindVariant(*req.VariantID); !ok {
			return httpx.Validation("Unknown variant", map[string]string{"variantId": "invalid"})
		}
		variant = *req.VariantID
	case req.VariantID != nil:
		return httpx.Validation("This product has no variants", map[string]string{"variantId": "invalid"})
	}

	cartID, err := h.svc.ensureCart(ctx, sess)
	if err != nil {
		return err
	}
	// Quantity already in the cart for this product (all variants share stock).
	var inCart, lines, existingLine int
	if err := h.svc.pool.QueryRow(ctx, `SELECT
			COALESCE(SUM(qty) FILTER (WHERE product_id = $2), 0)::int,
			count(*)::int,
			COALESCE(SUM(qty) FILTER (WHERE product_id = $2 AND variant_id = $3), 0)::int
		FROM cart_items WHERE cart_id = $1`, cartID, p.ID, variant).Scan(&inCart, &lines, &existingLine); err != nil {
		return err
	}
	newQty := min(existingLine+*req.Qty, MaxQty)
	if existingLine == 0 && lines >= MaxLines {
		return httpx.NewError(http.StatusConflict, "cart_full", "Your cart is full")
	}
	if inCart-existingLine+newQty > p.Stock {
		return outOfStock(p.Stock - (inCart - existingLine))
	}
	if _, err := h.svc.pool.Exec(ctx, `INSERT INTO cart_items (cart_id, product_id, variant_id, qty) VALUES ($1, $2, $3, $4)
		ON CONFLICT (cart_id, product_id, variant_id) DO UPDATE SET qty = EXCLUDED.qty`, cartID, p.ID, variant, newQty); err != nil {
		return err
	}
	return h.respond(w, r, &cartID)
}

type updateRequest struct {
	Qty *int `json:"qty"`
}

func itemNotFound() error {
	return httpx.NewError(http.StatusNotFound, "not_found", "Cart item not found")
}

func (h *Handlers) update(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	sess, err := requireSession(r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	var req updateRequest
	if err := httpx.Decode(w, r, &req, 1<<10); err != nil {
		return err
	}
	if req.Qty == nil || *req.Qty < 0 || *req.Qty > MaxQty {
		return httpx.Validation("Quantity must be between 0 and 5", map[string]string{"qty": "invalid"})
	}
	if !httpx.IsUUID(id) || sess.CartID == nil {
		return itemNotFound()
	}
	if *req.Qty == 0 {
		return h.delete(w, r, sess, id)
	}
	var productID string
	var stock, otherQty int
	err = h.svc.pool.QueryRow(ctx, `SELECT ci.product_id::text, p.stock,
			COALESCE((SELECT SUM(o.qty) FROM cart_items o WHERE o.cart_id = ci.cart_id AND o.product_id = ci.product_id AND o.id <> ci.id), 0)::int
		FROM cart_items ci JOIN products p ON p.id = ci.product_id
		WHERE ci.id = $1 AND ci.cart_id = $2`, id, *sess.CartID).Scan(&productID, &stock, &otherQty)
	if errors.Is(err, pgx.ErrNoRows) {
		return itemNotFound()
	}
	if err != nil {
		return err
	}
	if otherQty+*req.Qty > stock {
		return outOfStock(stock - otherQty)
	}
	if _, err := h.svc.pool.Exec(ctx, `UPDATE cart_items SET qty = $1 WHERE id = $2 AND cart_id = $3`, *req.Qty, id, *sess.CartID); err != nil {
		return err
	}
	return h.respond(w, r, sess.CartID)
}

func (h *Handlers) delete(w http.ResponseWriter, r *http.Request, sess *auth.Session, id string) error {
	tag, err := h.svc.pool.Exec(r.Context(), `DELETE FROM cart_items WHERE id = $1 AND cart_id = $2`, id, *sess.CartID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return itemNotFound()
	}
	return h.respond(w, r, sess.CartID)
}

func (h *Handlers) remove(w http.ResponseWriter, r *http.Request) error {
	sess, err := requireSession(r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	if !httpx.IsUUID(id) || sess.CartID == nil {
		return itemNotFound()
	}
	return h.delete(w, r, sess, id)
}
