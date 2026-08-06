package store

import (
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/ulid"
)

const (
	// maxSlugAttempts is the number of times to attempt to generate a unique slug.
	maxSlugAttempts = 3

	selectSlugSQL = " SELECT slug FROM %s WHERE id=:id"
	slugExistsSQL = " SELECT EXISTS(SELECT 1 FROM %s WHERE slug=:slug)"
)

// Retruns a unique slug for the specified table, using an existing slug when
// appropriate, the supplied slug when valid and available, or a slug generated
// from the name when necessary.
//
// NOTE: this method will panic if table is not supplied (a dev error)
func (tx *Txn) uniqueSlug(name, slug, table string, id ulid.ULID) (_ string, err error) {
	if table == "" {
		panic(fmt.Errorf("developer error: table name is required for unique slug validation"))
	}

	// Try to retrieve the existing slug if we have an id.
	existing := ""
	if !id.IsZero() {
		if err = tx.QueryRow(fmt.Sprintf(selectSlugSQL, table), sql.Named("id", id)).Scan(&existing); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				// If we didn't find a row, then this ID is for a new row, so
				// there is no existing slug and we need to try and create one,
				// otherwise we can't reliably check for unique slugs for this
				// id for some reason and we'll safely return an error.
				return "", err
			}
		}
	}

	// Validate the inputs and generate a slug.
	if slug == "" && name == "" {
		// If we had an existing slug but the arguments are empty, then return
		// the existing slug.
		if existing != "" {
			return existing, nil
		}
		// If we don't have any of these, we can't do anything.
		return "", errors.ErrEmptySlug
	} else if slug == "" {
		// If we don't have a slug, generate one from the name; this also
		// validates the slug at the same time so we don't need to call it.
		slug = slugify.Slugify(name)
	} else {
		// Validate the input slug argument.
		if err = slugify.Validate(slug); err != nil {
			// The input slug is invalid, so regenerate it from the name.
			slug = slugify.Slugify(name)
		}
	}

	// If the slug matches the existing slug, return it.
	if slug == existing {
		return slug, nil
	}

	// Save the original slug so we're only appending one random suffix, not multiple
	// if we have to retry the slug exists query loop because we're super unlucky.
	original := slug

	// Try to find a unique slug.
	for range maxSlugAttempts {
		var taken bool
		if taken, err = slugTaken(tx, table, slug); err != nil {
			return "", err
		} else if !taken {
			// We can use this slug.
			return slug, nil
		}

		// This slug is already taken, append a suffix to make it unique.
		slug = slugify.AppendAlphaSuffix(original)
	}

	// If we've exhausted all attempts, return an error.
	return "", errors.ErrSlugConstraint
}

// Returns true if the slug already exists in the database or is a reserved
// slug, false otherwise.
//
// NOTE: this method will panic if table is not supplied (a dev error)
func slugTaken(tx *Txn, table, slug string) (taken bool, err error) {
	if table == "" {
		panic(fmt.Errorf("developer error: table name is required for unique slug validation"))
	}

	if slugify.IsReserved(slug) {
		return true, nil
	}

	if err = tx.QueryRow(fmt.Sprintf(slugExistsSQL, table), sql.Named("slug", slug)).Scan(&taken); err != nil {
		return true, err
	}
	return taken, nil
}
