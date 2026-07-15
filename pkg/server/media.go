package server

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Media Routes
//=============================================================================

// ListMedia returns a paginated list of media.
func (s *Server) ListMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		in          *api.MediaListQuery
		out         []*models.Media
		queryFilter *filter.Filter
	)

	// Parse URL parameters from the input request.
	in = &api.MediaListQuery{}
	if err = c.ShouldBindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse media list query")
	}

	// Create a filter from the query parameters.
	queryFilter = in.Filter(DefaultListOrder)
	if in.ContentType != "" {
		queryFilter.Where("content_type", filter.Eq, in.ContentType)
	}
	if !in.CreatedBy.IsZero() {
		queryFilter.Where("created_by", filter.Eq, in.CreatedBy)
	}

	if out, err = s.store.ListMedia(ctx, queryFilter); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	c.JSON(http.StatusOK, api.NewMediaList(out, &in.PageQuery))
	return nil
}

// CreateMedia creates a new media object for a user.
func (s *Server) CreateMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		userID ulid.ULID
		in     *api.Media
		media  *models.Media
	)

	// Parse the input request.
	in = &api.Media{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse media data")
	}

	if err = in.Validate(c.Request.Method, ulid.Null); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "invalid media data")
	}

	if media, err = in.Model(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not deserialize request into model")
	}

	// TODO: support API key media creation
	if userID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not identify user for media creation")
	}
	media.CreatedBy = ulid.NullULID{ULID: userID, Valid: true}

	media.URI, err = s.blobs.Put(ctx, bytes.NewReader(media.Data()))
	if err != nil {
		switch {
		case errors.Is(err, errors.ErrAlreadyExists):
			return api.Error(http.StatusConflict, err, "this file was already uploaded")
		default:
			return api.Error(http.StatusInternalServerError, err, "could not store media file")
		}
	}

	if err = s.store.CreateMedia(ctx, media); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	c.JSON(http.StatusCreated, api.NewMedia(media))
	return nil
}

// RetrieveMedia returns a single media object by ID.
func (s *Server) RetrieveMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err  error
		id   ulid.ULID
		data []byte
		out  *models.Media
		rc   io.ReadCloser
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.store.RetrieveMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if rc, err = s.blobs.Get(ctx, out.URI); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not get media file")
	}
	defer rc.Close()

	if data, err = io.ReadAll(rc); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not read media file")
	}
	out.SetData(data)

	if !out.ValidChecksum() {
		return api.Error(http.StatusInternalServerError, errors.ErrInvalidChecksum, "invalid checksum")
	}

	c.JSON(http.StatusOK, api.NewMedia(out))
	return nil
}

// UpdateMedia updates an existing media object.
// TODO: it appears this is implemented as a PATCH endpoint, should ensure the route is PATCH, not PUT
func (s *Server) UpdateMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		in  *api.Media
		out *models.Media
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.Media{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse media data")
	}

	// NOTE: to ensure that normalization utilizes the ID field, we set it on the
	// input model before validating. This will override the ID field if specified by
	// the user without returning a readonly error.
	if err = in.Validate(c.Request.Method, id); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "invalid media data")
	}

	if out, err = s.store.RetrieveMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	// NOTE: normalization occurs in the Validate() method.
	// NOTE: update is PATCH, we only update the fields provided by the client.
	if in.Name != "" {
		out.Name = in.Name
	}
	if in.ContentType != "" {
		out.ContentType = in.ContentType
	}
	if in.Description != "" {
		out.Description = sql.NullString{String: in.Description, Valid: in.Description != ""}
	}

	if err = s.store.UpdateMedia(ctx, out); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	c.JSON(http.StatusOK, api.NewMedia(out))
	return nil
}

// DeleteMedia deletes a media object by ID.
func (s *Server) DeleteMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		id    ulid.ULID
		media *models.Media
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if media, err = s.store.RetrieveMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if err = s.store.DeleteMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if err = s.blobs.Delete(ctx, media.URI); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not delete media file")
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}
