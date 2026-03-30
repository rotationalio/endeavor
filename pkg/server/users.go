package server

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListUsers(c *gin.Context) {
	var (
		herr *HTTPError
		out  *api.UserList
	)
	ctx, _, spanEnd := newSpan(c, "api.listUsers")
	defer func() {
		var e error
		if herr != nil && herr.err != nil {
			e = herr.err
		}
		spanEnd("listed users", e)
	}()

	out, herr = s.fetchUsers(ctx, c)
	if herr != nil {
		if herr.err != nil {
			c.Error(herr.err)
		}
		c.JSON(herr.code, herr.reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/team/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListReviewers(c *gin.Context) {
	var (
		err          error
		experimentID ulid.ULID
		reviewers    map[ulid.ULID]struct{}
	)
	ctx, _, spanEnd := newSpan(c, "api.listReviewers")
	defer func() { spanEnd("listed reviewers", err) }()

	// Parse the experiment ID from the query params.
	if experimentID, err = ulid.Parse(c.Query("experiment_id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment_id"))
		return
	}

	// Fetch the list of users from the store.
	out, herr := s.fetchUsers(ctx, c)
	if herr != nil {
		if herr.err != nil {
			c.Error(herr.err)
		}
		c.JSON(herr.code, herr.reply)
		return
	}

	// Fetch the list of reviewers for the experiment.
	if reviewers, err = s.reviewerUserIDsForExperiment(ctx, experimentID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list experiment reviewers"))
		return
	}

	// Remove users assigned to review the experiment from the user list.
	out = filterUserListExcludingReviewerIDs(out, reviewers)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/reviewers.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) fetchUsers(ctx context.Context, c *gin.Context) (out *api.UserList, _ *HTTPError) {
	var (
		err    error
		in     *api.UserListQuery
		cursor *models.ULIDCursor
		page   *models.UserPage
	)

	in = &api.UserListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse user list query"))
		return
	}

	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if page, err = s.store.ListUsers(ctx, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list users"))
		return
	}

	if out, err = api.NewUserList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process user list request"))
		return
	}

	return out, nil
}

// reviewerUserIDsForExperiment returns the set of user IDs that have been assigned to review an experiment.
// TODO: once filtering is part of the database query, we can eliminate this method.
func (s *Server) reviewerUserIDsForExperiment(ctx context.Context, experimentID ulid.ULID) (map[ulid.ULID]struct{}, error) {
	var (
		err  error
		page *models.ReviewPage
	)

	cursor := &models.ReviewCursor{
		ULIDCursor:   *models.NewULIDCursor(ulid.Null, ulid.Null, 0),
		ExperimentID: experimentID,
	}

	if page, err = s.store.ListReviews(ctx, cursor); err != nil {
		return nil, err
	}

	out := make(map[ulid.ULID]struct{}, len(page.Reviews))
	for _, r := range page.Reviews {
		if r != nil && !r.UserID.IsZero() {
			out[r.UserID] = struct{}{}
		}
	}

	return out, nil
}

// filterUserListExcludingReviewerIDs removes users from the list that have been assigned to review an experiment.
// TODO: push the filtering operation back to the database
func filterUserListExcludingReviewerIDs(users *api.UserList, exclude map[ulid.ULID]struct{}) *api.UserList {
	if users == nil || len(exclude) == 0 {
		return users
	}

	filtered := make([]*api.User, 0, len(users.Users))
	for _, u := range users.Users {
		if u == nil {
			continue
		}
		if _, skip := exclude[u.ID]; skip {
			continue
		}
		filtered = append(filtered, u)
	}

	users.Users = filtered
	return users
}

// Retrieve the cached user record from the store from the subject info, or create the
// cached record if it does not exist.
func (s *Server) getOrCreateUser(c *gin.Context, tx txn.Txn) (user *models.User, err error) {
	var id ulid.ULID
	if id, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		return nil, err
	}

	var claims *auth.Claims
	if claims, err = auth.GetClaims(c); err != nil {
		return nil, err
	}

	// Try to retrieve the user from the store
	if user, err = tx.RetrieveUser(id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Create a new user record
			user = &models.User{
				BaseModel: models.BaseModel{
					ID: id,
				},
				Name:   claims.Name,
				Email:  claims.Email,
				Avatar: sql.NullString{String: claims.Gravatar, Valid: claims.Gravatar != ""},
				Cached: sql.NullTime{Time: time.Now(), Valid: true},
			}
			if err = tx.CreateUser(user); err != nil {
				return nil, err
			}

			return user, nil
		}

		return nil, err
	}

	return user, nil
}

// Sync webhook to update or create a user's cached record from Quarterdeck.
func (s *Server) SyncUpdateOrCreateUser(c *gin.Context) {
	var (
		err  error
		in   *api.User
		user *models.User
	)
	ctx, _, spanEnd := newSpan(c, "api.syncUpdateOrCreateUser")
	defer func() { spanEnd("synced user upsert", err) }()

	// Bind the request body to the model input
	// NOTE: any JSON keys sent by Quarterdeck that aren't used here will be
	// ignored by BindJSON
	in = &api.User{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse user data"))
		return
	}

	// Get the model user and update timestamps
	user = in.Model()
	user.Cached = sql.NullTime{Time: time.Now(), Valid: true}
	user.Created = user.Cached.Time
	user.Modified = user.Cached.Time

	// Try to update the user, creating them if they don't exist
	if err = s.store.UpdateUser(ctx, user); err != nil {
		// For any error other than "not found", return the error
		if !errors.Is(err, errors.ErrNotFound) {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not update user"))
			return
		}

		// User not found, so create the user instead
		if err = s.store.CreateUser(ctx, user); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not create user"))
			return
		}
	}

	// Convert the user to the API type and return it
	c.JSON(http.StatusOK, api.NewUser(user))
}

// Sync webhook to delete a user's cached record from Quarterdeck.
func (s *Server) SyncDeleteUser(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.syncDeleteUser")
	defer func() { spanEnd("synced user delete", err) }()

	// Parse the user ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusNotFound, api.Error("user id not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("user.id", id)...)

	// Try to delete the user
	if err = s.store.DeleteUser(ctx, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete user"))
		return
	}

	// Return success with no content
	c.Status(http.StatusNoContent)
}
