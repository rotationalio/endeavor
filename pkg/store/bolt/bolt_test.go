package bolt_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/store/bolt"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
)

type boltTestSuite struct {
	suite.Suite
	path  string
	store *bolt.Store
}

func TestBolt(t *testing.T) {
	suite.Run(t, new(boltTestSuite))
}

func (s *boltTestSuite) SetupSuite() {
	s.openStore()
}

func (s *boltTestSuite) openStore() {
	s.path = s.T().TempDir() + "/endeavor.db"
	dsn, err := dsn.Parse("bolt:///" + s.path)
	s.NoError(err, "should parse Bolt DSN")
	s.store, err = bolt.Open(dsn)
	s.NoError(err, "failed to open Bolt store for testing")
}

func (s *boltTestSuite) resetStore() {
	s.NoError(s.store.Close(), "failed to close Bolt store")
	s.NoError(os.Remove(s.path), "failed to remove Bolt store file")
	s.openStore()
}
