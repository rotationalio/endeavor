package server

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// JSON-only APIv2 user routes and handlers.

//=============================================================================
// User Handlers
//=============================================================================

// ListUsers returns a paginated list of users.
func (s *Server) ListUsers(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err   error
		in    *api.UserListQuery
		users []*models.User
		out   *api.UserList
	)

	in = &api.UserListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse user list query")
	}

	if users, err = s.store.ListUsers(ctx, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.User)
	}

	out = api.NewUserList(users, &in.PageQuery)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/team/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// Webhook to update or create a user's cached record from Quarterdeck.
// TODO: replace this with proper OAUTH2/OIDC user syncing.
func (s *Server) SyncUpdateOrCreateUser(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err  error
		in   *api.SyncUser
		user *models.User
	)

	in = &api.SyncUser{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse user data")
	}

	if in.ID.IsZero() {
		return api.Error(http.StatusBadRequest, validation.Missing("id"), "missing required field: id")
	}

	if user, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process user data")
	}
	user.Cached = fields.TimeNow()
	user.Modified = user.Cached

	err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		// Try to update the user, creating them if they don't exist
		if err = tx.UpdateUser(user); err != nil {
			if !errors.Is(err, tidal.ErrNotFound) {
				return err
			}

			// Create the user as-is so the ID is set properly.
			user.Created = user.Cached
			if _, err = tx.CreateUserAsIs(user); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return s.ReplyStoreError(err, resource.User)
	}

	c.JSON(http.StatusOK, api.NewUser(user))
	return nil
}

// Webhook to delete a user's cached record from Quarterdeck.
// TODO: replace this with proper OAUTH2/OIDC user syncing.
func (s *Server) SyncDeleteUser(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteUser(ctx, sql.Named("id", id)); err != nil {
		return s.ReplyStoreError(err, resource.User)
	}

	c.Status(http.StatusNoContent)
	return nil
}
