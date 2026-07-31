package models

import (
	"bytes"
	"database/sql"
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

type ModelGovernancePolicy struct {
	tidal.BaseModel
	Name        string
	Description string
	PolicyType  enum.PolicyType
	ProviderID  ulid.NullULID
	Constraints json.RawMessage
	Active      bool
}

var (
	_ tidal.Model     = (*ModelGovernancePolicy)(nil)
	_ tidal.Preparer  = (*ModelGovernancePolicy)(nil)
	_ tidal.Validator = (*ModelGovernancePolicy)(nil)
)

//===========================================================================
// Model Governance Policy Model Methods
//===========================================================================

var modelGovernancePolicyFields = [9]string{
	"id",
	"provider_id",
	"name",
	"description",
	"policy_type",
	"constraints",
	"active",
	"created",
	"modified",
}

var modelGovernancePolicySummaryFields = [5]string{
	"id",
	"name",
	"description",
	"policy_type",
	"active",
}

func (m *ModelGovernancePolicy) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return scanner.Scan(
			&m.ID,
			&m.Name,
			&m.Description,
			&m.PolicyType,
			&m.Active,
		)
	default:
		return scanner.Scan(
			&m.ID,
			&m.ProviderID,
			&m.Name,
			&m.Description,
			&m.PolicyType,
			&m.Constraints,
			&m.Active,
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
		{Name: "provider_id", Value: m.ProviderID},
		{Name: "name", Value: m.Name},
		{Name: "description", Value: m.Description},
		{Name: "policy_type", Value: m.PolicyType},
		{Name: "constraints", Value: m.Constraints},
		{Name: "active", Value: m.Active},
		{Name: "created", Value: m.Created},
		{Name: "modified", Value: m.Modified},
	}
}

func (m *ModelGovernancePolicy) Equal(other *ModelGovernancePolicy) bool {
	if m == nil || other == nil {
		return m == other
	}
	return m.BaseModel.Equal(other.BaseModel) &&
		CompareNullULID(m.ProviderID, other.ProviderID) == 0 &&
		m.Name == other.Name &&
		m.Description == other.Description &&
		m.PolicyType == other.PolicyType &&
		bytes.Equal(m.Constraints, other.Constraints) &&
		m.Active == other.Active
}

//============================================================================
// Resource
//============================================================================

func (m *ModelGovernancePolicy) Resource() resource.Resource {
	return resource.ModelGovernancePolicy
}
