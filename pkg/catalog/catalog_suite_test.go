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

// createProviderWithCredential stores a real provider configuration and its default
// Coffer credential; tests replace the HTTP endpoint, not the persisted provider type.
func (s *catalogSuite) createProviderWithCredential(endpoint string) *models.Provider {
	ctx := s.Context()
	p := storesuite.NewProvider()
	p.ProviderType = provider.ProviderTypeOpenRouter
	p.APIType = provider.APITypeOpenAIChatCompletions
	p.Endpoint = endpoint
	p.CatalogURL = endpoint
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
