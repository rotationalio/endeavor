package api_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Unit tests for APIv2 user types.

//=============================================================================
// User Validation
//=============================================================================

// TestUserValidate verifies user create and update validation rules.
func TestUserValidate(t *testing.T) {
	t.Run("create rejects read only fields", func(t *testing.T) {
		u := &api.User{
			ID:       ulid.Make(),
			Name:     "John Doe",
			Email:    "john.doe@example.com",
			Avatar:   "gravatar:john.doe",
			Created:  time.Now(),
			Modified: time.Now(),
		}
		err := u.Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 4)
	})

	t.Run("create requires core fields", func(t *testing.T) {
		err := (&api.User{}).Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 2)
	})

	t.Run("update requires id", func(t *testing.T) {
		u := &api.User{
			Name:   "John Doe",
			Email:  "john.doe@example.com",
			Avatar: "gravatar:john.doe",
		}
		require.Error(t, u.Validate(false))
	})
}

//=============================================================================
// User Conversions
//=============================================================================

// TestUserModelRoundTrip verifies store-to-API conversion and back for core user fields.
func TestUserModelRoundTrip(t *testing.T) {
	store := &models.User{
		Name:   "John Doe",
		Email:  "john.doe@example.com",
		Avatar: sql.NullString{String: "gravatar:john.doe", Valid: true},
	}
	store.ID = ulid.Make()
	store.Created = fields.TimeNow()
	store.Modified = store.Created

	out := api.NewUser(store)
	require.Equal(t, store.ID, out.ID)
	require.Equal(t, store.Name, out.Name)
	require.Equal(t, store.Email, out.Email)
	require.Equal(t, store.Avatar.String, out.Avatar)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
}

// TestUserModelRoundTripNullableFields verifies optional user fields round-trip correctly.
func TestUserModelRoundTripNullableFields(t *testing.T) {
	t.Run("Avatar", func(t *testing.T) {
		store := &models.User{
			Name:  "John Doe",
			Email: "john.doe@example.com",
		}
		store.ID = ulid.Make()
		store.Avatar = sql.NullString{String: "gravatar:john.doe", Valid: true}

		out := api.NewUser(store)
		require.Equal(t, store.Avatar.String, out.Avatar)

		back, err := out.Model()
		require.NoError(t, err)
		require.True(t, store.Equal(back))
	})

	t.Run("OmitsUnsetOptionalFields", func(t *testing.T) {
		store := &models.User{
			Name:  "John Doe",
			Email: "john.doe@example.com",
		}
		store.ID = ulid.Make()

		out := api.NewUser(store)
		require.Empty(t, out.Avatar)
	})
}

//=============================================================================
// User List Wrappers
//=============================================================================

// TestUserListWrapper verifies paginated user list response construction.
func TestUserListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 1, Offset: 1}
	list := api.NewUserList([]*models.User{
		{Name: "A"},
	}, query)

	require.NotNil(t, list.Page)
	require.Equal(t, 1, list.Page.PageSize)
	require.Equal(t, 1, list.Page.Offset)
	require.Len(t, list.Users, 1)
}
