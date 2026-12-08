// Package support holds small shared value helpers that do not belong to a
// single domain.
package support

import (
	"strings"
	"unicode"
)

// Slug builds a URL-safe identifier from a human title. Callers append a short
// suffix when two titles would otherwise collide.
func Slug(value string) string {
	var builder strings.Builder
	previousDash := false

	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			builder.WriteRune(r)
			previousDash = false
		case !previousDash && builder.Len() > 0:
			builder.WriteByte('-')
			previousDash = true
		}
	}

	return strings.Trim(builder.String(), "-")
}
