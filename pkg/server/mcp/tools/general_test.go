package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
)

// Checks that status reports user and API-key callers with the configured default environment.
func TestStatusToolReturnsAuthenticatedCallerAndDefaultEnvironment(t *testing.T) {
	// Arrange a default environment shared by both caller cases.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnRetrieveDefaultEnvironment = func() (*models.Environment, error) {
		return &models.Environment{Name: "Production", Slug: "production", IsDefault: true}, nil
	}

	// Check that user claims are returned with the user's identity.
	t.Run("user", func(t *testing.T) {
		id := ulid.Make()
		claims := &auth.Claims{Name: "User", Email: "user@example.com"}
		claims.SetSubjectID(auth.SubjectUser, id)
		ctx := context.WithValue(context.Background(), gimlet.KeyUserClaims, claims)

		result, err := StatusTool(st).Handler(ctx, json.RawMessage(`{}`))
		require.NoError(t, err)
		var out StatusOutput
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, id.String(), out.Caller.ID)
		require.Equal(t, auth.SubjectUser.String(), out.Caller.Type)
		require.Equal(t, "User", out.Caller.Name)
		require.Equal(t, "user@example.com", out.Caller.Email)
		require.Equal(t, "production", out.DefaultEnvironment.Slug)
	})

	// Check the current API-key identity while documenting the future user lookup.
	t.Run("api key", func(t *testing.T) {
		id := ulid.Make()
		claims := &auth.Claims{}
		claims.SetSubjectID(auth.SubjectAPIKey, id)
		ctx := context.WithValue(context.Background(), gimlet.KeyUserClaims, claims)

		result, err := StatusTool(st).Handler(ctx, json.RawMessage(`{}`))
		require.NoError(t, err)
		// TODO: Resolve the API key's owner and assert that user is returned here rather than an APIKey subject type.
		var out StatusOutput
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, id.String(), out.Caller.ID)
		require.Equal(t, auth.SubjectAPIKey.String(), out.Caller.Type)
		require.Empty(t, out.Caller.Name)
		require.Empty(t, out.Caller.Email)
		require.Equal(t, "production", out.DefaultEnvironment.Slug)

	})
}

// Checks that status refuses to report a caller when authenticated claims are absent.
func TestStatusToolRequiresClaims(t *testing.T) {
	st, _, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	_, err = StatusTool(st).Handler(context.Background(), json.RawMessage(`{}`))
	require.Error(t, err)
}
