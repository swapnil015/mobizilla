package httpx

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Validator collects per-field problems and turns them into one 400 response.
type Validator struct {
	fields map[string]string
	first  string
}

// Fail records a problem for field (first message wins per field).
func (v *Validator) Fail(field, code, msg string) {
	if v.fields == nil {
		v.fields = map[string]string{}
	}
	if _, exists := v.fields[field]; exists {
		return
	}
	v.fields[field] = code
	if v.first == "" {
		v.first = msg
	}
}

// Check records a problem when ok is false.
func (v *Validator) Check(ok bool, field, code, msg string) {
	if !ok {
		v.Fail(field, code, msg)
	}
}

// Has reports whether field already failed.
func (v *Validator) Has(field string) bool { _, ok := v.fields[field]; return ok }

// Err returns nil when everything passed, else a validation_failed *Error.
func (v *Validator) Err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return Validation(v.first, v.fields)
}

// CleanLine trims, validates UTF-8, rejects control characters and collapses
// internal whitespace runs to single spaces. ok=false if invalid or longer than maxRunes.
func CleanLine(s string, maxRunes int) (string, bool) {
	if !utf8.ValidString(s) {
		return "", false
	}
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range strings.TrimSpace(s) {
		switch {
		case r == ' ' || r == '\t' || r == ' ':
			space = true
			continue
		case unicode.IsControl(r) || isInvisible(r):
			return "", false
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	out := b.String()
	if utf8.RuneCountInString(out) > maxRunes {
		return "", false
	}
	return out, true
}

// CleanText is CleanLine for multi-line input (notes): newlines are kept
// (normalised to \n, at most 2 in a row), other control characters rejected.
func CleanText(s string, maxRunes int) (string, bool) {
	if !utf8.ValidString(s) {
		return "", false
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, l := range lines {
		cl, ok := CleanLine(l, maxRunes)
		if !ok {
			return "", false
		}
		if cl == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		out = append(out, cl)
	}
	res := strings.TrimSpace(strings.Join(out, "\n"))
	if utf8.RuneCountInString(res) > maxRunes {
		return "", false
	}
	return res, true
}

// isInvisible flags bidi overrides and zero-width characters often used for spoofing.
func isInvisible(r rune) bool {
	switch {
	case r >= 0x200B && r <= 0x200F, r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069, r == 0xFEFF:
		return true
	}
	return false
}

var nepaliMobile = regexp.MustCompile(`^9[678]\d{8}$`)

// NormalizePhone accepts "98XXXXXXXX", "+977 98XXXXXXXX", "98-XXXX-XXXX" etc. and
// returns the bare 10-digit Nepali mobile number.
func NormalizePhone(s string) (string, bool) {
	if len(s) > 32 {
		return "", false
	}
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '(' || r == ')':
		case r == '+' && b.Len() == 0:
		default:
			return "", false
		}
	}
	p := b.String()
	if len(p) == 13 && strings.HasPrefix(p, "977") {
		p = p[3:]
	}
	if !nepaliMobile.MatchString(p) {
		return "", false
	}
	return p, true
}

// NormalizeEmail validates a bare address (no display name) and lower-cases it.
func NormalizeEmail(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 254 || !utf8.ValidString(s) {
		return "", false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || addr.Name != "" {
		return "", false
	}
	local, domain, ok := strings.Cut(s, "@")
	if !ok || local == "" || len(local) > 64 || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", false
	}
	for _, r := range s {
		if r > unicode.MaxASCII || unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", false
		}
	}
	return strings.ToLower(s), true
}

// MaskPhone keeps the first two and last two digits: 98******78.
func MaskPhone(p string) string {
	if len(p) < 5 {
		return "***"
	}
	return p[:2] + strings.Repeat("*", len(p)-4) + p[len(p)-2:]
}

// MaskEmail keeps the first character of the local part and the domain: a***@x.com.
func MaskEmail(e string) string {
	local, domain, ok := strings.Cut(e, "@")
	if !ok || local == "" {
		return "***"
	}
	return local[:1] + "***@" + domain
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID validates the canonical textual UUID form before it reaches the DB.
func IsUUID(s string) bool { return uuidRe.MatchString(s) }
