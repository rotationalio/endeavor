package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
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
func (s *Server) SyncUpdateOrCreateUser(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err  error
		in   *api.User
		user *models.User
	)

	// Bind the request body to the model input
	// NOTE: any JSON keys sent by Quarterdeck that aren't used here will be
	// ignored by BindJSON
	in = &api.User{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse user data")
	}

	// ID is required for sync operations
	if in.DTO.ID.IsZero() {
		return api.Error(http.StatusBadRequest, errors.MissingField("id"), "missing required field: id")
	}

	// Get the model user and update timestamps
	if user, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process user data")
	}
	user.Cached = fields.TimeNow()
	user.Created = fields.Time(user.Cached.Time())
	user.Modified = fields.Time(user.Cached.Time())

	// Try to update the user, creating them if they don't exist
	if err = s.store.UpdateUser(ctx, user); err != nil {
		// For any error other than "not found", return the error
		if !errors.Is(err, tidal.ErrNotFound) {
			return api.Error(http.StatusInternalServerError, err, "could not create user")
		}

		// User not found, so create the user instead
		if err = s.store.CreateUser(ctx, user); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not create user")
		}
	}

	c.JSON(http.StatusOK, api.NewUser(user))
	return nil
}

// Webhook to delete a user's cached record from Quarterdeck.
func (s *Server) SyncDeleteUser(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteUser(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.User)
	}

	c.Status(http.StatusNoContent)
	return nil
}
