package store

import (
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/x/randstr"
)

// uniqueSlug ensures that the slug is unique in the table. If the slug is not
// set, it derives one from the name. Adds a random suffix to the slug if it is
// already taken or reserved.
func (tx *Txn) uniqueSlug(name, slug, table string) (string, error) {
	if slug != "" {
		if err := slugify.Validate(slug); err != nil {
			return "", err
		}
		return slug, nil
	}
	if name == "" {
		return "", errors.ErrEmptySlug
	}

	slug = slugify.Slugify(name)
	taken, err := tx.slugUnavailable(table, slug)
	if err != nil {
		return "", err
	}
	if !taken {
		return slug, nil
	}

	for range 3 {
		slug = slugify.SlugifyMod(name, func(n string) string {
			return n + " " + randstr.AlphaLower(4)
		})
		taken, err = tx.slugUnavailable(table, slug)
		if err != nil {
			return "", err
		}
		if !taken {
			return slug, nil
		}
	}

	return "", errors.ErrSlugConstraint
}

func (tx *Txn) slugUnavailable(table, slug string) (bool, error) {
	if slugify.IsReserved(slug) {
		return true, nil
	}
	var taken bool
	query := fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM %s WHERE slug = :slug)", table)
	if err := tx.QueryRow(query, sql.Named("slug", slug)).Scan(&taken); err != nil {
		return false, err
	}
	return taken, nil
}
