package mock

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// ProviderCredentialStore
//===========================================================================

const (
	ListProviderCredentials           = "ListProviderCredentials"
	CreateProviderCredential          = "CreateProviderCredential"
	RetrieveProviderCredential        = "RetrieveProviderCredential"
	UpdateProviderCredential          = "UpdateProviderCredential"
	UpdateProviderCredentialLastUsed  = "UpdateProviderCredentialLastUsed"
	UpdateProviderCredentialStatus    = "UpdateProviderCredentialStatus"
	SetDefaultProviderCredential      = "SetDefaultProviderCredential"
	RetrieveDefaultProviderCredential = "RetrieveDefaultProviderCredential"
	DeleteProviderCredential          = "DeleteProviderCredential"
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

func (s *Store) UpdateProviderCredentialLastUsed(providerID, secretID ulid.ULID, lastUsed time.Time) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateProviderCredentialLastUsed != nil {
		s.calls[UpdateProviderCredentialLastUsed]++
		return s.OnUpdateProviderCredentialLastUsed(providerID, secretID, lastUsed)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateProviderCredentialLastUsed))
}

func (s *Store) UpdateProviderCredentialStatus(providerID, secretID ulid.ULID, status types.Status) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateProviderCredentialStatus != nil {
		s.calls[UpdateProviderCredentialStatus]++
		return s.OnUpdateProviderCredentialStatus(providerID, secretID, status)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateProviderCredentialStatus))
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

func (s *Store) SetDefaultProviderCredential(providerID, secretID ulid.ULID) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnSetDefaultProviderCredential != nil {
		s.calls[SetDefaultProviderCredential]++
		return s.OnSetDefaultProviderCredential(providerID, secretID)
	}
	panic(errors.Fmt("%s callback is not mocked", SetDefaultProviderCredential))
}

func (s *Store) RetrieveDefaultProviderCredential(providerID ulid.ULID) (*models.ProviderCredential, error) {
	if s.OnRetrieveDefaultProviderCredential != nil {
		s.calls[RetrieveDefaultProviderCredential]++
		return s.OnRetrieveDefaultProviderCredential(providerID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveDefaultProviderCredential))
}
