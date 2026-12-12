package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"mobizilla/backend/internal/db"
	"mobizilla/backend/internal/httpx"
)

// User is the public user shape.
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// Handlers serves /api/session and /api/auth/*.
type Handlers struct {
	store  *Store
	limits *httpx.Limits
	log    *slog.Logger
}

// NewHandlers wires the auth endpoints.
func NewHandlers(store *Store, limits *httpx.Limits, log *slog.Logger) *Handlers {
	return &Handlers{store: store, limits: limits, log: log}
}

// Register adds the routes to mux.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/session", httpx.Handler(h.getSession))
	mux.Handle("POST /api/auth/register", httpx.Handler(h.register))
	mux.Handle("POST /api/auth/login", httpx.Handler(h.login))
	mux.Handle("POST /api/auth/logout", httpx.Handler(h.logout))
}

func (h *Handlers) loadUser(ctx context.Context, id string) (*User, error) {
	u := &User{}
	err := h.store.pool.QueryRow(ctx, `SELECT id::text, name, email, phone FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.Phone)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (h *Handlers) cartCount(ctx context.Context, sess *Session) (int, error) {
	if sess.CartID == nil {
		return 0, nil
	}
	var n int
	err := h.store.pool.QueryRow(ctx, `SELECT COALESCE(SUM(qty), 0)::int FROM cart_items WHERE cart_id = $1`, *sess.CartID).Scan(&n)
	return n, err
}

type sessionResponse struct {
	CSRFToken string `json:"csrfToken"`
	User      *User  `json:"user"`
	CartCount int    `json:"cartCount"`
}

func (h *Handlers) getSession(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	sess := FromContext(ctx)
	if sess == nil {
		if err := httpx.Check(h.limits.NewSession, httpx.ClientIPFrom(ctx).String()); err != nil {
			return err
		}
		var err error
		if sess, err = h.store.createGuest(ctx, w); err != nil {
			return err
		}
	}
	resp := sessionResponse{CSRFToken: h.store.CSRFToken(sess)}
	if sess.UserID != nil {
		u, err := h.loadUser(ctx, *sess.UserID)
		if err != nil {
			return err
		}
		resp.User = u
	}
	n, err := h.cartCount(ctx, sess)
	if err != nil {
		return err
	}
	resp.CartCount = n
	httpx.WriteJSON(w, http.StatusOK, resp)
	return nil
}

// authResponse is returned by register/login. csrfToken is included because the
// session id was rotated, which invalidates the previous token.
type authResponse struct {
	User      *User  `json:"user"`
	CSRFToken string `json:"csrfToken"`
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

// ValidatePassword applies the length policy (in characters, not bytes).
func ValidatePassword(v *httpx.Validator, pw string) {
	n := utf8.RuneCountInString(pw)
	switch {
	case !utf8.ValidString(pw):
		v.Fail("password", "invalid", "Password contains invalid characters")
	case n < MinPasswordLen:
		v.Fail("password", "too_short", "Password must be at least 10 characters")
	case n > MaxPasswordLen:
		v.Fail("password", "too_long", "Password must be at most 128 characters")
	case strings.TrimSpace(pw) == "":
		v.Fail("password", "invalid", "Password must not be blank")
	}
}

func (h *Handlers) register(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := httpx.Check(h.limits.Register, httpx.ClientIPFrom(ctx).String()); err != nil {
		return err
	}
	var req registerRequest
	if err := httpx.Decode(w, r, &req, 8<<10); err != nil {
		return err
	}
	var v httpx.Validator
	name, ok := httpx.CleanLine(req.Name, 80)
	v.Check(ok && utf8.RuneCountInString(name) >= 2, "name", "invalid", "Please enter your full name (2-80 characters)")
	email, ok := httpx.NormalizeEmail(req.Email)
	v.Check(ok, "email", "invalid", "Please enter a valid email address")
	phone, ok := httpx.NormalizePhone(req.Phone)
	v.Check(ok, "phone", "invalid", "Phone must be a 10-digit Nepali mobile number")
	ValidatePassword(&v, req.Password)
	if err := v.Err(); err != nil {
		return err
	}

	hash, err := HashPassword(ctx, req.Password)
	if err != nil {
		return err
	}
	u := &User{Name: name, Email: email, Phone: phone}
	err = h.store.pool.QueryRow(ctx,
		`INSERT INTO users (name, email, phone, password_hash) VALUES ($1, $2, $3, $4) RETURNING id::text`,
		name, email, phone, hash).Scan(&u.ID)
	if db.IsUniqueViolation(err, "users_email_key") {
		return &httpx.Error{Status: http.StatusConflict, Code: "email_taken", Message: "An account with this email already exists. Try signing in.", Fields: map[string]string{"email": "taken"}}
	}
	if err != nil {
		return err
	}
	sess, err := h.store.signIn(ctx, w, FromContext(ctx), u.ID)
	if err != nil {
		return err
	}
	h.log.Info("user registered", "requestId", httpx.RequestIDFrom(ctx), "userId", u.ID, "email", httpx.MaskEmail(email))
	httpx.WriteJSON(w, http.StatusCreated, authResponse{User: u, CSRFToken: h.store.CSRFToken(sess)})
	return nil
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func invalidCredentials() error {
	return httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect")
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ip := httpx.ClientIPFrom(ctx).String()
	if err := httpx.Check(h.limits.LoginIP, ip); err != nil {
		return err
	}
	var req loginRequest
	if err := httpx.Decode(w, r, &req, 8<<10); err != nil {
		return err
	}
	rawEmail := strings.ToLower(strings.TrimSpace(req.Email))
	if len(rawEmail) > 254 {
		rawEmail = rawEmail[:254]
	}
	if err := httpx.Check(h.limits.LoginIPEmail, ip+"|"+rawEmail); err != nil {
		h.log.Warn("login rate limited", "requestId", httpx.RequestIDFrom(ctx), "email", httpx.MaskEmail(rawEmail))
		return err
	}
	var v httpx.Validator
	email, ok := httpx.NormalizeEmail(req.Email)
	v.Check(ok, "email", "invalid", "Please enter a valid email address")
	v.Check(req.Password != "", "password", "required", "Please enter your password")
	if err := v.Err(); err != nil {
		return err
	}
	if utf8.RuneCountInString(req.Password) > MaxPasswordLen {
		VerifyDummy(ctx, "x")
		return invalidCredentials()
	}

	var userID, hash string
	err := h.store.pool.QueryRow(ctx, `SELECT id::text, password_hash FROM users WHERE email = $1`, email).Scan(&userID, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		VerifyDummy(ctx, req.Password) // same cost as a real check: no timing oracle for "email exists"
		return invalidCredentials()
	}
	if err != nil {
		return err
	}
	ok, err = VerifyPassword(ctx, req.Password, hash)
	if err != nil {
		return err
	}
	if !ok {
		h.log.Info("login failed", "requestId", httpx.RequestIDFrom(ctx), "email", httpx.MaskEmail(email))
		return invalidCredentials()
	}
	sess, err := h.store.signIn(ctx, w, FromContext(ctx), userID)
	if err != nil {
		return err
	}
	u, err := h.loadUser(ctx, userID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, authResponse{User: u, CSRFToken: h.store.CSRFToken(sess)})
	return nil
}

func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) error {
	if err := h.store.destroy(r.Context(), w, FromContext(r.Context())); err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}
