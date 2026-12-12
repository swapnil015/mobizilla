package httpx

import (
	"crypto/subtle"
	"net/http"
	"net/netip"
	"strings"
)

// IPResolver determines the real client IP. X-Forwarded-For is honoured only
// when the direct peer (RemoteAddr) is in the trusted proxy list; the chain is
// then walked from the right, skipping trusted hops, so a client cannot spoof
// its address by prepending entries.
type IPResolver struct {
	trusted     []netip.Prefix
	proxySecret []byte
}

// Headers set by the Next.js proxy (frontend/src/proxy.ts) when the frontend runs on another host.
const (
	ProxySecretHeader = "X-Mobizilla-Proxy"
	ProxyClientHeader = "X-Mobizilla-Client-IP"
)

// NewIPResolver builds a resolver for the given trusted proxy prefixes.
func NewIPResolver(trusted []netip.Prefix) *IPResolver { return &IPResolver{trusted: trusted} }

// WithProxySecret makes the resolver accept the visitor address from the frontend proxy, but only
// on requests that carry the shared secret.
func (r *IPResolver) WithProxySecret(secret []byte) *IPResolver {
	r.proxySecret = secret
	return r
}

// Resolve returns the client address. internal is true for the frontend's own server-side calls
// (shared secret present, no visitor address), which are not rate limited per address.
func (r *IPResolver) Resolve(req *http.Request) (addr netip.Addr, internal bool) {
	if len(r.proxySecret) > 0 {
		if got := req.Header.Get(ProxySecretHeader); got != "" && subtle.ConstantTimeCompare([]byte(got), r.proxySecret) == 1 {
			if a, ok := parseIP(req.Header.Get(ProxyClientHeader)); ok {
				return a, false
			}
			return r.ClientIP(req), true
		}
	}
	return r.ClientIP(req), false
}

func (r *IPResolver) isTrusted(a netip.Addr) bool {
	for _, p := range r.trusted {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func parseIP(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	if a, err := netip.ParseAddr(strings.Trim(s, "[]")); err == nil {
		return a.Unmap().WithZone(""), true
	}
	return netip.Addr{}, false
}

// ClientIP returns the client address for req.
func (r *IPResolver) ClientIP(req *http.Request) netip.Addr {
	remote, ok := parseIP(req.RemoteAddr)
	if !ok {
		return netip.IPv4Unspecified()
	}
	if !r.isTrusted(remote) {
		return remote
	}
	xff := req.Header.Values("X-Forwarded-For")
	if len(xff) == 0 {
		return remote
	}
	parts := strings.Split(strings.Join(xff, ","), ",")
	if len(parts) > 20 {
		parts = parts[len(parts)-20:]
	}
	var leftmost netip.Addr
	for i := len(parts) - 1; i >= 0; i-- {
		a, ok := parseIP(parts[i])
		if !ok {
			// Garbage in the chain: stop at the last hop we could verify.
			if leftmost.IsValid() {
				return leftmost
			}
			return remote
		}
		if !r.isTrusted(a) {
			return a
		}
		leftmost = a
	}
	if leftmost.IsValid() {
		return leftmost
	}
	return remote
}
