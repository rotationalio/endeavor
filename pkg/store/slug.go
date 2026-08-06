package store

import (
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/randstr"
)

const (
	maxSlugAttempts = 3
	slugExistsSQL   = " SELECT EXISTS(SELECT 1 FROM %s WHERE slug=:slug AND id<>:id)"
)

// uniqueSlug ensures that the slug is unique in the table. If the slug is not
// set, it derives one from the name. Adds a random suffix to the slug if it is
// already taken or reserved. If the slug is set for the specified ID, it will not
// return an error and return the original slug (for updates).
func (tx *Txn) uniqueSlug(name, slug, table string, id ulid.ULID) (_ string, err error) {
	// Validate the input and create the slug if needed.
	if slug == "" && name == "" {
		return "", errors.ErrEmptySlug
	} else if slug == "" {
		slug = slugify.Slugify(name)
	}

	// Validate the slug.
	if err = slugify.Validate(slug); err != nil {
		return "", err
	}

	// Create the query function inline to fix the query with the table name
	slugExists := slugExistsQuery(table, id)

	// Save the original slug so we're only appending one random suffix, not multiple
	// if we have to retry the slug exists query loop because we're super unlucky.
	original := slug

	// Try to find a unique slug.
	for i := 0; i < maxSlugAttempts; i++ {
		var taken bool
		if taken, err = slugExists(tx, slug); err != nil {
			return "", err
		} else if !taken {
			return slug, nil
		}

		// This slug is already taken, generate a new slug
		slug = original + "-" + randstr.AlphaLower(4)
	}

	// If we've exhausted all attempts, return an error.
	return "", errors.ErrSlugConstraint
}

// Returns a closure for checking if a slug is already taken for the specified table.
// The closure scopes the query to the given table and ID parameter.
func slugExistsQuery(table string, id ulid.ULID) func(tx *Txn, slug string) (exists bool, err error) {
	if table == "" {
		panic(fmt.Errorf("developer error: table name is required for unique slug validation"))
	}

	idParam := sql.Named("id", id)
	query := fmt.Sprintf(slugExistsSQL, table)

	return func(tx *Txn, slug string) (exists bool, err error) {
		if slugify.IsReserved(slug) {
			return true, nil
		}

		if err = tx.QueryRow(query, sql.Named("slug", slug), idParam).Scan(&exists); err != nil {
			return false, err
		}
		return exists, nil
	}
}
