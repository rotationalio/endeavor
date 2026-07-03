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
// ProviderCredentialStore
//===========================================================================

const (
	ListProviderCredentials    = "ListProviderCredentials"
	CreateProviderCredential   = "CreateProviderCredential"
	RetrieveProviderCredential = "RetrieveProviderCredential"
	UpdateProviderCredential   = "UpdateProviderCredential"
	DeleteProviderCredential   = "DeleteProviderCredential"
)

func (s *Store) ListProviderCredentials(filter filter.ListFilter) (tidal.Cursor[*models.ProviderCredential], error) {
	if s.OnListProviderCredentials != nil {
		s.calls[ListProviderCredentials]++
		return s.OnListProviderCredentials(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListProviderCredentials))
}

func (s *Store) CreateProviderCredential(row *models.ProviderCredential) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateProviderCredential != nil {
		s.calls[CreateProviderCredential]++
		return s.OnCreateProviderCredential(row)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateProviderCredential))
}

func (s *Store) RetrieveProviderCredential(providerID, secretID ulid.ULID) (*models.ProviderCredential, error) {
	if s.OnRetrieveProviderCredential != nil {
		s.calls[RetrieveProviderCredential]++
		return s.OnRetrieveProviderCredential(providerID, secretID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveProviderCredential))
}

func (s *Store) UpdateProviderCredential(row *models.ProviderCredential) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateProviderCredential != nil {
		s.calls[UpdateProviderCredential]++
		return s.OnUpdateProviderCredential(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateProviderCredential))
}

func (s *Store) DeleteProviderCredential(providerID, secretID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteProviderCredential != nil {
		s.calls[DeleteProviderCredential]++
		return s.OnDeleteProviderCredential(providerID, secretID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteProviderCredential))
}
