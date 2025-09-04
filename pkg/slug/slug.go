package slug

import "strings"

// Generate a URL-friendly slug from a string. This does not guarantee that the slug is
// unique; just that it can be used in a URL.
func Make(base string) string {
	// Convert to lowercase
	slug := strings.ToLower(base)

	// Replace spaces and underscores with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")

	// Remove all non-alphanumeric and non-hyphen characters
	var cleaned strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			cleaned.WriteRune(r)
		}
	}

	// Remove leading and trailing hyphens
	return strings.Trim(cleaned.String(), "-")
}

// Validate that a string is a valid slug.
func Validate(s string) error {
	if s == "" {
		return ErrEmptySlug
	}

	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-') {
			return ErrInvalidSlug
		}
	}

	return nil
}
