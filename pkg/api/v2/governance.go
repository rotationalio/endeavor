package api

// Model governance policy API types and conversions.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Governance Policy Types
//=============================================================================

// ModelGovernancePolicy is the API representation of a governance policy.
type ModelGovernancePolicy struct {
	DTO
	Name        string          `json:"name"`
	Description string          `json:"description,omitzero"`
	PolicyType  enum.PolicyType `json:"policy_type"`
	ProviderID  ulid.ULID       `json:"provider_id,omitzero"`
	Constraints NestedJSON      `json:"constraints,omitempty"`
	Active      *bool           `json:"active,omitempty"`
}

// ModelGovernancePolicyList is the paginated list response for governance policies.
type ModelGovernancePolicyList struct {
	Page       *paging.Page             `json:"page"`
	Policies   []*ModelGovernancePolicy `json:"policies"`
	ProviderID ulid.ULID                `json:"provider_id,omitzero"`
}

// ModelGovernancePolicyListQuery binds list query parameters for governance
// policies. If OnlyGlobal is true then ProviderID is ignored.
type ModelGovernancePolicyListQuery struct {
	paging.PageQuery
	ProviderID ulid.ULID `json:"provider_id,omitzero" form:"provider_id"`
	OnlyGlobal bool      `json:"only_global,omitzero" form:"only_global"`
	Active     *bool     `json:"active,omitzero" form:"active"`
}

// ModelGovernancePolicyPatch is the PATCH request body. All fields are optional.
type ModelGovernancePolicyPatch struct {
	Name        *string          `json:"name,omitempty"`
	Description *string          `json:"description,omitempty"`
	PolicyType  *enum.PolicyType `json:"policy_type,omitempty"`
	ProviderID  *ulid.NullULID   `json:"provider_id,omitempty"`
	Constraints NestedJSON       `json:"constraints,omitempty"`
	Active      *bool            `json:"active,omitempty"`
}

//=============================================================================
// Policy Type Select (HTMX)
//=============================================================================

// PolicyTypeSelect is a select option for a governance policy type.
type PolicyTypeSelect struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

// PolicyTypeSelectList is the response for available policy-type select options.
type PolicyTypeSelectList struct {
	Types      []*PolicyTypeSelect `json:"types"`
	ProviderID ulid.ULID           `json:"provider_id,omitzero"`
}

// AvailablePolicyTypes are the policy types available for selection.
var AvailablePolicyTypes = []enum.PolicyType{
	enum.PolicyTypeLicense,
	enum.PolicyTypeModel,
}

// PolicyFormOptions is stand-in template data for a policy type form partial.
type PolicyFormOptions struct {
	PolicyType  enum.PolicyType
	Name        string
	Description string
	License     *PolicyFormLicenseConstraints
	Model       *PolicyFormModelConstraints
}

// PolicyFormLicenseConstraints mirrors governance.LicensePolicyConstraints.
type PolicyFormLicenseConstraints struct {
	Includes []string `json:"includes"`
	Excludes []string `json:"excludes"`
}

// PolicyFormModelConstraints mirrors governance.ModelPolicyConstraints.
type PolicyFormModelConstraints struct {
	Parameters          *utils.Int32Constraint `json:"parameters,omitempty"`
	ContextSize         *utils.Int32Constraint `json:"context_size,omitempty"`
	TokenCostPerMillion *utils.FloatConstraint `json:"token_cost_per_million,omitempty"`
}

//=============================================================================
// Constructors
//=============================================================================

// NewModelGovernancePolicy converts a store policy into an API policy.
func NewModelGovernancePolicy(p *models.ModelGovernancePolicy) *ModelGovernancePolicy {
	if p == nil {
		return nil
	}

	active := p.Active
	return &ModelGovernancePolicy{
		DTO:         DTO{ID: p.ID, Created: p.Created.Time(), Modified: p.Modified.Time()},
		Name:        p.Name,
		Description: p.Description,
		PolicyType:  p.PolicyType,
		ProviderID:  ulidValue(p.ProviderID),
		Constraints: NestedJSON(p.Constraints),
		Active:      &active,
	}
}

// URL returns the URL for a model governance policy.
func (p *ModelGovernancePolicy) URL() string {
	if p == nil || p.ID.IsZero() {
		return "#undef"
	}
	return fmt.Sprintf("/v2/models/governance/%s", p.ID)
}

// NewModelGovernancePolicyList builds a paginated governance policy list response.
func NewModelGovernancePolicyList(policies []*models.ModelGovernancePolicy, query *paging.PageQuery) *ModelGovernancePolicyList {
	out := &ModelGovernancePolicyList{
		Page:     paging.NewPage(query),
		Policies: make([]*ModelGovernancePolicy, 0, len(policies)),
	}

	for _, p := range policies {
		if p == nil {
			continue
		}
		out.Policies = append(out.Policies, NewModelGovernancePolicy(p))
	}

	return out
}

// NewPolicyTypeSelectList returns policy-type select options.
func NewPolicyTypeSelectList() *PolicyTypeSelectList {
	out := &PolicyTypeSelectList{Types: make([]*PolicyTypeSelect, 0, len(AvailablePolicyTypes))}
	for _, policyType := range AvailablePolicyTypes {
		out.Types = append(out.Types, &PolicyTypeSelect{
			Value: policyType.String(),
			Name:  policyType.DisplayName(),
		})
	}
	return out
}

// NewPolicyFormOptions returns empty form data for a policy type.
//
// NOTE: Be sure to add new [enum.PolicyType]s here when adding a new policy type.
func NewPolicyFormOptions(policyType enum.PolicyType) *PolicyFormOptions {
	switch policyType {
	case enum.PolicyTypeLicense:
		return &PolicyFormOptions{
			PolicyType:  policyType,
			Name:        "License Policy",
			Description: "Restrict models by license includes and excludes.",
			License:     &PolicyFormLicenseConstraints{},
		}
	case enum.PolicyTypeModel:
		return &PolicyFormOptions{
			PolicyType:  policyType,
			Name:        "Model Policy",
			Description: "Restrict models by size, context, and cost constraints.",
			Model: &PolicyFormModelConstraints{
				Parameters:          &utils.Int32Constraint{},
				ContextSize:         &utils.Int32Constraint{},
				TokenCostPerMillion: &utils.FloatConstraint{},
			},
		}
	default:
		return nil
	}
}

//=============================================================================
// List Query
//=============================================================================

// Filter builds the store filter for governance policy list queries.
func (q *ModelGovernancePolicyListQuery) Filter(defaultOrder ...string) *filter.Filter {
	f := q.PageQuery.Filter(defaultOrder...)

	// Only one of these provider_id filters is allowed
	if q.OnlyGlobal {
		f = f.And("provider_id", filter.Is, filter.Null)
	} else if !q.ProviderID.IsZero() {
		f = f.And("provider_id", filter.Eq, q.ProviderID)
	}

	if q.Active != nil {
		if *q.Active {
			f = f.And("active", filter.Is, filter.True)
		} else {
			f = f.And("active", filter.Is, filter.False)
		}
	}

	return f
}

//=============================================================================
// Conversions
//=============================================================================

// Normalize trims user-controlled string fields before validation or conversion.
func (p *ModelGovernancePolicy) Normalize() {
	if p == nil {
		return
	}

	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
}

// Model converts the API policy into a store policy for create requests.
func (p *ModelGovernancePolicy) Model() (*models.ModelGovernancePolicy, error) {
	if p == nil {
		return nil, nil
	}

	p.Normalize()

	active := true
	if p.Active != nil {
		active = *p.Active
	}

	out := &models.ModelGovernancePolicy{
		BaseModel:   tidal.BaseModel{ID: p.ID, Created: fields.Time(p.Created), Modified: fields.Time(p.Modified)},
		Name:        p.Name,
		Description: p.Description,
		PolicyType:  p.PolicyType,
		ProviderID:  nullULID(p.ProviderID),
		Constraints: json.RawMessage(p.Constraints),
		Active:      active,
	}

	return out, nil
}

// Patch merges optional fields from the PATCH body onto the current store policy.
func (p *ModelGovernancePolicyPatch) Patch(policy *models.ModelGovernancePolicy) {
	if p == nil || policy == nil {
		return
	}

	if p.Name != nil {
		policy.Name = strings.TrimSpace(*p.Name)
	}
	if p.Description != nil {
		policy.Description = strings.TrimSpace(*p.Description)
	}
	if p.PolicyType != nil {
		policy.PolicyType = *p.PolicyType
	}
	if p.ProviderID != nil {
		policy.ProviderID = *p.ProviderID
	}
	if !p.Constraints.IsZero() {
		policy.Constraints = json.RawMessage(p.Constraints)
	}
	if p.Active != nil {
		policy.Active = *p.Active
	}
}

// Validate checks only the fields present in the PATCH body.
func (p *ModelGovernancePolicyPatch) Validate() (err error) {
	if p == nil {
		return nil
	}

	if p.Name != nil {
		if strings.TrimSpace(*p.Name) == "" {
			err = errors.ValidationError(err, errors.MissingField("name"))
		}
	}
	if p.PolicyType != nil && *p.PolicyType == enum.PolicyTypeUnknown {
		err = errors.ValidationError(err, errors.IncorrectField("policy_type", "must be a known policy type"))
	}
	if !p.Constraints.IsZero() && !json.Valid(p.Constraints) {
		err = errors.ValidationError(err, errors.IncorrectField("constraints", "must be valid JSON"))
	}

	return err
}

// Validate checks policy payload constraints for create requests.
func (p *ModelGovernancePolicy) Validate(method string) (err error) {
	p.Normalize()
	err = p.DTO.Validate(method)

	if p.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if p.PolicyType == enum.PolicyTypeUnknown {
		err = errors.ValidationError(err, errors.MissingField("policy_type"))
	}
	if p.Constraints.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("constraints"))
	} else if !json.Valid(p.Constraints) {
		err = errors.ValidationError(err, errors.IncorrectField("constraints", "must be valid JSON"))
	}

	return err
}

// ValidateCreate is an alias for create validation using POST semantics.
func (p *ModelGovernancePolicy) ValidateCreate() error {
	return p.Validate(http.MethodPost)
}
