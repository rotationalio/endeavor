package api

import (
	"database/sql"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Environment API types and conversions for storev2 environments.

//=============================================================================
// Environment Types
//=============================================================================

// Environment is the API representation of a storev2 environment.
type Environment struct {
	ID          ulid.ULID `json:"id,omitzero"`
	Provider    *Provider `json:"provider,omitempty,omitzero"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description,omitzero"`
	Version     string    `json:"version,omitzero"`
	Region      int16     `json:"region,omitzero"`
	Created     time.Time `json:"created,omitzero"`
	Modified    time.Time `json:"modified,omitzero"`
}

// EnvironmentList is the paginated list response for environments.
type EnvironmentList struct {
	Page         *paging.Page   `json:"page"`
	Environments []*Environment `json:"environments"`
}

// EnvironmentListQuery binds list query parameters for environments.
type EnvironmentListQuery struct {
	paging.PageQuery
	ProviderID string `url:"provider_id" form:"provider_id"`
}

//=============================================================================
// Environment Constructors
//=============================================================================

// NewEnvironment converts a storev2 environment into an API environment.
func NewEnvironment(e *models.Environment) *Environment {
	if e == nil {
		return nil
	}

	return &Environment{
		ID:          e.ID,
		Provider:    NewProvider(e.Provider),
		Name:        e.Name,
		Slug:        e.Slug,
		Description: e.Description.String,
		Version:     e.Version.String,
		Region:      e.Region.Int16,
		Created:     e.Created.Time(),
		Modified:    e.Modified.Time(),
	}
}

// NewEnvironmentList builds a paginated environment list response.
func NewEnvironmentList(environments []*models.Environment, query *paging.PageQuery) *EnvironmentList {
	out := &EnvironmentList{
		Page:         paging.NewPage(query),
		Environments: make([]*Environment, 0, len(environments)),
	}

	for _, e := range environments {
		if e == nil {
			continue
		}
		out.Environments = append(out.Environments, NewEnvironment(e))
	}
	return out
}

//=============================================================================
// Environment Conversions
//=============================================================================

// Normalize trims user-controlled string fields before validation or conversion.
func (e *Environment) Normalize() {
	if e == nil {
		return
	}

	e.Name = strings.TrimSpace(e.Name)
	e.Slug = strings.TrimSpace(e.Slug)
	e.Description = strings.TrimSpace(e.Description)
}

// Model converts the API environment into a store environment.
func (e *Environment) Model() (*models.Environment, error) {
	if e == nil {
		return nil, nil
	}

	e.Normalize()

	out := &models.Environment{
		BaseModel:   tidal.BaseModel{ID: e.ID, Created: fields.Time(e.Created), Modified: fields.Time(e.Modified)},
		Name:        e.Name,
		Slug:        e.Slug,
		Description: sql.NullString{String: e.Description, Valid: e.Description != ""},
		Version:     sql.NullString{String: e.Version, Valid: e.Version != ""},
		Region:      sql.NullInt16{Int16: e.Region, Valid: e.Region != 0},
	}

	if e.Provider != nil {
		out.ProviderID = e.Provider.ID
	}

	return out, nil
}

//=============================================================================
// Environment Validation
//=============================================================================

// Validate checks environment payload constraints for create or update requests.
func (e *Environment) Validate(create bool) (err error) {
	e.Normalize()

	if create && !e.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if !e.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !e.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}
	if e.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if e.Slug == "" {
		err = errors.ValidationError(err, errors.MissingField("slug"))
	}

	if e.Provider == nil {
		err = errors.ValidationError(err, errors.MissingField("provider"))
	}

	if e.Provider != nil && e.Provider.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("provider.id"))
	}

	return err
}

//=============================================================================
// Environment Methods
//=============================================================================

// IsZero returns true if the environment is zero-valued.
func (e *Environment) IsZero() bool {
	return e == nil || (e.ID.IsZero() && e.Provider == nil && e.Name == "" && e.Slug == "" && e.Description == "" && e.Version == "" && e.Region == 0 && e.Created.IsZero() && e.Modified.IsZero())
}
