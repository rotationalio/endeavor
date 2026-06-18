package models_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

// TODO: Add UsersCRUDConformance Test

func TestUser_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		user := &User{
			Name:   "Test User",
			Email:  "test@example.com",
			Avatar: sql.NullString{String: "gravatar:test", Valid: true},
		}
		user.Prepare(tidal.Create)
		AssertBaseModelPrepared(t, &user.BaseModel, tidal.Create)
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
		AssertBaseModelPrepared(t, &user.BaseModel, tidal.Update)
		require.Equal(t, "Test User 2", user.Name)
		require.Equal(t, "test2@example.com", user.Email)
	})
}
