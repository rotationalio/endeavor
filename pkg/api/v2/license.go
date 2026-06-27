package api

// License API types and conversions for storev2 licenses.

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// License Types
//=============================================================================

// License is the API representation of a storev2 license.
type License struct {
	ID       ulid.ULID `json:"id,omitzero"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug,omitzero"`
	License  string    `json:"license,omitzero"`
	Category string    `json:"category,omitzero"`
	Created  time.Time `json:"created,omitzero"`
	Modified time.Time `json:"modified,omitzero"`
}

// LicenseList is the paginated list response for licenses.
type LicenseList struct {
	Page     *paging.Page `json:"page"`
	Licenses []*License   `json:"licenses"`
}

// LicenseListQuery binds list query parameters for licenses.
type LicenseListQuery struct {
	paging.PageQuery
}

//=============================================================================
// License Constructors
//=============================================================================

// NewLicense converts a store license into an API license.
func NewLicense(l *models.License) *License {
	if l == nil {
		return nil
	}

	out := &License{
		ID:       l.ID,
		Name:     l.Name,
		Slug:     l.Slug,
		License:  stringValue(l.License),
		Category: l.Category,
		Created:  l.Created.Time(),
		Modified: l.Modified.Time(),
	}

	return out
}

// NewLicenseList builds a paginated license list response.
func NewLicenseList(licenses []*models.License, query *paging.PageQuery) *LicenseList {
	out := &LicenseList{
		Page:     paging.NewPage(query),
		Licenses: make([]*License, 0, len(licenses)),
	}

	for _, l := range licenses {
		if l == nil {
			continue
		}
		out.Licenses = append(out.Licenses, NewLicense(l))
	}

	return out
}

//=============================================================================
// License Conversions
//=============================================================================

// Normalize trims user-controlled string fields before validation or conversion.
func (l *License) Normalize() {
	if l == nil {
		return
	}

	l.Name = strings.TrimSpace(l.Name)
	l.Slug = strings.TrimSpace(l.Slug)
	l.License = strings.TrimSpace(l.License)
	l.Category = strings.TrimSpace(l.Category)
}

// Model converts the API license into a store license.
func (l *License) Model() (*models.License, error) {
	if l == nil {
		return nil, nil
	}

	l.Normalize()

	out := &models.License{
		BaseModel: tidal.BaseModel{ID: l.ID, Created: fields.Time(l.Created), Modified: fields.Time(l.Modified)},
		Name:      l.Name,
		Slug:      l.Slug,
		License:   nullString(l.License),
		Category:  l.Category,
	}

	return out, nil
}

//=============================================================================
// License Validation
//=============================================================================

// Validate checks license payload constraints for create or update requests.
func (l *License) Validate(create bool) (err error) {
	l.Normalize()

	if create && !l.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if !create && l.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}
	if !l.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !l.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}
	if l.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	return err
}
