package utils

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// Match non-alphanumeric characters
	nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9]+`)
)

// GenerateSlug creates a URL-friendly slug from a string
func GenerateSlug(s string) string {
	// Convert to lowercase
	slug := strings.ToLower(s)

	// Remove accents and special characters
	slug = removeAccents(slug)

	// Replace spaces and non-alphanumeric with hyphens
	slug = nonAlphanumericRegex.ReplaceAllString(slug, "-")

	// Remove leading/trailing hyphens
	slug = strings.Trim(slug, "-")

	// Replace multiple consecutive hyphens with single hyphen
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}

	return slug
}

// removeAccents removes accented characters and converts to basic latin
func removeAccents(s string) string {
	var result strings.Builder
	for _, r := range s {
		if r < unicode.MaxASCII {
			result.WriteRune(r)
		} else {
			// Simple accent removal (could be enhanced with a proper library)
			switch r {
			case 'á', 'à', 'â', 'ä', 'ã', 'å':
				result.WriteRune('a')
			case 'é', 'è', 'ê', 'ë':
				result.WriteRune('e')
			case 'í', 'ì', 'î', 'ï':
				result.WriteRune('i')
			case 'ó', 'ò', 'ô', 'ö', 'õ':
				result.WriteRune('o')
			case 'ú', 'ù', 'û', 'ü':
				result.WriteRune('u')
			case 'ñ':
				result.WriteRune('n')
			default:
				// Skip other special characters
			}
		}
	}
	return result.String()
}

// EnsureUniqueSlug can be used to append numbers to make slug unique
func EnsureUniqueSlug(baseSlug string, existingCheck func(string) bool) string {
	slug := baseSlug
	counter := 1

	for existingCheck(slug) {
		slug = baseSlug + "-" + string(rune('0'+counter))
		counter++
	}

	return slug
}
