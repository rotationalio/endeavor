package mock

import (
	"database/sql"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// GrantStore
//===========================================================================

const (
	ListGrants    = "ListGrants"
	CreateGrant   = "CreateGrant"
	RetrieveGrant = "RetrieveGrant"
	UpdateGrant   = "UpdateGrant"
	DeleteGrant   = "DeleteGrant"
	RedeemGrant   = "RedeemGrant"
)

func (s *Store) ListGrants(filter filter.ListFilter) (tidal.Cursor[*models.Grant], error) {
	if s.OnListGrants != nil {
		s.calls[ListGrants]++
		return s.OnListGrants(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListGrants))
}

func (s *Store) CreateGrant(grant *models.Grant) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateGrant != nil {
		s.calls[CreateGrant]++
		return s.OnCreateGrant(grant)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateGrant))
}

func (s *Store) RetrieveGrant(id ulid.ULID) (*models.Grant, error) {
	if s.OnRetrieveGrant != nil {
		s.calls[RetrieveGrant]++
		return s.OnRetrieveGrant(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveGrant))
}

func (s *Store) UpdateGrant(grant *models.Grant) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateGrant != nil {
		s.calls[UpdateGrant]++
		return s.OnUpdateGrant(grant)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateGrant))
}

func (s *Store) DeleteGrant(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteGrant != nil {
		s.calls[DeleteGrant]++
		return s.OnDeleteGrant(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteGrant))
}

func (s *Store) RedeemGrant(rawToken string) (*models.Redemption, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnRedeemGrant != nil {
		s.calls[RedeemGrant]++
		return s.OnRedeemGrant(rawToken)
	}
	panic(errors.Fmt("%s callback is not mocked", RedeemGrant))
}

