package app

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"unicode"
)

func defaultID() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "id-fallback"
	}
	return hex.EncodeToString(buf)
}

func toSlug(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "course"
	}
	return out
}

