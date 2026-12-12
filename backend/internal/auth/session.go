// Package auth implements sessions, CSRF protection, password hashing and the
// /api/session + /api/auth/* endpoints.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mobizilla/backend/internal/httpx"
)

// CookieName is the session cookie.
const CookieName = "mz_session"

// SessionTTL is the absolute lifetime of a session (server-side and cookie).
const SessionTTL = 30 * 24 * time.Hour

const tokenLen = 32

// Session is the server-side view of the visitor's session.
type Session struct {
	ID        string
	UserID    *string
	CartID    *string
	ExpiresAt time.Time
	token     []byte // raw 32-byte token from the cookie; never stored or logged
}

type ctxKey struct{}

// FromContext returns the current session or nil.
func FromContext(ctx context.Context) *Session {
	s, _ := ctx.Value(ctxKey{}).(*Session)
	return s
}

// WithSession stores s in ctx.
func WithSession(ctx context.Context, s *Session) context.Context {
	return context.WithValue(ctx, ctxKey{}, s)
}

// Store persists sessions in PostgreSQL. Only SHA-256(token) is stored.
type Store struct {
	pool    *pgxpool.Pool
	secret  []byte
	secure  bool
	origins map[string]bool
}

// NewStore creates a session store.
func NewStore(pool *pgxpool.Pool, csrfSecret []byte, secureCookies bool, allowedOrigins []string) *Store {
	o := make(map[string]bool, len(allowedOrigins))
	for _, a := range allowedOrigins {
		o[strings.ToLower(a)] = true
	}
	return &Store{pool: pool, secret: csrfSecret, secure: secureCookies, origins: o}
}

func hashToken(tok []byte) []byte {
	h := sha256.Sum256(tok)
	return h[:]
}

func newToken() ([]byte, error) {
	b := make([]byte, tokenLen)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}

// CSRFToken = base64url(HMAC-SHA256(CSRF_SECRET, session token)).
func (s *Store) CSRFToken(sess *Session) string {
	return base64.RawURLEncoding.EncodeToString(s.csrfMAC(sess.token))
}

func (s *Store) csrfMAC(token []byte) []byte {
	m := hmac.New(sha256.New, s.secret)
	m.Write(token)
	return m.Sum(nil)
}

// ValidCSRF compares the presented token with the expected one in constant time.
func (s *Store) ValidCSRF(sess *Session, presented string) bool {
	if sess == nil || len(sess.token) != tokenLen || presented == "" || len(presented) > 128 {
		return false
	}
	got, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(presented, "="))
	if err != nil {
		return false
	}
	return hmac.Equal(got, s.csrfMAC(sess.token))
}

func (s *Store) setCookie(w http.ResponseWriter, token []byte, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    base64.RawURLEncoding.EncodeToString(token),
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Store) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// lookup resolves the cookie to a live session (nil if absent/invalid/expired).
func (s *Store) lookup(ctx context.Context, r *http.Request) (*Session, error) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" || len(c.Value) > 64 {
		return nil, nil
	}
	tok, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil || len(tok) != tokenLen {
		return nil, nil
	}
	sess := &Session{token: tok}
	err = s.pool.QueryRow(ctx,
		`SELECT id::text, user_id::text, cart_id::text, expires_at
		   FROM sessions WHERE token_hash = $1 AND expires_at > now()`, hashToken(tok)).
		Scan(&sess.ID, &sess.UserID, &sess.CartID, &sess.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sess, nil
}

// Load is middleware that attaches the current session (if any) to the request context.
func (s *Store) Load() httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, err := s.lookup(r.Context(), r)
			if err != nil {
				httpx.WriteError(w, r, err)
				return
			}
			if sess != nil {
				r = r.WithContext(WithSession(r.Context(), sess))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isSafeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// originAllowed checks Origin, falling back to Referer, against ALLOWED_ORIGINS.
// A state-changing request carrying neither header is rejected.
func (s *Store) originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		ref := r.Header.Get("Referer")
		if ref == "" {
			return false
		}
		u, err := url.Parse(ref)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return false
		}
		origin = u.Scheme + "://" + u.Host
	}
	if origin == "null" || len(origin) > 256 {
		return false
	}
	return s.origins[strings.ToLower(origin)]
}

// CSRF is middleware that protects every non-GET/HEAD/OPTIONS request with an
// Origin/Referer allow-list check and the session-bound X-CSRF-Token header.
func (s *Store) CSRF() httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isSafeMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}
			if !s.originAllowed(r) {
				httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "origin_not_allowed", "Request origin is not allowed"))
				return
			}
			if !s.ValidCSRF(FromContext(r.Context()), r.Header.Get("X-CSRF-Token")) {
				httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "csrf_failed", "Missing or invalid CSRF token. Reload the page and try again."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// createGuest inserts a new anonymous session and sets the cookie.
func (s *Store) createGuest(ctx context.Context, w http.ResponseWriter) (*Session, error) {
	tok, err := newToken()
	if err != nil {
		return nil, err
	}
	sess := &Session{token: tok, ExpiresAt: time.Now().Add(SessionTTL).UTC().Truncate(time.Second)}
	if err := s.pool.QueryRow(ctx,
		`INSERT INTO sessions (token_hash, expires_at) VALUES ($1, $2) RETURNING id::text`,
		hashToken(tok), sess.ExpiresAt).Scan(&sess.ID); err != nil {
		return nil, err
	}
	s.setCookie(w, tok, sess.ExpiresAt)
	return sess, nil
}

// signIn rotates the session: the old session row is deleted and a brand-new
// token is issued for userID. The guest cart is kept (register) or merged into
// the user's saved cart (login). Everything happens in one transaction.
func (s *Store) signIn(ctx context.Context, w http.ResponseWriter, old *Session, userID string) (*Session, error) {
	tok, err := newToken()
	if err != nil {
		return nil, err
	}
	sess := &Session{token: tok, UserID: &userID, ExpiresAt: time.Now().Add(SessionTTL).UTC().Truncate(time.Second)}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var guestCart *string
		if old != nil && old.CartID != nil {
			// Only an anonymous cart may be adopted; never another user's cart.
			var owner *string
			err := tx.QueryRow(ctx, `SELECT user_id::text FROM carts WHERE id = $1 FOR UPDATE`, *old.CartID).Scan(&owner)
			if err == nil && owner == nil {
				guestCart = old.CartID
			} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		var userCart *string
		var id string
		err := tx.QueryRow(ctx, `SELECT id::text FROM carts WHERE user_id = $1 FOR UPDATE`, userID).Scan(&id)
		switch {
		case err == nil:
			userCart = &id
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}

		switch {
		case guestCart != nil && userCart == nil:
			if _, err := tx.Exec(ctx, `UPDATE carts SET user_id = $1 WHERE id = $2`, userID, *guestCart); err != nil {
				return err
			}
			sess.CartID = guestCart
		case guestCart != nil && userCart != nil:
			if _, err := tx.Exec(ctx, `
				INSERT INTO cart_items (cart_id, product_id, variant_id, qty)
				SELECT $1, product_id, variant_id, qty FROM cart_items WHERE cart_id = $2
				ON CONFLICT (cart_id, product_id, variant_id)
				DO UPDATE SET qty = LEAST(5, cart_items.qty + EXCLUDED.qty)`, *userCart, *guestCart); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM carts WHERE id = $1`, *guestCart); err != nil {
				return err
			}
			sess.CartID = userCart
		default:
			sess.CartID = userCart
		}

		if old != nil {
			if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, old.ID); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO sessions (token_hash, user_id, cart_id, expires_at) VALUES ($1, $2, $3, $4) RETURNING id::text`,
			hashToken(tok), userID, sess.CartID, sess.ExpiresAt).Scan(&sess.ID); err != nil {
			return err
		}
		// Keep at most 10 live sessions per user.
		_, err = tx.Exec(ctx, `
			DELETE FROM sessions WHERE user_id = $1 AND id NOT IN (
				SELECT id FROM sessions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 10)`, userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.setCookie(w, tok, sess.ExpiresAt)
	return sess, nil
}

// destroy deletes the session server-side and clears the cookie.
func (s *Store) destroy(ctx context.Context, w http.ResponseWriter, sess *Session) error {
	if sess != nil {
		if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, sess.ID); err != nil {
			return err
		}
	}
	s.clearCookie(w)
	return nil
}

// StartJanitor deletes expired sessions periodically.
func (s *Store) StartJanitor(ctx context.Context, log *slog.Logger) {
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			if tag, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`); err == nil {
				if tag.RowsAffected() > 0 {
					log.Info("expired sessions removed", "count", tag.RowsAffected())
				}
			} else if ctx.Err() == nil {
				log.Warn("session janitor failed", "err", err.Error())
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}
