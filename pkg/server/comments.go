package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// A function that retrieves the object ID and type from the URL
type ObjectFunc func(ctx context.Context, c *gin.Context) (objectID ulid.ULID, objectType enum.ContentType, herr *errors.HTTPError)

func (s *Server) listComments(fn ObjectFunc) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err      error
			comments []*models.Comment
			out      *api.CommentList
		)

		in := &api.CommentListQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse comment list query")
		}

		if in.ObjectID, in.ObjectType, herr = fn(ctx, c); herr != nil {
			return herr
		}

		fmt.Println("in.ObjectID", in.ObjectID)
		fmt.Println("in.ObjectType", in.ObjectType)

		if err = in.Validate(); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not validate comment list query")
		}

		filter := in.Filter(DefaultListOrder).Where("object_id", filter.Eq, in.ObjectID).Where("object_type", filter.Eq, in.ObjectType)
		if comments, err = s.store.ListComments(ctx, filter); err != nil {
			return s.ReplyStoreError(err, resource.Comment)
		}

		out = api.NewCommentList(comments, &in.PageQuery)
		data := scene.New(c).WithAPIData(out)
		data["Title"] = "Comments"

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: "components/comments/list.html",
			HTMLData: data,
		})
		return nil
	}
}

func (s *Server) createComment(fn ObjectFunc) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err         error
			userID      ulid.ULID
			claims      *auth.Claims
			subjectType auth.SubjectType
			comment     *models.Comment
		)

		// Get the authentication claims to determine the user identity.
		if claims, err = auth.GetClaims(c); err != nil {
			return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
		}

		// Get the user ID from the claims. If no ID is specified or the subject type is
		// not a user (e.g. an API Key) then return an unauthorized error.
		if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
			return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
		}

		in := &api.Comment{}
		if err = c.BindJSON(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse comment data")
		}

		if err = in.Validate(c.Request.Method); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate comment data")
		}

		if comment, err = in.Model(); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not process comment data")
		}

		// Add object and user info to the comment.
		comment.UserID = userID
		if comment.ObjectID, comment.ObjectType, herr = fn(ctx, c); herr != nil {
			return herr
		}

		if err = s.store.CreateComment(ctx, comment); err != nil {
			return s.ReplyStoreError(err, resource.Comment)
		}

		if htmx.IsHTMXRequest(c) {
			htmx.TriggerCreateEvent(c, resource.Comment)
			return nil
		}

		c.JSON(http.StatusCreated, api.NewComment(comment))
		return nil
	}
}

func (s *Server) updateComment(id ulid.ULID) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err         error
			claims      *auth.Claims
			subjectType auth.SubjectType
			userID      ulid.ULID
			comment     *models.Comment
		)

		// Get the authentication claims to determine the user identity.
		if claims, err = auth.GetClaims(c); err != nil {
			return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
		}

		// Get the user ID from the claims. If no ID is specified or the subject type is
		// not a user (e.g. an API Key) then return an unauthorized error.
		if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
			return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
		}

		in := &api.Comment{}
		if err = c.BindJSON(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse comment data")
		}

		if err = in.Validate(c.Request.Method); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate comment data")
		}

		if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
			// Retrieve the comment to check ownership.
			if comment, err = tx.RetrieveComment(id); err != nil {
				return err
			}

			// Users can only update their own comments.
			if !comment.UserID.Equals(userID) {
				return api.Error(http.StatusForbidden, errors.New("you are not allowed to update this comment"), "you are not allowed to update this comment")
			}

			if comment, err = in.Model(); err != nil {
				return err
			}

			if err = tx.UpdateComment(comment); err != nil {
				return err
			}

			return nil
		}); err != nil {
			switch e := err.(type) {
			case *errors.HTTPError:
				return e
			default:
				return s.ReplyStoreError(err, resource.Comment)
			}
		}

		if htmx.IsHTMXRequest(c) {
			htmx.TriggerUpdateEvent(c, resource.Comment)
			return nil
		}

		c.JSON(http.StatusOK, api.NewComment(comment))
		return nil
	}
}

func (s *Server) deleteComment(id ulid.ULID) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err         error
			claims      *auth.Claims
			subjectType auth.SubjectType
			userID      ulid.ULID
			comment     *models.Comment
		)

		// Get the authentication claims to determine the user identity.
		if claims, err = auth.GetClaims(c); err != nil {
			return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
		}

		// Get the user ID from the claims. If no ID is specified or the subject type is
		// not a user (e.g. an API Key) then return an unauthorized error.
		if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
			return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
		}

		if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
			// Retrieve the comment to check ownership.
			if comment, err = tx.RetrieveComment(id); err != nil {
				return err
			}

			// Users can only delete their own comments.
			// TODO: Admins should be able to delete any comment.
			if !comment.UserID.Equals(userID) {
				return api.Error(http.StatusForbidden, errors.New("you are not allowed to delete this comment"), "you are not allowed to delete this comment")
			}

			if _, err = tx.DeleteComment(id); err != nil {
				return err
			}

			return nil
		}); err != nil {
			switch e := err.(type) {
			case *errors.HTTPError:
				return e
			default:
				return s.ReplyStoreError(err, resource.Comment)
			}
		}

		if htmx.IsHTMXRequest(c) {
			htmx.TriggerDeleteEvent(c, resource.Comment)
			return nil
		}

		c.JSON(http.StatusNoContent, nil)
		return nil
	}
}
