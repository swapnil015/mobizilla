// Package refs generates public reference codes such as MZO-7KQ2X9.
package refs

import (
	"crypto/rand"
	"regexp"
)

// Alphabet has 32 unambiguous symbols (no 0/O, 1/I). 256 is a multiple of 32,
// so taking a byte modulo 32 is free of modulo bias.
const Alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

const codeLen = 6

// Prefixes used by the API.
const (
	Repair  = "MZR-"
	TradeIn = "MZS-"
	Order   = "MZO-"
)

// New returns prefix + 6 random characters from Alphabet (30 bits of entropy).
func New(prefix string) string {
	b := make([]byte, codeLen)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	out := make([]byte, 0, len(prefix)+codeLen)
	out = append(out, prefix...)
	for _, c := range b {
		out = append(out, Alphabet[int(c)%len(Alphabet)])
	}
	return string(out)
}

var orderRe = regexp.MustCompile(`^MZO-[2-9A-HJ-NP-Z]{6}$`)

// ValidOrder reports whether s is a well-formed order ref.
func ValidOrder(s string) bool { return orderRe.MatchString(s) }
