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
	t.Run("Simple", func(t *testing.T) {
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
}
