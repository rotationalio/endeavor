package mock

import (
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/dsn"
)

// Method names for the Store interface.
const (
	Close = "Close"
)

// Store implements the store.Backend interface with callback functions that tests can
// specify to simulate a specific behavior. The Store is not thread-safe and one mock
// store should be used per test.
type Store struct {
	calls    map[string]int
	readOnly bool

	// Store callbacks
	OnClose func() error

	// AgentStore callbacks
	OnListAgents    func(filter.ListFilter) (tidal.Cursor[*models.Agent], error)
	OnCreateAgent   func(*models.Agent) (sql.Result, error)
	OnAgentExists   func(sql.NamedArg) (ulid.ULID, error)
	OnRetrieveAgent func(sql.NamedArg) (*models.Agent, error)
	OnUpdateAgent   func(*models.Agent) error
	OnDeleteAgent   func(sql.NamedArg) (sql.Result, error)

	// LicenseStore callbacks
	OnListLicenses    func(filter.ListFilter) (tidal.Cursor[*models.License], error)
	OnCreateLicense   func(*models.License) (sql.Result, error)
	OnRetrieveLicense func(ulid.ULID) (*models.License, error)
	OnUpdateLicense   func(*models.License) error
	OnDeleteLicense   func(ulid.ULID) (sql.Result, error)

	// ModelStore callbacks
	OnListModels    func(filter.ListFilter) (tidal.Cursor[*models.Model], error)
	OnCreateModel   func(*models.Model) (sql.Result, error)
	OnRetrieveModel func(ulid.ULID) (*models.Model, error)
	OnUpdateModel   func(*models.Model) error
	OnDeleteModel   func(ulid.ULID) (sql.Result, error)

	// ProviderStore callbacks
	OnListProviders    func(filter.ListFilter) (tidal.Cursor[*models.Provider], error)
	OnCreateProvider   func(*models.Provider) (sql.Result, error)
	OnRetrieveProvider func(ulid.ULID) (*models.Provider, error)
	OnUpdateProvider   func(*models.Provider) error
	OnDeleteProvider   func(ulid.ULID) (sql.Result, error)
}

func Open(uri *dsn.DSN) (*conn.DB, func(error) error, error) {
	if uri != nil && uri.Provider != dsn.Mock {
		return nil, nil, errors.ErrUnknownScheme
	}

	if uri == nil {
		uri = &dsn.DSN{Provider: dsn.Mock}
	}

	// We wrap the mock Store in a tidal.DB so it satisfies the conn.Beginner interface.
	// Since we are mocking the transaction methods directly on the Store, we just return
	// the store itself when BeginTx is called.
	db := &conn.DB{
		DB: nil,
	}

	// Because Endeavor's storev2 expects the DB to return a transaction that implements
	// the interfaces, we need to inject our mock store into the conn.DB somehow, or
	// change how the mock works. For now, we return the raw DB and an identity mapper.
	// Note: To fully mock the interfaces, the mock store needs to be returned by BeginTx.
	return db, func(err error) error { return err }, nil
}

//===========================================================================
// Mock helper methods
//===========================================================================

// Reset all the calls and callbacks in the store.
func (s *Store) Reset() {
	s.calls = nil
	s.calls = make(map[string]int)

	v := reflect.ValueOf(s).Elem()
	t := v.Type()
	for _, f := range reflect.VisibleFields(t) {
		if strings.HasPrefix(f.Name, "On") && f.Type.Kind() == reflect.Func {
			fv := v.FieldByIndex(f.Index)
			fv.SetZero()
		}
	}
}

// Assert that the expected number of calls were made to the given method.
func (s *Store) AssertCalls(t testing.TB, method string, expected int) {
	require.Equal(t, expected, s.calls[method], "expected %d calls to %s, got %d", expected, method, s.calls[method])
}

//===========================================================================
// Store interface methods
//===========================================================================

func (s *Store) Close() error {
	s.calls[Close]++
	if s.OnClose != nil {
		return s.OnClose()
	}
	return nil
}

//===========================================================================
// AgentStore
//===========================================================================

const (
	ListAgents    = "ListAgents"
	CreateAgent   = "CreateAgent"
	AgentExists   = "AgentExists"
	RetrieveAgent = "RetrieveAgent"
	UpdateAgent   = "UpdateAgent"
	DeleteAgent   = "DeleteAgent"
)

func (s *Store) ListAgents(filter filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
	s.calls[ListAgents]++
	if s.OnListAgents != nil {
		return s.OnListAgents(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListAgents))
}

func (s *Store) CreateAgent(agent *models.Agent) (sql.Result, error) {
	s.calls[CreateAgent]++
	if s.OnCreateAgent != nil {
		return s.OnCreateAgent(agent)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateAgent))
}

func (s *Store) AgentExists(arg sql.NamedArg) (ulid.ULID, error) {
	s.calls[AgentExists]++
	if s.OnAgentExists != nil {
		return s.OnAgentExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", AgentExists))
}

func (s *Store) RetrieveAgent(arg sql.NamedArg) (*models.Agent, error) {
	s.calls[RetrieveAgent]++
	if s.OnRetrieveAgent != nil {
		return s.OnRetrieveAgent(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveAgent))
}

func (s *Store) UpdateAgent(agent *models.Agent) error {
	s.calls[UpdateAgent]++
	if s.OnUpdateAgent != nil {
		return s.OnUpdateAgent(agent)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateAgent))
}

func (s *Store) DeleteAgent(arg sql.NamedArg) (sql.Result, error) {
	s.calls[DeleteAgent]++
	if s.OnDeleteAgent != nil {
		return s.OnDeleteAgent(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteAgent))
}

//===========================================================================
// LicenseStore
//===========================================================================

const (
	ListLicenses    = "ListLicenses"
	CreateLicense   = "CreateLicense"
	RetrieveLicense = "RetrieveLicense"
	UpdateLicense   = "UpdateLicense"
	DeleteLicense   = "DeleteLicense"
)

func (s *Store) ListLicenses(filter filter.ListFilter) (tidal.Cursor[*models.License], error) {
	s.calls[ListLicenses]++
	if s.OnListLicenses != nil {
		return s.OnListLicenses(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListLicenses))
}

func (s *Store) CreateLicense(license *models.License) (sql.Result, error) {
	s.calls[CreateLicense]++
	if s.OnCreateLicense != nil {
		return s.OnCreateLicense(license)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateLicense))
}

func (s *Store) RetrieveLicense(id ulid.ULID) (*models.License, error) {
	s.calls[RetrieveLicense]++
	if s.OnRetrieveLicense != nil {
		return s.OnRetrieveLicense(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveLicense))
}

func (s *Store) UpdateLicense(license *models.License) error {
	s.calls[UpdateLicense]++
	if s.OnUpdateLicense != nil {
		return s.OnUpdateLicense(license)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateLicense))
}

func (s *Store) DeleteLicense(id ulid.ULID) (sql.Result, error) {
	s.calls[DeleteLicense]++
	if s.OnDeleteLicense != nil {
		return s.OnDeleteLicense(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteLicense))
}

//===========================================================================
// ModelStore
//===========================================================================

const (
	ListModels    = "ListModels"
	CreateModel   = "CreateModel"
	RetrieveModel = "RetrieveModel"
	UpdateModel   = "UpdateModel"
	DeleteModel   = "DeleteModel"
)

func (s *Store) ListModels(filter filter.ListFilter) (tidal.Cursor[*models.Model], error) {
	s.calls[ListModels]++
	if s.OnListModels != nil {
		return s.OnListModels(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListModels))
}

func (s *Store) CreateModel(model *models.Model) (sql.Result, error) {
	s.calls[CreateModel]++
	if s.OnCreateModel != nil {
		return s.OnCreateModel(model)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateModel))
}

func (s *Store) RetrieveModel(id ulid.ULID) (*models.Model, error) {
	s.calls[RetrieveModel]++
	if s.OnRetrieveModel != nil {
		return s.OnRetrieveModel(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveModel))
}

func (s *Store) UpdateModel(model *models.Model) error {
	s.calls[UpdateModel]++
	if s.OnUpdateModel != nil {
		return s.OnUpdateModel(model)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateModel))
}

func (s *Store) DeleteModel(id ulid.ULID) (sql.Result, error) {
	s.calls[DeleteModel]++
	if s.OnDeleteModel != nil {
		return s.OnDeleteModel(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteModel))
}

//===========================================================================
// ProviderStore
//===========================================================================

const (
	ListProviders    = "ListProviders"
	CreateProvider   = "CreateProvider"
	RetrieveProvider = "RetrieveProvider"
	UpdateProvider   = "UpdateProvider"
	DeleteProvider   = "DeleteProvider"
)

func (s *Store) ListProviders(filter filter.ListFilter) (tidal.Cursor[*models.Provider], error) {
	s.calls[ListProviders]++
	if s.OnListProviders != nil {
		return s.OnListProviders(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListProviders))
}

func (s *Store) CreateProvider(provider *models.Provider) (sql.Result, error) {
	s.calls[CreateProvider]++
	if s.OnCreateProvider != nil {
		return s.OnCreateProvider(provider)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateProvider))
}

func (s *Store) RetrieveProvider(id ulid.ULID) (*models.Provider, error) {
	s.calls[RetrieveProvider]++
	if s.OnRetrieveProvider != nil {
		return s.OnRetrieveProvider(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveProvider))
}

func (s *Store) UpdateProvider(provider *models.Provider) error {
	s.calls[UpdateProvider]++
	if s.OnUpdateProvider != nil {
		return s.OnUpdateProvider(provider)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateProvider))
}

func (s *Store) DeleteProvider(id ulid.ULID) (sql.Result, error) {
	s.calls[DeleteProvider]++
	if s.OnDeleteProvider != nil {
		return s.OnDeleteProvider(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteProvider))
}
