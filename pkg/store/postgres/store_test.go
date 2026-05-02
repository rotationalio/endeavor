package postgres_test

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/ulid"
)

const testDB = "endeavor_test"

func TestPostgresStore(t *testing.T) {
	LoadEnv(t)
	if err := CheckPostgres(); err != nil {
		t.Skipf("skipping postgres store tests: %v", err)
	}
	suite.Run(t, new(storeTestSuite))
}

type storeTestSuite struct {
	suite.Suite
	conn  *sql.DB
	store *postgres.Store
	dsn   *dsn.DSN
}

func (s *storeTestSuite) SetupSuite() {
	s.setDSN()
	s.dropDB()
	s.createDB()
}

func (s *storeTestSuite) TearDownSuite() {
	s.dropDB()
}

func (s *storeTestSuite) setDSN() {
	url := os.Getenv("ENDEAVOR_DATABASE_URL")
	s.NotEmpty(url, "ENDEAVOR_DATABASE_URL is not set")

	var err error
	s.dsn, err = dsn.Parse(url)
	s.NoError(err, "could not parse ENDEAVOR_DATABASE_URL")
}

func (s *storeTestSuite) connectDB() {
	var err error
	if s.conn == nil {
		s.conn, err = sql.Open("postgres", s.dsn.String())
		s.NoError(err, "could not connect to the database server")
	}
}

func (s *storeTestSuite) createDB() {
	require := s.Require()
	s.connectDB()

	// Create the database
	_, err := s.conn.Exec(fmt.Sprintf("CREATE DATABASE %s;", testDB))
	require.NoError(err, "could not create test database")

	// Create store client which initializes the schema
	dsn := s.dsn.Clone()
	dsn.Path = testDB
	s.store, err = postgres.Open(dsn)
	require.NoError(err, "could not create database client")

	// Connect to the test database
	conn, err := sql.Open("postgres", dsn.String())
	require.NoError(err, "could not connect to the test database")
	defer conn.Close()

	// Load the test data
	paths, err := filepath.Glob("testdata/*.sql")
	require.NoError(err, "could not list test data files")

	tx, err := conn.BeginTx(context.Background(), nil)
	require.NoError(err, "could not begin transaction to load test data")
	defer tx.Rollback()

	for _, path := range paths {
		stmt, err := os.ReadFile(path)
		require.NoError(err, "could not read test data file %s", path)

		_, err = tx.Exec(string(stmt))
		require.NoError(err, "could not execute test data file %s", path)
	}

	require.NoError(tx.Commit(), "could not commit test data transaction")
}

func (s *storeTestSuite) dropDB() {
	s.connectDB()

	if s.store != nil {
		s.store.Close()
		s.store = nil
	}
	_, err := s.conn.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s;", testDB))
	s.NoError(err, "could not drop test database")
	s.NoError(s.conn.Close(), "could not close database connection")
	s.conn = nil
}

//===========================================================================
// Helper Functions
//===========================================================================

func MustParseHexULID(s string) ulid.ULID {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return ulid.MustParse(b)
}

// LoadEnv sets static root and tries to load the repo-root .env so integration tests can pick up
// ENDEAVOR_DATABASE_URL and related vars. Loading is best effort: missing .env or a bad path is
// not fatal; the test may still run with variables already in the process environment or skip if unset.
func LoadEnv(t *testing.T) {
	t.Helper()
	_ = os.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Join("..", "..", "..", "pkg", "web", "static"))
	if err := godotenv.Load(filepath.Join("..", "..", "..", ".env")); err != nil {
		t.Logf("could not load .env: %v", err)
	}
}

func CheckPostgres() (err error) {
	var dsn string
	if dsn = os.Getenv("ENDEAVOR_DATABASE_URL"); dsn == "" {
		return errors.New("required environment variable $ENDEAVOR_DATABASE_URL is not set")
	}

	var db *sql.DB
	if db, err = sql.Open("postgres", dsn); err != nil {
		return fmt.Errorf("could not open database: %w", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		return fmt.Errorf("could not connect to or ping database: %w", err)
	}
	return nil
}
