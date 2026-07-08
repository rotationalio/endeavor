package models

import (
	"bytes"
	"database/sql"
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/tidal"
)

// TODO: this is a placeholder for the actual model governance policy model.
// TODO: implement the model governance policy type enumeration.
type ModelGovernancePolicy struct {
	tidal.BaseModel
	Name        string
	Description string
	PolicyType  string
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
