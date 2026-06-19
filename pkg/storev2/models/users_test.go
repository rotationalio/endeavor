package models_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestUserCRUDConformance verifies User satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestUserCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*User]{
		Table: "users",
		Create: func() *User {
			return &User{Name: "Test User", Email: "test@example.com", Avatar: sql.NullString{String: "gravatar:test", Valid: true}}
		},
		Update: func(u *User) {
			u.Name = "Test User 2"
			u.Email = "test2@example.com"
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
	})
}

func TestUser_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		user := &User{
			Name:   "Test User",
			Email:  "test@example.com",
			Avatar: sql.NullString{String: "gravatar:test", Valid: true},
		}
		user.Prepare(tidal.Create)
		assertBaseModelPrepared(t, &user.BaseModel, tidal.Create)
		require.Equal(t, "Test User", user.Name)
		require.Equal(t, "test@example.com", user.Email)
		require.Equal(t, sql.NullString{String: "gravatar:test", Valid: true}, user.Avatar)
	})
	t.Run("Update", func(t *testing.T) {
		user := &User{
			BaseModel: mvBase,
			Name:      "Test User 2",
			Email:     "test2@example.com",
		}
		user.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &user.BaseModel, tidal.Update)
		require.Equal(t, "Test User 2", user.Name)
		require.Equal(t, "test2@example.com", user.Email)
	})
}
