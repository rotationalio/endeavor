package postgres_test

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/ulid"
)

func TestPostgresStore(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.LoadEnv(t)
	conftest.PingTestAdmin(t)
	suite.Run(t, new(storeTestSuite))
}

type storeTestSuite struct {
	suite.Suite
	store    *postgres.Store
	storeDSN string
}

func (s *storeTestSuite) SetupSuite() {
	s.store, s.storeDSN = conftest.OpenTestDB(s.T(), "shared", conftest.TestDBOptions{Fixtures: true})

	conf := conftest.Unmarked()
	conf.DatabaseURL = s.storeDSN
	marked, err := conf.Mark()
	s.Require().NoError(err)
	s.Require().NoError(config.Set(marked))
	s.T().Cleanup(config.Reset)
}

func MustParseHexULID(s string) ulid.ULID {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return ulid.MustParse(b)
}
