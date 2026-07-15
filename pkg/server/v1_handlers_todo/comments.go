//go:build legacy_v1

// FIXME: (v2-store) retained v1 comments handlers for future v2 parity.

package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
)

// List comments for the object type and object ID specified in the URL parameters.
// Comments are allowed via HTMX requests and via authenticated users.
func (s *Server) ListComments(c *gin.Context) {
	var (
		err        error
		objectID   ulid.ULID
		objectType enum.ContentType
		out        *api.CommentList
		page       *models.CommentPage
		tx         txn.Txn
	)
	ctx, span, spanEnd := newSpan(c, "api.listComments")
	defer func() { spanEnd("listed comments", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	// Parse the object type from the middleware parameters
	if objectType, err = enum.ParseContentType(c.GetString("ctype")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object type not found"))
		return
	}

	// Parse the object ID and type from the URL parameters
	if objectID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Object, objectID))

	// Start a read-only transaction
	if tx, err = s.store.Begin(ctx, store.ReadOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not handle comments request"))
		return
	}
	defer tx.Rollback()

	// Retrieve the comments for the object
	if page, err = tx.ListComments(objectID, objectType, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list comments"))
		return
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not handle comments request"))
		return
	}

	if out, err = api.NewCommentList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process comments request"))
		return
	}

	// TODO: this should be in the template not the server code.
	data := scene.New(c).WithAPIData(out)
	switch objectType {
	case enum.ContentTypeExperiment:
		data["Title"] = "COMMENTS"
	case enum.ContentTypeGeneration:
		data["Title"] = "Review Notes"
	}

	c.HTML(http.StatusOK, "components/comments/list.html", data)
}

func (s *Server) CreateComment(c *gin.Context) {
	var (
		err        error
		objectID   ulid.ULID
		objectType enum.ContentType
		in         *api.Comment
		comment    *models.Comment
		out        *api.Comment
	)
	ctx, span, spanEnd := newSpan(c, "api.createComment")
	defer func() { spanEnd("created comment", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	// Parse the object type from the middleware parameters
	if objectType, err = enum.ParseContentType(c.GetString("ctype")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object type not found"))
		return
	}

	// Parse the object ID and type from the URL parameters
	if objectID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Object, objectID))

	// Bind the request body to the comment input
	in = &api.Comment{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse comment data"))
		return
	}

	// Validate the comment input
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Ensure the user ID is set from the claims and not the request body
	in.User = &api.User{}
	if in.User.ID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		if errors.Is(err, errors.ErrWrongSubjectType) {
			c.JSON(http.StatusBadRequest, api.Error("only users can submit comments; authenticate as a user"))
			return
		}

		c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
		return
	}

	comment = in.Model()
	comment.ObjectID = objectID
	comment.ObjectType = objectType

	if err = s.store.CreateComment(ctx, comment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create comment"))
		return
	}

	if out, err = api.NewComment(comment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process new comment"))
		return
	}

	htmx.TriggerCreateEvent(c, htmx.HTMXComment)
	c.JSON(http.StatusCreated, out)
}

func (s *Server) UpdateComment(c *gin.Context) {
	var (
		err        error
		tx         txn.Txn
		userID     ulid.ULID
		objectID   ulid.ULID
		objectType enum.ContentType
		commentID  ulid.ULID
		in         *api.Comment
		comment    *models.Comment
		out        *api.Comment
	)
	ctx, span, spanEnd := newSpan(c, "api.updateComment")
	defer func() { spanEnd("updated comment", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	// Parse the object type from the middleware parameters
	if objectType, err = enum.ParseContentType(c.GetString("ctype")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object type not found"))
		return
	}

	// Parse the object ID and type from the URL parameters
	if objectID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Object, objectID))

	// Parse the comment ID from the URL parameters
	if commentID, err = ulid.Parse(c.Param("commentID")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("comment not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Comment, commentID))

	// Bind the request body to the comment input
	in = &api.Comment{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse comment data"))
		return
	}

	// Validate the comment input
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Get the userID from the auth claims
	if userID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		if errors.Is(err, errors.ErrWrongSubjectType) {
			c.JSON(http.StatusBadRequest, api.Error("only users can update comments; authenticate as a user"))
			return
		}

		c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
		return
	}

	// Start a transaction to update the comment
	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update comment"))
		return
	}
	defer tx.Rollback()

	// Retrieve the comment from the database
	if comment, err = tx.RetrieveComment(commentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("comment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve comment"))
		return
	}

	// Check that the comment is associated with the object
	if comment.ObjectID.Compare(objectID) != 0 || comment.ObjectType != objectType {
		c.JSON(http.StatusNotFound, api.Error("cannot find comment for the specified object"))
		return
	}

	// Only the comment author can update the comment
	if comment.UserID.Compare(userID) != 0 {
		c.JSON(http.StatusForbidden, api.Error("you are not authorized to update this comment"))
		return
	}

	// Update the comment in the database
	updated := in.Model()
	comment.Content = updated.Content

	if err = tx.UpdateComment(comment); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("comment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update comment"))
		return
	}

	if out, err = api.NewComment(comment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated comment"))
		return
	}

	htmx.TriggerUpdateEvent(c, htmx.HTMXComment)
	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteComment(c *gin.Context) {
	var (
		err        error
		userID     ulid.ULID
		objectID   ulid.ULID
		objectType enum.ContentType
		commentID  ulid.ULID
		tx         txn.Txn
		comment    *models.Comment
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteComment")
	defer func() { spanEnd("deleted comment", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	// Parse the object type from the middleware parameters
	if objectType, err = enum.ParseContentType(c.GetString("ctype")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object type not found"))
		return
	}

	// Parse the object ID and type from the URL parameters
	if objectID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("object not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Object, objectID))

	// Parse the comment ID from the URL parameters
	if commentID, err = ulid.Parse(c.Param("commentID")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("comment not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Comment, commentID))

	// Get the userID from the auth claims
	if userID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		if errors.Is(err, errors.ErrWrongSubjectType) {
			c.JSON(http.StatusBadRequest, api.Error("only users can delete comments; authenticate as a user"))
			return
		}

		c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
		return
	}

	// Start a transaction to delete the comment
	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete comment"))
		return
	}
	defer tx.Rollback()

	// Retrieve the comment from the database
	if comment, err = tx.RetrieveComment(commentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("comment not found"))
			return
		}
	}

	// Check that the comment is associated with the object
	if comment.ObjectID.Compare(objectID) != 0 || comment.ObjectType != objectType {
		c.JSON(http.StatusNotFound, api.Error("cannot find comment for the specified object"))
		return
	}

	// Only the comment author can delete the comment
	if comment.UserID.Compare(userID) != 0 {
		c.JSON(http.StatusForbidden, api.Error("you are not authorized to delete this comment"))
		return
	}

	// Delete the comment from the database
	if err = tx.DeleteComment(commentID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete comment"))
		return
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete comment"))
		return
	}

	htmx.TriggerDeleteEvent(c, htmx.HTMXComment)
	c.Status(http.StatusNoContent)
}
