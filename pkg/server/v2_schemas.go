package server

// JSON-only APIv2 schema routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Schema Handlers
//=============================================================================

// ListSchemas returns a paginated list of schemas.
func (s *Server) ListSchemas(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err error
		in  *api.SchemaListQuery
		f   *filter.Filter
		out []*models.Schema
	)

	in = &api.SchemaListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse schema list query")
	}

	f = in.Filter(DefaultListOrder)
	if in.MimeType != "" {
		f = f.Where("mime_type", filter.Eq, in.MimeType)
	}

	if out, err = s.storev2.ListSchemas(ctx, f); err != nil {
		return s.ReplyStoreError(err, "schema")
	}

	c.JSON(http.StatusOK, api.NewSchemaList(out, paging.NewPage(&in.PageQuery)))
	return nil
}

// CreateSchema creates a new schema.
func (s *Server) CreateSchema(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err    error
		in     *api.Schema
		schema *models.Schema
	)

	in = &api.Schema{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse schema data")
	}

	if err = in.Validate(true); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate schema data")
	}

	if schema, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process schema data")
	}

	if err = s.storev2.CreateSchema(ctx, schema); err != nil {
		return s.ReplyStoreError(err, "schema")
	}

	c.JSON(http.StatusCreated, api.NewSchema(schema))
	return nil
}

// RetrieveSchema returns a single schema by ID.
func (s *Server) RetrieveSchema(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		out *models.Schema
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.storev2.RetrieveSchema(ctx, id); err != nil {
		return s.ReplyStoreError(err, "schema")
	}

	c.JSON(http.StatusOK, api.NewSchema(out))
	return nil
}

// UpdateSchema updates an existing schema.
func (s *Server) UpdateSchema(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		id     ulid.ULID
		in     *api.Schema
		schema *models.Schema
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.Schema{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse schema data")
	}

	if herr = s.CheckIDMatch(id, in.ID); herr != nil {
		return herr
	}

	if err = in.Validate(false); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate schema data")
	}

	if schema, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process schema data")
	}

	if err = s.storev2.UpdateSchema(ctx, schema); err != nil {
		return s.ReplyStoreError(err, "schema")
	}

	c.JSON(http.StatusOK, api.NewSchema(schema))
	return nil
}

// DeleteSchema deletes a schema by ID.
func (s *Server) DeleteSchema(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.storev2.DeleteSchema(ctx, id); err != nil {
		return s.ReplyStoreError(err, "schema")
	}

	c.Status(http.StatusNoContent)
	return nil
}
