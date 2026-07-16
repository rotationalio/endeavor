package api

// License API types and conversions for storev2 licenses.

import (
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

//=============================================================================
// License Types
//=============================================================================

// License is the API representation of a storev2 license.
type License struct {
	DTO
	Name     string `json:"name"`
	Slug     string `json:"slug,omitzero"`
	License  string `json:"license,omitzero"`
	Category string `json:"category,omitzero"`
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
		DTO:      DTO{ID: l.ID, Created: l.Created.Time(), Modified: l.Modified.Time()},
		Name:     l.Name,
		Slug:     l.Slug,
		License:  stringValue(l.License),
		Category: l.Category,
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
