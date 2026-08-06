// Package slugify wraps go.rtnl.ai/x/slugify with reserved slug handling for API routes.
package slugify

import (
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/randstr"
	xslug "go.rtnl.ai/x/slugify"
)

// ErrReserved is returned when a slug matches a reserved route segment.
var ErrReserved = errors.New("slug is reserved")

// reserved blocks slugs that collide with static API path segments.
var reserved = map[string]struct{}{
	"default":           {},
	"types":             {},
	"options":           {},
	"card":              {},
	"dashboard":         {},
	"test-connectivity": {},
	"governance":        {},
	"credentials":       {},
	"models":            {},
	"status":            {},
	"edit":              {},
	"delete":            {},
	"download":          {},
	"upload":            {},
	"versions":          {},
}

// IsReserved reports whether slug is blocked for user-facing resource identifiers.
func IsReserved(slug string) bool {
	_, ok := reserved[strings.ToLower(slug)]
	return ok
}

// AppendAlphaSuffix returns s with a random 4-char lowercase suffix for reserved-slug escape.
func AppendAlphaSuffix(s string) string {
	return s + "-" + randstr.AlphaLower(4)
}

// Slugify slugifies name; if the result is reserved, applies AppendAlphaSuffix and re-slugifies.
func Slugify(name string) string {
	return SlugifyMod(name, AppendAlphaSuffix)
}

// SlugifyMod slugifies name; if reserved, slugifies mod(name) instead.
func SlugifyMod(name string, mod func(string) string) string {
	if mod == nil {
		mod = AppendAlphaSuffix
	}

	s := xslug.Slugify(name)
	if s == "" {
		return s
	}
	if !IsReserved(s) {
		return s
	}
	return xslug.Slugify(mod(name))
}

// Validate checks slug format and reserved status.
func Validate(slug string) error {
	if err := xslug.Validate(slug); err != nil {
		return err
	}
	if IsReserved(slug) {
		return ErrReserved
	}
	return nil
}
