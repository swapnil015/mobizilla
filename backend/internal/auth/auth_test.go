package auth

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHashAndVerify(t *testing.T) {
	ctx := context.Background()
	h, err := HashPassword(ctx, "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Fatalf("unexpected PHC string %q", h)
	}
	ok, err := VerifyPassword(ctx, "correct horse battery", h)
	if err != nil || !ok {
		t.Fatalf("verify correct password: ok=%v err=%v", ok, err)
	}
	ok, err = VerifyPassword(ctx, "correct horse batterY", h)
	if err != nil || ok {
		t.Fatalf("verify wrong password: ok=%v err=%v", ok, err)
	}
}

func TestHashUsesRandomSalt(t *testing.T) {
	ctx := context.Background()
	a, _ := HashPassword(ctx, "same password here")
	b, _ := HashPassword(ctx, "same password here")
	if a == b {
		t.Fatal("two hashes of the same password must differ (random salt)")
	}
}

func TestVerifyRejectsMalformedAndAbusiveHashes(t *testing.T) {
	ctx := context.Background()
	bad := []string{
		"",
		"plaintext",
		"$argon2i$v=19$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=18$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=4194304,t=3,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA", // 4 GiB memory: refused
		"$argon2id$v=19$m=65536,t=1000,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=65536,t=3,p=2$!!!$aGFzaGhhc2hoYXNoaGFzaA",
	}
	for _, h := range bad {
		if ok, err := VerifyPassword(ctx, "x", h); ok || err == nil {
			t.Errorf("hash %q: expected error, got ok=%v err=%v", h, ok, err)
		}
	}
}

func TestDummyVerifyCostsAboutTheSame(t *testing.T) {
	ctx := context.Background()
	WarmDummyHash()
	h, _ := HashPassword(ctx, "a real password")
	start := time.Now()
	_, _ = VerifyPassword(ctx, "guess guess guess", h)
	real := time.Since(start)
	start = time.Now()
	VerifyDummy(ctx, "guess guess guess")
	dummy := time.Since(start)
	if dummy < real/3 {
		t.Fatalf("dummy verification too fast (%v vs %v): would leak whether an email exists", dummy, real)
	}
}

func newTestStore() *Store {
	secret := make([]byte, 32)
	_, _ = rand.Read(secret)
	return NewStore(nil, secret, false, []string{"http://localhost:3000"})
}

func testSession() *Session {
	tok, _ := newToken()
	return &Session{ID: "s", token: tok}
}

func TestCSRFToken(t *testing.T) {
	s := newTestStore()
	a, b := testSession(), testSession()
	ta := s.CSRFToken(a)
	if !s.ValidCSRF(a, ta) {
		t.Fatal("own token must validate")
	}
	if s.ValidCSRF(b, ta) {
		t.Fatal("token must be bound to its session")
	}
	if s.ValidCSRF(a, "") || s.ValidCSRF(nil, ta) || s.ValidCSRF(a, ta[:len(ta)-1]) || s.ValidCSRF(a, ta+"A") {
		t.Fatal("empty, missing-session or tampered tokens must fail")
	}
	other := newTestStore()
	if other.ValidCSRF(a, ta) {
		t.Fatal("token must depend on CSRF_SECRET")
	}
	if s.CSRFToken(a) != ta {
		t.Fatal("token must be deterministic for a session")
	}
}

func TestCSRFMiddleware(t *testing.T) {
	s := newTestStore()
	sess := testSession()
	tok := s.CSRFToken(sess)
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	h := s.CSRF()(ok)

	cases := []struct {
		name    string
		method  string
		origin  string
		referer string
		token   string
		sess    *Session
		want    int
	}{
		{"GET needs nothing", http.MethodGet, "", "", "", nil, 200},
		{"POST valid", http.MethodPost, "http://localhost:3000", "", tok, sess, 200},
		{"POST via referer", http.MethodPost, "", "http://localhost:3000/cart", tok, sess, 200},
		{"POST missing token", http.MethodPost, "http://localhost:3000", "", "", sess, 403},
		{"POST bad origin", http.MethodPost, "https://evil.example", "", tok, sess, 403},
		{"POST origin null", http.MethodPost, "null", "", tok, sess, 403},
		{"POST no origin no referer", http.MethodPost, "", "", tok, sess, 403},
		{"POST lookalike origin", http.MethodPost, "http://localhost:3000.evil.example", "", tok, sess, 403},
		{"DELETE no session", http.MethodDelete, "http://localhost:3000", "", tok, nil, 403},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(c.method, "/api/x", nil)
			if c.origin != "" {
				req.Header.Set("Origin", c.origin)
			}
			if c.referer != "" {
				req.Header.Set("Referer", c.referer)
			}
			if c.token != "" {
				req.Header.Set("X-CSRF-Token", c.token)
			}
			if c.sess != nil {
				req = req.WithContext(WithSession(req.Context(), c.sess))
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("got %d want %d (%s)", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

func TestSessionTokensAreRandomAndHashed(t *testing.T) {
	a, _ := newToken()
	b, _ := newToken()
	if len(a) != 32 || string(a) == string(b) {
		t.Fatal("tokens must be 32 random bytes")
	}
	if h := hashToken(a); len(h) != 32 || string(h) == string(a) {
		t.Fatal("stored value must be SHA-256 of the token")
	}
}
