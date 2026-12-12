// Package config loads and validates runtime configuration from environment variables.
package config

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const devDatabaseURL = "postgres://mobizilla:mobizilla_dev_password@127.0.0.1:5433/mobizilla?sslmode=disable"

// Config is the validated process configuration.
type Config struct {
	Env              string // "development" | "production"
	DatabaseURL      string
	BindAddr         string
	Port             int
	CSRFSecret       []byte
	CSRFSecretRandom bool // true when generated per process (development only)
	AllowedOrigins   []string
	TrustedProxies   []netip.Prefix
	// ProxySecret, when set, is shared with the Next.js frontend. Requests carrying it may name the
	// visitor's address in X-Mobizilla-Client-IP (needed when the frontend runs on Vercel).
	ProxySecret     []byte
	AnthropicAPIKey string
	ChatModel       string
	Seed            bool
}

// Production reports whether APP_ENV=production.
func (c *Config) Production() bool { return c.Env == "production" }

// Addr is the listen address, e.g. 127.0.0.1:8080.
func (c *Config) Addr() string { return net.JoinHostPort(c.BindAddr, strconv.Itoa(c.Port)) }

// Load reads the configuration from the environment and validates it.
func Load() (*Config, error) { return load(os.Getenv) }

func load(getenv func(string) string) (*Config, error) {
	c := &Config{}
	var errs []error

	c.Env = strings.ToLower(strings.TrimSpace(getenv("APP_ENV")))
	if c.Env == "" {
		c.Env = "development"
	}
	if c.Env != "development" && c.Env != "production" {
		errs = append(errs, fmt.Errorf("APP_ENV must be development or production"))
	}
	prod := c.Env == "production"

	c.DatabaseURL = strings.TrimSpace(getenv("DATABASE_URL"))
	if c.DatabaseURL == "" {
		if prod {
			errs = append(errs, errors.New("DATABASE_URL is required in production"))
		}
		c.DatabaseURL = devDatabaseURL
	}

	c.BindAddr = strings.TrimSpace(getenv("BIND_ADDR"))
	if c.BindAddr == "" {
		c.BindAddr = "127.0.0.1"
	}
	if _, err := netip.ParseAddr(c.BindAddr); err != nil && c.BindAddr != "localhost" {
		errs = append(errs, fmt.Errorf("BIND_ADDR must be an IP address"))
	}

	c.Port = 8080
	if p := strings.TrimSpace(getenv("PORT")); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			errs = append(errs, fmt.Errorf("PORT must be 1-65535"))
		} else {
			c.Port = n
		}
	}

	if ps := getenv("PROXY_SECRET"); ps != "" {
		if len(ps) < 32 {
			errs = append(errs, errors.New("PROXY_SECRET must be at least 32 bytes"))
		} else {
			c.ProxySecret = []byte(ps)
		}
	}

	secret := getenv("CSRF_SECRET")
	switch {
	case secret != "" && len(secret) < 32:
		errs = append(errs, errors.New("CSRF_SECRET must be at least 32 bytes"))
	case secret != "":
		c.CSRFSecret = []byte(secret)
	case prod:
		errs = append(errs, errors.New("CSRF_SECRET is required in production (at least 32 bytes)"))
	default:
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return nil, fmt.Errorf("generate CSRF secret: %w", err)
		}
		c.CSRFSecret = b
		c.CSRFSecretRandom = true
	}

	origins := getenv("ALLOWED_ORIGINS")
	if strings.TrimSpace(origins) == "" {
		origins = "http://localhost:3000"
	}
	for _, o := range strings.Split(origins, ",") {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		u, err := url.Parse(o)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.User != nil {
			errs = append(errs, fmt.Errorf("ALLOWED_ORIGINS entry %q is not an origin like https://example.com", o))
			continue
		}
		if prod && u.Scheme != "https" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" {
			errs = append(errs, fmt.Errorf("ALLOWED_ORIGINS entry %q must use https in production", o))
		}
		c.AllowedOrigins = append(c.AllowedOrigins, strings.ToLower(u.Scheme+"://"+u.Host))
	}
	if len(c.AllowedOrigins) == 0 {
		errs = append(errs, errors.New("ALLOWED_ORIGINS must list at least one origin"))
	}

	proxies := getenv("TRUSTED_PROXIES")
	if strings.TrimSpace(proxies) == "" {
		proxies = "127.0.0.1,::1"
	}
	for _, p := range strings.Split(proxies, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.Contains(p, "/") {
			pfx, err := netip.ParsePrefix(p)
			if err != nil {
				errs = append(errs, fmt.Errorf("TRUSTED_PROXIES entry %q is invalid", p))
				continue
			}
			c.TrustedProxies = append(c.TrustedProxies, pfx.Masked())
			continue
		}
		a, err := netip.ParseAddr(p)
		if err != nil {
			errs = append(errs, fmt.Errorf("TRUSTED_PROXIES entry %q is invalid", p))
			continue
		}
		a = a.Unmap()
		c.TrustedProxies = append(c.TrustedProxies, netip.PrefixFrom(a, a.BitLen()))
	}

	c.AnthropicAPIKey = strings.TrimSpace(getenv("ANTHROPIC_API_KEY"))
	c.ChatModel = strings.TrimSpace(getenv("CHAT_MODEL"))
	if c.ChatModel == "" {
		c.ChatModel = "claude-haiku-5-5"
	}

	c.Seed = !prod
	if s := strings.TrimSpace(getenv("SEED")); s != "" {
		b, err := strconv.ParseBool(s)
		if err != nil {
			errs = append(errs, errors.New("SEED must be true or false"))
		}
		c.Seed = b
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return c, nil
}
