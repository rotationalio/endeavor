package catalog_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	endeavorconfig "go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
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
	p := storesuite.NewProvider()
	p.ProviderType = provider.ProviderTypeMock
	p.APIType = provider.APITypeMock
	p.Endpoint = "https://mock.example/inference"
	p.CatalogURL = "https://mock.example/catalog"
	s.Require().NoError(s.Store.CreateProvider(ctx, p))

	secretID, err := credentials.Store(ctx, coffer.ProviderCredentialsNamespace, credentials.APIKey("test-key"))
	s.Require().NoError(err)

	row := &models.ProviderCredential{
		ProviderID: p.ID,
		SecretID:   secretID,
		Name:       "Default",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}
	s.Require().NoError(s.Store.CreateProviderCredential(ctx, row))
	return p
}

// providerClientConfig builds the horizon client config that catalog.SyncProvider
// will construct from the same provider and default credential rows.
func (s *catalogSuite) providerClientConfig(p *models.Provider) provider.Config {
	// TODO: Inject credentials for the test
	return provider.Config{
		ID:                p.ID,
		APIType:           p.APIType,
		InferenceEndpoint: p.Endpoint,
		ProviderType:      p.ProviderType,
		CatalogEndpoint:   p.CatalogURL,
	}
}

// mockCatalogClient primes the cached provider client for provider and returns its
// mock catalog backend so tests can set OnFetch before calling catalog.SyncProvider.
/*
func (s *catalogSuite) mockCatalogClient(provider *models.Provider) *mock.MockCatalog {
	s.T().Cleanup(func() { client.ResetProviderCacheForTest(s.T()) })

	conf := s.providerClientConfig(provider)
	p, err := client.NewProvider(conf)
	s.Require().NoError(err)

	return client.MockCatalogForTest(s.T(), p)
}*/
