package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// ProviderStore
//===========================================================================

const (
	ListProviders        = "ListProviders"
	CreateProvider       = "CreateProvider"
	RetrieveProvider     = "RetrieveProvider"
	UpdateProvider       = "UpdateProvider"
	UpdateProviderStatus = "UpdateProviderStatus"
	DeleteProvider       = "DeleteProvider"
	ProviderExists       = "ProviderExists"
)

func (s *Store) ListProviders(filter filter.ListFilter) (tidal.Cursor[*models.Provider], error) {
	if s.OnListProviders != nil {
		s.calls[ListProviders]++
		return s.OnListProviders(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListProviders))
}

func (s *Store) CreateProvider(provider *models.Provider) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateProvider != nil {
		s.calls[CreateProvider]++
		return s.OnCreateProvider(provider)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateProvider))
}

func (s *Store) RetrieveProvider(id sql.NamedArg) (*models.Provider, error) {
	if s.OnRetrieveProvider != nil {
		s.calls[RetrieveProvider]++
		return s.OnRetrieveProvider(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveProvider))
}

func (s *Store) UpdateProvider(provider *models.Provider) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateProvider != nil {
		s.calls[UpdateProvider]++
		return s.OnUpdateProvider(provider)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateProvider))
}

func (s *Store) UpdateProviderStatus(id sql.NamedArg, status clienttype.Status) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateProviderStatus != nil {
		s.calls[UpdateProviderStatus]++
		return s.OnUpdateProviderStatus(id, status)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateProviderStatus))
}

func (s *Store) DeleteProvider(id sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteProvider != nil {
		s.calls[DeleteProvider]++
		return s.OnDeleteProvider(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteProvider))
}

func (s *Store) ProviderExists(arg sql.NamedArg) (ulid.ULID, error) {
	if s.OnProviderExists != nil {
		s.calls[ProviderExists]++
		return s.OnProviderExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", ProviderExists))
}
