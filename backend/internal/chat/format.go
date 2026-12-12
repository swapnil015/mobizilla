package chat

import (
	"strconv"
	"strings"
)

// FormatNPR renders an amount in Nepali/Indian digit grouping: 57500 -> "57,500",
// 104000 -> "1,04,000", 12345678 -> "1,23,45,678".
func FormatNPR(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	if len(s) > 3 {
		head, tail := s[:len(s)-3], s[len(s)-3:]
		var parts []string
		for len(head) > 2 {
			parts = append([]string{head[len(head)-2:]}, parts...)
			head = head[:len(head)-2]
		}
		if head != "" {
			parts = append([]string{head}, parts...)
		}
		s = strings.Join(parts, ",") + "," + tail
	}
	if neg {
		s = "-" + s
	}
	return s
}

// Rs renders "Rs 57,500".
func Rs(n int) string { return "Rs " + FormatNPR(n) }
