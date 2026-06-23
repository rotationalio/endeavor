package mock

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

//===========================================================================
// CofferKeyStore
//===========================================================================

const (
	ListCofferKeys       = "ListCofferKeys"
	CreateCofferKey      = "CreateCofferKey"
	RetrieveCofferKey    = "RetrieveCofferKey"
	UpdateCofferKey      = "UpdateCofferKey"
	MarkCofferKeyRetired = "MarkCofferKeyRetired"
	LockCofferTables     = "LockCofferTables"
)

func (s *Store) ListCofferKeys(f filter.ListFilter) (tidal.Cursor[*models.CofferKey], error) {
	if s.OnListCofferKeys != nil {
		s.calls[ListCofferKeys]++
		return s.OnListCofferKeys(f)
	}
	panic(errors.Fmt("%s callback is not mocked", ListCofferKeys))
}

func (s *Store) CreateCofferKey(row *models.CofferKey) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateCofferKey != nil {
		s.calls[CreateCofferKey]++
		return s.OnCreateCofferKey(row)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateCofferKey))
}

func (s *Store) RetrieveCofferKey(keyID []byte) (*models.CofferKey, error) {
	if s.OnRetrieveCofferKey != nil {
		s.calls[RetrieveCofferKey]++
		return s.OnRetrieveCofferKey(keyID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveCofferKey))
}

func (s *Store) UpdateCofferKey(row *models.CofferKey) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateCofferKey != nil {
		s.calls[UpdateCofferKey]++
		return s.OnUpdateCofferKey(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateCofferKey))
}

func (s *Store) MarkCofferKeyRetired(keyID []byte, retiredAt time.Time) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnMarkCofferKeyRetired != nil {
		s.calls[MarkCofferKeyRetired]++
		return s.OnMarkCofferKeyRetired(keyID, retiredAt)
	}
	panic(errors.Fmt("%s callback is not mocked", MarkCofferKeyRetired))
}

func (s *Store) LockCofferTables() error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnLockCofferTables != nil {
		s.calls[LockCofferTables]++
		return s.OnLockCofferTables()
	}
	panic(errors.Fmt("%s callback is not mocked", LockCofferTables))
}
