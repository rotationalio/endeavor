package server

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

func (s *Server) ListMediaV1(c *gin.Context) {
	var (
		err  error
		page *models.MediaPage
		in   *api.MediaListQuery
		out  *api.MediaList
	)
	ctx, _, spanEnd := newSpan(c, "api.listMedia")
	defer func() { spanEnd("listed media", err) }()

	in = &api.MediaListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse query"))
		return
	}

	if page, err = s.store.ListMedia(ctx, in.MediaCursor()); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list media"))
		return
	}

	if out, err = api.NewMediaList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process media list request"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) CreateMediaV1(c *gin.Context) {
	var (
		err    error
		in     *api.Media
		media  *models.Media
		userID ulid.ULID
	)
	ctx, _, spanEnd := newSpan(c, "api.createMedia")
	defer func() { spanEnd("created media", err) }()

	in = &api.Media{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse media data"))
		return
	}

	if err = in.Validate(true, false); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	if media, err = in.Model(); err != nil {
		c.Error(fmt.Errorf("could not deserialize request into model: %w", err))
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// TODO: support API key media creation
	if userID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not identify user for media creation"))
		return
	}
	media.CreatedBy = ulid.NullULID{ULID: userID, Valid: true}

	media.URI, err = s.blobs.Put(ctx, bytes.NewReader(media.Data()))
	if err != nil {
		c.Error(err)
		switch {
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("this file was already uploaded"))
		default:
			c.JSON(http.StatusInternalServerError, api.Error("could not store media file"))
		}
		return
	}

	if err = s.store.CreateMedia(ctx, media); err != nil {
		if delErr := s.blobs.Delete(ctx, media.URI); delErr != nil {
			rlog.ErrorAttrs(ctx, "could not delete orphan blob after create media failure",
				slog.Any("err", delErr),
				slog.String("media_uri", media.URI),
			)
		}

		switch {
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("media already exists"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not create media"))
		}
		return
	}

	c.JSON(http.StatusCreated, api.NewMedia(media))
}

func (s *Server) RetrieveMediaV1(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		media *models.Media
		data  []byte
		rc    io.ReadCloser
	)
	ctx, span, spanEnd := newSpan(c, "api.retrieveMedia")
	defer func() { spanEnd("retrieved media", err) }()

	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("media not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Media, id))

	if media, err = s.store.RetrieveMedia(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get media"))
		return
	}

	if rc, err = s.blobs.Get(ctx, media.URI); err != nil {
		c.Error(err)
		switch {
		case errors.Is(err, errors.ErrBlobNotFound):
			c.JSON(http.StatusNotFound, api.Error("media file not found"))
		default:
			c.JSON(http.StatusInternalServerError, api.Error("could not get media file"))
		}
		return
	}
	defer rc.Close()

	if data, err = io.ReadAll(rc); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not read media file"))
		return
	}
	media.SetData(data)

	if !media.ValidChecksum() {
		c.JSON(http.StatusInternalServerError, api.Error("invalid checksum"))
		return
	}

	c.JSON(http.StatusOK, api.NewMedia(media))
}

func (s *Server) UpdateMediaV1(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		in    *api.Media
		media *models.Media
	)
	ctx, span, spanEnd := newSpan(c, "api.updateMedia")
	defer func() { spanEnd("updated media", err) }()

	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("media not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Media, id))

	if media, err = s.store.RetrieveMedia(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get media"))
		return
	}

	in = &api.Media{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse media data"))
		return
	}

	// No [api.Media.File] on update. Only normalize when the client sent a name.
	if strings.TrimSpace(in.Name) != "" {
		in.ID = id
		media.Name = in.NormalizeFilename()
	}
	if in.ContentType != "" {
		media.ContentType = in.ContentType
	}
	if in.Description != "" {
		media.Description = sql.NullString{String: in.Description, Valid: in.Description != ""}
	}

	if err = s.store.UpdateMedia(ctx, media); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update media"))
		return
	}

	c.JSON(http.StatusOK, api.NewMedia(media))
}

func (s *Server) DeleteMediaV1(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		media *models.Media
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteMedia")
	defer func() { spanEnd("deleted media", err) }()

	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("media not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Media, id))

	if media, err = s.store.RetrieveMedia(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get media"))
		return
	}

	if err = s.store.DeleteMedia(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete media"))
		return
	}

	if err = s.blobs.Delete(ctx, media.URI); err != nil {
		rlog.ErrorAttrs(ctx, "could not delete blob after deleting media; orphan blob remains",
			slog.Any("err", err),
			slog.String("media_uri", media.URI),
		)
	}

	c.JSON(http.StatusNoContent, nil)
}
