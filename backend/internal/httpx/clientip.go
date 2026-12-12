package httpx

import (
	"net/http"
	"net/netip"
	"strings"
)

// IPResolver determines the real client IP. X-Forwarded-For is honoured only
// when the direct peer (RemoteAddr) is in the trusted proxy list; the chain is
// then walked from the right, skipping trusted hops, so a client cannot spoof
// its address by prepending entries.
type IPResolver struct {
	trusted []netip.Prefix
}

// NewIPResolver builds a resolver for the given trusted proxy prefixes.
func NewIPResolver(trusted []netip.Prefix) *IPResolver { return &IPResolver{trusted: trusted} }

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
