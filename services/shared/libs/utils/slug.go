package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	noRandomChars int = -1
)

var (
	rgxNonAlphaNumeric          *regexp.Regexp = regexp.MustCompile(`[^a-z0-9]+`)
	rgxLeadingOrTrailingHyphens *regexp.Regexp = regexp.MustCompile(`^-+|-+$`)
)

// Slugify converts a name into a URL-safe slug with a random suffix.
// suffixBytes controls how many random bytes are hex-encoded (3 bytes = 6 hex chars), -1 if not needed.
func Slugify(name string, suffixBytes int) (string, error) {
	if suffixBytes <= 0 && suffixBytes != noRandomChars {
		suffixBytes = 3
	} else if suffixBytes > 32 {
		suffixBytes = 32
	}

	// Decompose diacritics and strip non-spacing marks
	res, _, err := transform.String(
		transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC),
		strings.ToLower(name),
	)
	if err != nil {
		return "", err
	}

	// Replace non-alphanumeric runs with a single hyphen
	// and trim leading or trailing hyphens
	base := rgxNonAlphaNumeric.ReplaceAllString(res, "-")
	base = rgxLeadingOrTrailingHyphens.ReplaceAllString(base, "")
	if base == "" {
		return "", errors.New("base slug is empty")
	}
	if suffixBytes == noRandomChars {
		return base, nil
	}

	// Generate cryptographically random suffix
	buf := make([]byte, suffixBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base + "-" + hex.EncodeToString(buf), nil
}
