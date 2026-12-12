package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestNormalizePhone(t *testing.T) {
	ok := map[string]string{
		"9812345678":      "9812345678",
		" 98-1234-5678 ":  "9812345678",
		"+977 9801234567": "9801234567",
		"9779712345678":   "9712345678",
		"(976) 123 45 67": "9761234567",
	}
	for in, want := range ok {
		if got, valid := NormalizePhone(in); !valid || got != want {
			t.Errorf("NormalizePhone(%q)=%q,%v want %q", in, got, valid, want)
		}
	}
	for _, in := range []string{"", "01-4412345", "9512345678", "981234567", "98123456789", "98123x5678", "+9812345678 ext 2", "٩٨١٢٣٤٥٦٧٨"} {
		if _, valid := NormalizePhone(in); valid {
			t.Errorf("NormalizePhone(%q) should be invalid", in)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got, ok := NormalizeEmail("  Asha.Shrestha@Example.COM "); !ok || got != "asha.shrestha@example.com" {
		t.Fatalf("got %q %v", got, ok)
	}
	for _, in := range []string{"", "asha", "asha@", "@x.com", "Asha <a@x.com>", "a@x", "a b@x.com", "a@x.com\r\nBcc: b@y.com", "ä@x.com"} {
		if _, ok := NormalizeEmail(in); ok {
			t.Errorf("NormalizeEmail(%q) should be invalid", in)
		}
	}
}

func TestCleanLine(t *testing.T) {
	if got, ok := CleanLine("  Asha   \t Shrestha ", 80); !ok || got != "Asha Shrestha" {
		t.Fatalf("got %q %v", got, ok)
	}
	for _, in := range []string{"a\x00b", "a\nb", "evil‮txt", "zero​width", string([]byte{0xff, 0xfe})} {
		if _, ok := CleanLine(in, 80); ok {
			t.Errorf("CleanLine(%q) should be rejected", in)
		}
	}
	if _, ok := CleanLine(strings.Repeat("ab", 41), 80); ok {
		t.Error("length limit not enforced")
	}
	if got, ok := CleanText("line one\r\n\n\n\nline two", 100); !ok || got != "line one\n\nline two" {
		t.Errorf("CleanText got %q %v", got, ok)
	}
}

func TestMasking(t *testing.T) {
	if MaskPhone("9812345678") != "98******78" {
		t.Error(MaskPhone("9812345678"))
	}
	if MaskEmail("asha@example.com") != "a***@example.com" {
		t.Error(MaskEmail("asha@example.com"))
	}
}

type sample struct {
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

func decodeBody(body, ct string, limit int64) error {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", ct)
	var s sample
	return Decode(httptest.NewRecorder(), req, &s, limit)
}

func status(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Status
	}
	return 0
}

func TestDecodeStrict(t *testing.T) {
	const js = "application/json"
	if err := decodeBody(`{"name":"a","qty":1}`, js+"; charset=utf-8", 0); err != nil {
		t.Fatalf("valid body rejected: %v", err)
	}
	cases := []struct {
		body, ct string
		limit    int64
		want     int
		code     string
	}{
		{`{"name":"a","admin":true}`, js, 0, 400, "unknown_field"},
		{`{"name":"a"}{"name":"b"}`, js, 0, 400, "invalid_json"},
		{`{"name":"a"} junk`, js, 0, 400, "invalid_json"},
		{`{"name":`, js, 0, 400, "invalid_json"},
		{``, js, 0, 400, "invalid_json"},
		{`{"qty":"1"}`, js, 0, 400, "validation_failed"},
		{`{"name":"a"}`, "text/plain", 0, 415, "unsupported_media_type"},
		{`{"name":"` + strings.Repeat("x", 200) + `"}`, js, 100, 413, "payload_too_large"},
	}
	for _, c := range cases {
		err := decodeBody(c.body, c.ct, c.limit)
		var e *Error
		if !errors.As(err, &e) || e.Status != c.want || e.Code != c.code {
			t.Errorf("body %.40q: got %v (status %d) want %d %s", c.body, err, status(err), c.want, c.code)
		}
	}
}

func TestWriteErrorHidesInternals(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, httptest.NewRequest(http.MethodGet, "/", nil), errors.New(`pq: relation "users" password=hunter2`))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "hunter2") || strings.Contains(rec.Body.String(), "relation") {
		t.Fatalf("internal error leaked: %d %s", rec.Code, rec.Body.String())
	}
	var env struct {
		Error struct{ Code string } `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	if env.Error.Code != "internal_error" {
		t.Fatalf("unexpected envelope %s", rec.Body.String())
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(5, 15*time.Minute)
	now := time.Unix(1_700_000_000, 0)
	l.now = func() time.Time { return now }
	for i := 0; i < 5; i++ {
		if ok, _ := l.Allow("ip|a@x.com"); !ok {
			t.Fatalf("attempt %d should pass", i+1)
		}
	}
	ok, wait := l.Allow("ip|a@x.com")
	if ok || wait < 2*time.Minute || wait > 4*time.Minute {
		t.Fatalf("6th attempt: ok=%v wait=%v (want ~3 min)", ok, wait)
	}
	if ok, _ := l.Allow("ip|b@x.com"); !ok {
		t.Fatal("other key must be independent")
	}
	now = now.Add(3 * time.Minute)
	if ok, _ := l.Allow("ip|a@x.com"); !ok {
		t.Fatal("token should have refilled")
	}
	now = now.Add(time.Hour)
	l.Sweep()
	if l.Len() != 0 {
		t.Fatalf("idle buckets not swept: %d", l.Len())
	}
}

func TestRateLimitedHasRetryAfter(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, httptest.NewRequest(http.MethodGet, "/", nil), RateLimited(1500*time.Millisecond))
	if rec.Code != 429 || rec.Header().Get("Retry-After") != "2" {
		t.Fatalf("got %d Retry-After=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
}

func TestClientIP(t *testing.T) {
	r := NewIPResolver([]netip.Prefix{netip.MustParsePrefix("127.0.0.1/32"), netip.MustParsePrefix("::1/128"), netip.MustParsePrefix("10.0.0.0/8")})
	cases := []struct {
		remote, xff, want string
	}{
		{"203.0.113.9:5000", "", "203.0.113.9"},
		{"203.0.113.9:5000", "1.2.3.4", "203.0.113.9"},               // untrusted peer: XFF ignored
		{"127.0.0.1:5000", "198.51.100.7", "198.51.100.7"},           // trusted proxy
		{"127.0.0.1:5000", "6.6.6.6, 198.51.100.7", "198.51.100.7"},  // spoofed left entry ignored
		{"127.0.0.1:5000", "198.51.100.7, 10.1.2.3", "198.51.100.7"}, // skip trusted hops
		{"127.0.0.1:5000", "garbage", "127.0.0.1"},
		{"[::1]:5000", "2001:db8::1", "2001:db8::1"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = c.remote
		if c.xff != "" {
			req.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := r.ClientIP(req).String(); got != c.want {
			t.Errorf("remote=%s xff=%q: got %s want %s", c.remote, c.xff, got, c.want)
		}
	}
}

func TestRecoverReturnsGeneric500(t *testing.T) {
	h := Recover(discardLogger())(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret detail") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestProxySecret(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	r := NewIPResolver([]netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}).WithProxySecret(secret)
	req := func(sec, client string) *http.Request {
		q := httptest.NewRequest("GET", "/api/products", nil)
		q.RemoteAddr = "203.0.113.9:4000" // e.g. a Vercel server
		if sec != "" {
			q.Header.Set(ProxySecretHeader, sec)
		}
		if client != "" {
			q.Header.Set(ProxyClientHeader, client)
		}
		return q
	}
	cases := []struct {
		sec, client string
		want        string
		internal    bool
	}{
		{string(secret), "198.51.100.7", "198.51.100.7", false}, // visitor forwarded by the frontend
		{string(secret), "", "203.0.113.9", true},               // the frontend's own server-side call
		{"wrong-secret-wrong-secret-wrong!", "198.51.100.7", "203.0.113.9", false},
		{"", "198.51.100.7", "203.0.113.9", false}, // spoofed header without the secret is ignored
	}
	for i, c := range cases {
		got, internal := r.Resolve(req(c.sec, c.client))
		if got.String() != c.want || internal != c.internal {
			t.Errorf("case %d: got %s internal=%v, want %s internal=%v", i, got, internal, c.want, c.internal)
		}
	}
	// Without a configured secret the headers mean nothing.
	if got, internal := NewIPResolver(nil).Resolve(req(string(secret), "198.51.100.7")); got.String() != "203.0.113.9" || internal {
		t.Errorf("no secret configured: got %s internal=%v", got, internal)
	}
}
