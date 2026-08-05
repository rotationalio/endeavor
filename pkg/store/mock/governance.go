package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	ListModelGovernancePolicies   = "ListModelGovernancePolicies"
	CreateModelGovernancePolicy   = "CreateModelGovernancePolicy"
	RetrieveModelGovernancePolicy = "RetrieveModelGovernancePolicy"
	UpdateModelGovernancePolicy   = "UpdateModelGovernancePolicy"
	DeleteModelGovernancePolicy   = "DeleteModelGovernancePolicy"
	ListModelRestrictions         = "ListModelRestrictions"
	RestrictModel                 = "RestrictModel"
	DeleteModelRestriction        = "DeleteModelRestriction"
)

func (s *Store) ListModelGovernancePolicies(filter filter.ListFilter) (tidal.Cursor[*models.ModelGovernancePolicy], error) {
	if s.OnListModelGovernancePolicies != nil {
		s.calls[ListModelGovernancePolicies]++
		return s.OnListModelGovernancePolicies(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListModelGovernancePolicies))
}

func (s *Store) CreateModelGovernancePolicy(policy *models.ModelGovernancePolicy) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateModelGovernancePolicy != nil {
		s.calls[CreateModelGovernancePolicy]++
		return s.OnCreateModelGovernancePolicy(policy)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateModelGovernancePolicy))
}

func (s *Store) RetrieveModelGovernancePolicy(id ulid.ULID) (*models.ModelGovernancePolicy, error) {
	if s.OnRetrieveModelGovernancePolicy != nil {
		s.calls[RetrieveModelGovernancePolicy]++
		return s.OnRetrieveModelGovernancePolicy(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveModelGovernancePolicy))
}

func (s *Store) UpdateModelGovernancePolicy(policy *models.ModelGovernancePolicy) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateModelGovernancePolicy != nil {
		s.calls[UpdateModelGovernancePolicy]++
		return s.OnUpdateModelGovernancePolicy(policy)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateModelGovernancePolicy))
}

func (s *Store) DeleteModelGovernancePolicy(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteModelGovernancePolicy != nil {
		s.calls[DeleteModelGovernancePolicy]++
		return s.OnDeleteModelGovernancePolicy(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteModelGovernancePolicy))
}

func (s *Store) ListModelRestrictions(modelID ulid.ULID) (tidal.Cursor[*models.ModelGovernancePolicy], error) {
	if s.OnListModelRestrictions != nil {
		s.calls[ListModelRestrictions]++
		return s.OnListModelRestrictions(modelID)
	}
	panic(errors.Fmt("%s callback is not mocked", ListModelRestrictions))
}

func (s *Store) RestrictModel(modelID, policyID ulid.ULID) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnRestrictModel != nil {
		s.calls[RestrictModel]++
		return s.OnRestrictModel(modelID, policyID)
	}
	panic(errors.Fmt("%s callback is not mocked", RestrictModel))
}

func (s *Store) DeleteModelRestriction(modelID, policyID ulid.ULID) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnDeleteModelRestriction != nil {
		s.calls[DeleteModelRestriction]++
		return s.OnDeleteModelRestriction(modelID, policyID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteModelRestriction))
}
