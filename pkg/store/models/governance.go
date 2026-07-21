package models

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"slices"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// TODO: this is a placeholder for the actual model governance policy model.
type ModelGovernancePolicy struct {
	tidal.BaseModel
	Name        string
	Description string
	PolicyType  enum.PolicyType
	ProviderID  ulid.NullULID
	Constraints json.RawMessage
}

var (
	_ tidal.Model     = (*ModelGovernancePolicy)(nil)
	_ tidal.Preparer  = (*ModelGovernancePolicy)(nil)
	_ tidal.Validator = (*ModelGovernancePolicy)(nil)
)

//===========================================================================
// Model Governance Policy Model Methods
//===========================================================================

var modelGovernancePolicyFields = [7]string{
	"id",
	"name",
	"description",
	"policy_type",
	"constraints",
	"created",
	"modified",
}

var modelGovernancePolicySummaryFields = [3]string{
	"id",
	"name",
	"policy_type",
}

func (m *ModelGovernancePolicy) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return scanner.Scan(
			&m.ID,
			&m.Name,
			&m.PolicyType,
		)
	default:
		return scanner.Scan(
			&m.ID,
			&m.Name,
			&m.Description,
			&m.PolicyType,
			&m.Constraints,
			&m.Created,
			&m.Modified,
		)
	}
}

func (m *ModelGovernancePolicy) Fields(op tidal.Operation) []string {
	switch op {
	case tidal.List:
		return modelGovernancePolicySummaryFields[:]
	default:
		return modelGovernancePolicyFields[:]
	}
}

func (m *ModelGovernancePolicy) Params(op tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "id", Value: m.ID},
		{Name: "name", Value: m.Name},
		{Name: "description", Value: m.Description},
		{Name: "policy_type", Value: m.PolicyType},
		{Name: "constraints", Value: m.Constraints},
		{Name: "created", Value: m.Created},
		{Name: "modified", Value: m.Modified},
	}
}

func (m *ModelGovernancePolicy) Equal(other *ModelGovernancePolicy) bool {
	if m == nil || other == nil {
		return m == other
	}
	return m.BaseModel.Equal(other.BaseModel) &&
		m.Name == other.Name &&
		m.Description == other.Description &&
		m.PolicyType == other.PolicyType &&
		bytes.Equal(m.Constraints, other.Constraints)
}

//============================================================================
// Resource
//============================================================================

func (m *ModelGovernancePolicy) Resource() resource.Resource {
	return resource.ModelGovernancePolicy
}

//============================================================================
// Policy Governance
//============================================================================

type GovernancePolicy interface {
	PolicyType() enum.PolicyType
	IsRestricted(model *Model) bool
}

//=============================================================================
// License Policy
//=============================================================================

type LicensePolicy struct {
	constraints *LicensePolicyConstraints
}

// License constraints serialized to JSON.
type LicensePolicyConstraints struct {
	Includes []string `json:"includes"`
	Excludes []string `json:"excludes"`
}

func NewLicensePolicy(policy *ModelGovernancePolicy) (*LicensePolicy, error) {
	constraints := &LicensePolicyConstraints{}
	if err := json.Unmarshal(policy.Constraints, constraints); err != nil {
		return nil, err
	}
	return &LicensePolicy{constraints: constraints}, nil
}

func (p *LicensePolicy) PolicyType() enum.PolicyType {
	return enum.PolicyTypeLicense
}

func (p *LicensePolicy) IsRestricted(model *Model) bool {
	if len(p.constraints.Includes) > 0 && !slices.Contains(p.constraints.Includes, model.License.Name) {
		return true
	}

	if slices.Contains(p.constraints.Excludes, model.License.Name) {
		return true
	}

	return false
}

//=============================================================================
// Model Policy
//=============================================================================

type ModelPolicy struct {
	constraints *ModelPolicyConstraints
}

type ModelPolicyConstraints struct {
	Parameters          *utils.Int32Constraint `json:"parameters,omitempty"`
	ContextSize         *utils.Int32Constraint `json:"context_size,omitempty"`
	TokenCostPerMillion *utils.FloatConstraint `json:"token_cost_per_million,omitempty"`
}

func NewModelPolicy(policy *ModelGovernancePolicy) (*ModelPolicy, error) {
	constraints := &ModelPolicyConstraints{}
	if err := json.Unmarshal(policy.Constraints, constraints); err != nil {
		return nil, err
	}
	return &ModelPolicy{constraints: constraints}, nil
}

func (p *ModelPolicy) PolicyType() enum.PolicyType {
	return enum.PolicyTypeModel
}

func (p *ModelPolicy) IsRestricted(model *Model) bool {
	// TODO: Determine parameter size from model info

	// TODO: What if context size is not available?
	if p.constraints.ContextSize != nil && model.ContextSize.Valid && p.constraints.ContextSize.IsRestricted(model.ContextSize.Int32) {
		return true
	}

	if p.constraints.TokenCostPerMillion != nil && p.constraints.TokenCostPerMillion.IsRestricted(model.InputCost.Float64) {
		return true
	}
	return false
}
