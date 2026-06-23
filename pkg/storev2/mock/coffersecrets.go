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
// CofferSecretStore
//===========================================================================

const (
	ListCofferSecrets          = "ListCofferSecrets"
	CreateCofferSecret         = "CreateCofferSecret"
	RetrieveCofferSecret       = "RetrieveCofferSecret"
	UpdateCofferSecret         = "UpdateCofferSecret"
	DeleteCofferSecret         = "DeleteCofferSecret"
	CountCofferSecrets         = "CountCofferSecrets"
	CompareAndSwapCofferSecret = "CompareAndSwapCofferSecret"
)

func (s *Store) ListCofferSecrets(f filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error) {
	if s.OnListCofferSecrets != nil {
		s.calls[ListCofferSecrets]++
		return s.OnListCofferSecrets(f)
	}
	panic(errors.Fmt("%s callback is not mocked", ListCofferSecrets))
}

func (s *Store) CreateCofferSecret(row *models.CofferSecret) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateCofferSecret != nil {
		s.calls[CreateCofferSecret]++
		return s.OnCreateCofferSecret(row)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateCofferSecret))
}

func (s *Store) RetrieveCofferSecret(namespace string, id ulid.ULID) (*models.CofferSecret, error) {
	if s.OnRetrieveCofferSecret != nil {
		s.calls[RetrieveCofferSecret]++
		return s.OnRetrieveCofferSecret(namespace, id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveCofferSecret))
}

func (s *Store) UpdateCofferSecret(row *models.CofferSecret) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateCofferSecret != nil {
		s.calls[UpdateCofferSecret]++
		return s.OnUpdateCofferSecret(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateCofferSecret))
}

func (s *Store) DeleteCofferSecret(namespace string, id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteCofferSecret != nil {
		s.calls[DeleteCofferSecret]++
		return s.OnDeleteCofferSecret(namespace, id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteCofferSecret))
}

func (s *Store) CountCofferSecrets(f filter.ListFilter) (int64, error) {
	if s.OnCountCofferSecrets != nil {
		s.calls[CountCofferSecrets]++
		return s.OnCountCofferSecrets(f)
	}
	panic(errors.Fmt("%s callback is not mocked", CountCofferSecrets))
}

func (s *Store) CompareAndSwapCofferSecret(namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnCompareAndSwapCofferSecret != nil {
		s.calls[CompareAndSwapCofferSecret]++
		return s.OnCompareAndSwapCofferSecret(namespace, id, oldCipher, newCipher, newKeyID)
	}
	panic(errors.Fmt("%s callback is not mocked", CompareAndSwapCofferSecret))
}
