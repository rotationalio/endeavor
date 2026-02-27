package server

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListMedia(c *gin.Context) {
	var (
		err    error
		page   *models.MediaPage
		cursor *models.ULIDCursor
		in     *api.MediaListQuery
		out    *api.MediaList
	)

	in = &api.MediaListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse query"))
		return
	}

	if cursor, err = in.Cursor(); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse cursor"))
		return
	}

	if page, err = s.store.ListMedia(c.Request.Context(), in.MediaListFilters(), cursor); err != nil {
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

func (s *Server) CreateMedia(c *gin.Context) {
	var (
		err   error
		in    *api.Media
		media *models.Media
	)

	in = &api.Media{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse media data"))
		return
	}

	if in.File == nil {
		c.JSON(http.StatusBadRequest, api.Error("file is required"))
		return
	}

	if media, err = in.Model(); err != nil {
		c.Error(fmt.Errorf("could not deserialize request into model: %w", err))
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	media.BlobstoreID, err = s.blobstore.Put(c.Request.Context(), media.Data())
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not store media file"))
		return
	}

	if err = s.store.CreateMedia(c.Request.Context(), media); err != nil {
		if delErr := s.blobstore.Delete(c.Request.Context(), media.BlobstoreID); delErr != nil {
			log.Error().Err(delErr).Str("blobstore_id", media.BlobstoreID.String()).Msg("could not delete orphan blob after create media failure")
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

func (s *Server) RetrieveMedia(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		media *models.Media
		data  []byte
	)

	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("media not found"))
		return
	}

	if media, err = s.store.RetrieveMedia(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get media"))
		return
	}

	if data, err = s.blobstore.Get(c.Request.Context(), media.BlobstoreID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get media file"))
		return
	}
	media.SetData(data)

	if !media.ValidChecksum() {
		c.JSON(http.StatusInternalServerError, api.Error("invalid checksum"))
		return
	}

	c.JSON(http.StatusOK, api.NewMedia(media))
}

func (s *Server) UpdateMedia(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		in    *api.Media
		media *models.Media
	)

	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("media not found"))
		return
	}

	if media, err = s.store.RetrieveMedia(c.Request.Context(), id); err != nil {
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

	// Use [api.Media.Name] and [api.Media.ContentType] to update the media
	// since there will be no [api.Media.File] on this request.
	if in.Name != "" {
		media.Name = in.Name
	}
	if in.ContentType != "" {
		media.ContentType = in.ContentType
	}
	if in.Description != "" {
		media.Description = sql.NullString{String: in.Description, Valid: in.Description != ""}
	}

	if err = s.store.UpdateMedia(c.Request.Context(), media); err != nil {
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

func (s *Server) DeleteMedia(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		media *models.Media
	)

	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("media not found"))
		return
	}

	if media, err = s.store.RetrieveMedia(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get media"))
		return
	}

	if err = s.store.DeleteMedia(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("media not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete media"))
		return
	}

	if err = s.blobstore.Delete(c.Request.Context(), media.BlobstoreID); err != nil {
		log.Error().Err(err).Str("blobstore_id", media.BlobstoreID.String()).Msg("could not delete blob after DeleteMedia; orphan blob remains")
	}

	c.JSON(http.StatusNoContent, nil)
}
