package api

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// Environment API types and conversions for storev2 environments.

//=============================================================================
// Environment Types
//=============================================================================

// Environment is used to manage configuration and versioning for a task's deployment.
type Environment struct {
	DTO
	Provider    *Provider `json:"provider,omitempty,omitzero"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description,omitzero"`
	Version     string    `json:"version,omitzero"`
	Region      int16     `json:"region,omitzero"`
	IsDefault   bool      `json:"is_default"`
}

// EnvironmentPatch is the PATCH request body. All fields are optional.
type EnvironmentPatch struct {
	Provider    *Provider `json:"provider,omitempty"`
	Name        *string   `json:"name,omitempty"`
	Slug        *string   `json:"slug,omitempty"`
	Description *string   `json:"description,omitempty"`
	Version     *string   `json:"version,omitempty"`
	Region      *int16    `json:"region,omitempty"`
	IsDefault   *bool     `json:"is_default,omitempty"`
}

// Merge applies optional fields from the PATCH body onto the current environment.
func (p *EnvironmentPatch) Merge(environment *models.Environment) {
	if p == nil || environment == nil {
		return
	}

	if p.Provider != nil {
		environment.ProviderID = nullULID(p.Provider.ID)
	}
	if p.Name != nil {
		environment.Name = strings.TrimSpace(*p.Name)
	}
	if p.Slug != nil {
		environment.Slug = strings.TrimSpace(*p.Slug)
	}
	if p.Description != nil {
		environment.Description = sql.NullString{String: strings.TrimSpace(*p.Description), Valid: strings.TrimSpace(*p.Description) != ""}
	}
	if p.Version != nil {
		environment.Version = sql.NullString{String: strings.TrimSpace(*p.Version), Valid: strings.TrimSpace(*p.Version) != ""}
	}
	if p.Region != nil {
		environment.Region = sql.NullInt16{Int16: *p.Region, Valid: *p.Region != 0}
	}
	if p.IsDefault != nil {
		environment.IsDefault = *p.IsDefault
	}
}

// Validate checks only fields present in the PATCH body.
func (p *EnvironmentPatch) Validate() (err error) {
	if p == nil {
		return nil
	}
	if p.Provider == nil && p.Name == nil && p.Slug == nil && p.Description == nil &&
		p.Version == nil && p.Region == nil && p.IsDefault == nil {
		return errors.ValidationError(err, errors.MissingField("environment"))
	}
	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if p.Slug != nil && strings.TrimSpace(*p.Slug) == "" {
		err = errors.ValidationError(err, errors.MissingField("slug"))
	}
	if p.Provider != nil && p.Provider.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("provider.id"))
	}
	if p.IsDefault != nil && !*p.IsDefault {
		err = errors.ValidationError(err, errors.IncorrectField("is_default", "must be true when specified"))
	}
	return err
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
		DTO:         DTO{ID: e.ID, Created: e.Created.Time(), Modified: e.Modified.Time()},
		Provider:    NewProvider(e.Provider),
		Name:        e.Name,
		Slug:        e.Slug,
		Description: e.Description.String,
		Version:     e.Version.String,
		Region:      e.Region.Int16,
		IsDefault:   e.IsDefault,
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
		Name:        e.Name,
		Slug:        e.Slug,
		Description: sql.NullString{String: e.Description, Valid: e.Description != ""},
		Version:     sql.NullString{String: e.Version, Valid: e.Version != ""},
		Region:      sql.NullInt16{Int16: e.Region, Valid: e.Region != 0},
		IsDefault:   e.IsDefault,
	}

	if e.Provider != nil {
		out.ProviderID = nullULID(e.Provider.ID)
	}

	return out, nil
}

//=============================================================================
// Environment Validation
//=============================================================================

// Validate checks environment payload constraints for create or update requests.
func (e *Environment) Validate(method string) (err error) {
	e.Normalize()
	err = e.DTO.Validate(method)

	if e.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if e.Slug == "" {
		err = errors.ValidationError(err, errors.MissingField("slug"))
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
	return e == nil || (e.ID.IsZero() && e.Provider == nil && e.Name == "" && e.Slug == "" && e.Description == "" && e.Version == "" && e.Region == 0 && !e.IsDefault && e.Created.IsZero() && e.Modified.IsZero())
}
