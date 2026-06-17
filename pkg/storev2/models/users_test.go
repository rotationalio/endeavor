package models_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

func TestUser_Prepare(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		user := &User{
			BaseModel: mvBase,
			Name:      "Test User",
			Email:     "test@example.com",
			Avatar:    sql.NullString{String: "gravatar:test", Valid: true},
		}
		user.Prepare(tidal.Create)
		AssertBaseModelPrepared(t, &user.BaseModel, tidal.Create)
		require.Equal(t, user.Name, user.Name)
		require.Equal(t, user.Email, user.Email)
		require.Equal(t, user.Avatar, user.Avatar)
	})
}
