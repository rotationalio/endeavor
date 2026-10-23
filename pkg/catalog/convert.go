package catalog

import (
	"database/sql"
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider/catalog"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//===============================================
// License cache
//===============================================

// licenseCache resolves catalog license names to store license IDs within a sync transaction.
type licenseCache struct {
	bySlug map[string]ulid.ULID
}

func newLicenseCache() *licenseCache {
	return &licenseCache{bySlug: make(map[string]ulid.ULID)}
}

func (c *licenseCache) resolve(name string) (ulid.ULID, bool) {
	slug := slugify.Slugify(name)
	if slug == "" {
		return ulid.ULID{}, false
	}
	id, ok := c.bySlug[slug]
	return id, ok
}

func (c *licenseCache) remember(slug string, id ulid.ULID) {
	if slug != "" && !id.IsZero() {
		c.bySlug[slug] = id
	}
}

//===============================================
// Catalog → store mapping
//===============================================

// FromCatalog maps a horizon catalog model to a new store model for the given provider.
func FromCatalog(src catalog.Model, provider *models.Provider, licenses *licenseCache, policies []*models.ModelGovernancePolicy) (out *models.Model, err error) {
	if provider == nil {
		return nil, errors.ErrProviderRequired
	}

	out = &models.Model{
		ProviderID: ulid.NullULID{ULID: provider.ID, Valid: true},
		Name:       src.Name,
		Slug:       catalogSlug(src),
	}

	if err = applyCatalogFields(out, src, provider, licenses, policies); err != nil {
		return nil, err
	}

	return out, nil
}

// MergeFromCatalog copies catalog-synced fields onto an existing store model.
func MergeFromCatalog(dst *models.Model, src catalog.Model, provider *models.Provider, licenses *licenseCache, policies []*models.ModelGovernancePolicy) {
	if dst == nil {
		return
	}
	applyCatalogFields(dst, src, provider, licenses, policies)
}

// applyCatalogFields copies catalog-synced fields onto dst without touching store-owned fields
// such as credentials, usage, or primary keys.
func applyCatalogFields(dst *models.Model, src catalog.Model, p *models.Provider, licenses *licenseCache, policies []*models.ModelGovernancePolicy) error {
	dst.Name = src.Name
	if src.Slug != "" {
		dst.Slug = src.Slug
	}
	dst.Description = nullString(src.Description)
	dst.Author = nullString(src.Author)
	if src.Published.IsZero() {
		dst.Published = fields.Timestamp{}
	} else {
		dst.Published = fields.Time(src.Published)
	}

	if licenses != nil && src.License != "" {
		if id, ok := licenses.resolve(src.License); ok {
			dst.LicenseID = ulid.NullULID{ULID: id, Valid: true}
		}
	} else if src.License == "" {
		dst.LicenseID = ulid.NullULID{}
	}

	dst.InputModality = src.InputModality.NullModality()
	dst.OutputModality = src.OutputModality.NullModality()
	dst.Size = nullString(src.Size)

	if src.ContextSize != nil {
		dst.ContextSize = sql.NullInt32{Int32: *src.ContextSize, Valid: true}
	} else {
		dst.ContextSize = sql.NullInt32{}
	}
	if src.InputCost != nil {
		dst.InputCost = sql.NullFloat64{Float64: *src.InputCost, Valid: true}
	} else {
		dst.InputCost = sql.NullFloat64{}
	}
	if src.OutputCost != nil {
		dst.OutputCost = sql.NullFloat64{Float64: *src.OutputCost, Valid: true}
	} else {
		dst.OutputCost = sql.NullFloat64{}
	}
	if src.TPMLimit != nil {
		dst.TPMLimit = sql.NullInt32{Int32: *src.TPMLimit, Valid: true}
	} else {
		dst.TPMLimit = sql.NullInt32{}
	}
	if src.RPMLimit != nil {
		dst.RPMLimit = sql.NullInt32{Int32: *src.RPMLimit, Valid: true}
	} else {
		dst.RPMLimit = sql.NullInt32{}
	}
	if src.IsModerated != nil {
		dst.IsModerated = sql.NullBool{Bool: *src.IsModerated, Valid: true}
	} else {
		dst.IsModerated = sql.NullBool{}
	}

	dst.Links = jsonField(src.Links)
	dst.Architecture = jsonField(src.Architecture)
	dst.Parameters = jsonField(src.Parameters)
	dst.Capabilities = src.Capabilities.NullCapability()
	dst.Pricing = jsonField(src.Pricing)
	dst.Limits = jsonField(src.Limits)
	dst.EnergyUsage = jsonField(src.EnergyUsage)

	if p != nil {
		dst.APIType = p.APIType
	}
	dst.Endpoint = nullString(src.Endpoint)
	dst.AuthType = src.AuthType

	return addPolicyRestrictions(dst, policies)
}

// catalogSlug returns the canonical slug used to reconcile catalog models in the store.
func catalogSlug(src catalog.Model) string {
	if src.Slug != "" {
		return src.Slug
	}
	return slugify.Slugify(src.Name)
}

//===============================================
// Field helpers
//===============================================

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// jsonField marshals catalog JSON metadata, omitting empty typed collections.
func jsonField(v any) fields.NullJSONB {
	if v == nil {
		return fields.NullJSONB{}
	}
	switch t := v.(type) {
	case catalog.Links:
		if len(t) == 0 {
			return fields.NullJSONB{}
		}
	case catalog.Architecture:
		if len(t) == 0 {
			return fields.NullJSONB{}
		}
	case catalog.Pricing:
		if len(t) == 0 {
			return fields.NullJSONB{}
		}
	case catalog.Limits:
		if len(t) == 0 {
			return fields.NullJSONB{}
		}
	case catalog.Parameters:
		if len(t) == 0 {
			return fields.NullJSONB{}
		}
	}
	raw, err := json.Marshal(v)
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return fields.NullJSONB{}
	}
	return fields.NullJSONB{JSONB: fields.JSONB(raw), Valid: true}
}
