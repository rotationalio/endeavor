package requisition_test

import (
	"testing"

	rsuite "go.rtnl.ai/endeavor/pkg/requisition/suite"
	"go.rtnl.ai/x/dsn"
)

// requisitionSuite runs requisition integration tests against a migrated database.
type requisitionSuite struct {
	rsuite.Suite
}

// TestRequisitionSQLite runs requisition tests against SQLite.
func TestRequisitionSQLite(t *testing.T) {
	s := &requisitionSuite{}
	rsuite.RunWith(t, dsn.SQLite3, s, &s.Suite)
}

// TestRequisitionPostgres runs requisition tests against Postgres.
func TestRequisitionPostgres(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	s := &requisitionSuite{}
	rsuite.RunWith(t, dsn.Postgres, s, &s.Suite)
}
