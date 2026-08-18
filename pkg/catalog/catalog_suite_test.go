package catalog_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	endeavorconfig "go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	clientconfig "go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/mock"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	tsuite "go.rtnl.ai/tidal/suite"
)

type catalogSuite struct {
	tsuite.DatabaseSuite
	Store *store.Store
	Cfg   endeavorconfig.Config
}

// TestCatalogSuite runs catalog integration tests against SQLite and Postgres.
func TestCatalogSuite(t *testing.T) {
	conftest.RunSuites(t, conftest.SuiteDefaults(), func(provider string) suite.TestingSuite {
		s := &catalogSuite{}
		conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
		return s
	})
}

func (s *catalogSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()
	s.Cfg = conftest.PrepareTestConfig(s.T(), &s.DatabaseSuite, conftest.TestConfigOptions{})
	dsnCopy := s.DSN()
	var err error
	s.Store, err = store.Open((&dsnCopy).String())
	s.Require().NoError(err)
}

func (s *catalogSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	conftest.SetupSuiteData(s.T(), &s.DatabaseSuite, s.Store, s.Cfg, conftest.SuiteDefaults())
	s.Require().NoError(coffer.Init(context.Background(), s.Store, s.Cfg.Coffer))
}

func (s *catalogSuite) TearDownSuite() {
	if s.Store != nil {
		_ = s.Store.Close()
		s.Store = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

// createMockProviderWithCredential inserts a provider row configured for horizon mock
// clients plus a default API-key credential in coffer for sync to load.
func (s *catalogSuite) createMockProviderWithCredential() *models.Provider {
	ctx := s.Context()
	provider := storesuite.NewProvider()
	provider.ProviderType = types.ProviderTypeMock
	provider.APIType = types.APITypeMock
	provider.Endpoint = "https://mock.example/inference"
	provider.CatalogURL = "https://mock.example/catalog"
	s.Require().NoError(s.Store.CreateProvider(ctx, provider))

	secretID, err := credentials.Store(ctx, coffer.ProviderCredentialsNamespace, credentials.APIKey("test-key"))
	s.Require().NoError(err)

	row := &models.ProviderCredential{
		ProviderID: provider.ID,
		SecretID:   secretID,
		Name:       "Default",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}
	s.Require().NoError(s.Store.CreateProviderCredential(ctx, row))
	return provider
}

// providerClientConfig builds the horizon client config that catalog.SyncProvider
// will construct from the same provider and default credential rows.
func (s *catalogSuite) providerClientConfig(provider *models.Provider) clientconfig.Provider {
	ctx := s.Context()
	row, err := s.Store.RetrieveDefaultProviderCredential(ctx, provider.ID)
	s.Require().NoError(err)

	creds, err := credentials.Load(ctx, coffer.ProviderCredentialsNamespace, row.SecretID)
	s.Require().NoError(err)

	return clientconfig.Provider{
		ID:                provider.ID,
		APIType:           provider.APIType,
		InferenceEndpoint: provider.Endpoint,
		ProviderType:      provider.ProviderType,
		CatalogEndpoint:   provider.CatalogURL,
		ImagesEndpoint:    provider.ImagesURL,
		Credentials:       creds,
	}
}

// mockCatalogClient primes the cached provider client for provider and returns its
// mock catalog backend so tests can set OnFetch before calling catalog.SyncProvider.
func (s *catalogSuite) mockCatalogClient(provider *models.Provider) *mock.MockCatalog {
	s.T().Cleanup(func() { client.ResetProviderCacheForTest(s.T()) })

	conf := s.providerClientConfig(provider)
	p, err := client.NewProvider(conf)
	s.Require().NoError(err)

	return client.MockCatalogForTest(s.T(), p)
}
