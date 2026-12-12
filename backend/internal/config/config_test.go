package config

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDevelopmentDefaults(t *testing.T) {
	c, err := load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr() != "127.0.0.1:8080" || !c.CSRFSecretRandom || len(c.CSRFSecret) != 32 || !c.Seed || c.AllowedOrigins[0] != "http://localhost:3000" || len(c.TrustedProxies) != 2 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestProductionRequiresSecrets(t *testing.T) {
	_, err := load(env(map[string]string{"APP_ENV": "production"}))
	if err == nil || !strings.Contains(err.Error(), "CSRF_SECRET") || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("expected missing secret errors, got %v", err)
	}
	_, err = load(env(map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://x", "CSRF_SECRET": "short", "ALLOWED_ORIGINS": "https://mobizilla.com.np"}))
	if err == nil {
		t.Fatal("short CSRF_SECRET must be rejected")
	}
	c, err := load(env(map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://x", "CSRF_SECRET": strings.Repeat("k", 32), "ALLOWED_ORIGINS": "https://mobizilla.com.np"}))
	if err != nil || c.Seed || !c.Production() {
		t.Fatalf("valid production config rejected: %v", err)
	}
	if _, err := load(env(map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://x", "CSRF_SECRET": strings.Repeat("k", 32), "ALLOWED_ORIGINS": "http://mobizilla.com.np"})); err == nil {
		t.Fatal("plain-http origin must be rejected in production")
	}
}

func TestBadOriginsAndProxies(t *testing.T) {
	for _, o := range []string{"localhost:3000", "http://x.com/path", "ftp://x.com", "*"} {
		if _, err := load(env(map[string]string{"ALLOWED_ORIGINS": o})); err == nil {
			t.Errorf("origin %q should be rejected", o)
		}
	}
	if _, err := load(env(map[string]string{"TRUSTED_PROXIES": "not-an-ip"})); err == nil {
		t.Error("bad proxy accepted")
	}
}
