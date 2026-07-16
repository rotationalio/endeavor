package server

// JSON-only APIv2 schema routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal/filter"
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

	if out, err = s.store.ListSchemas(ctx, f); err != nil {
		return s.ReplyStoreError(err, resource.Schema)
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

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate schema data")
	}

	if schema, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process schema data")
	}

	if err = s.store.CreateSchema(ctx, schema); err != nil {
		return s.ReplyStoreError(err, resource.Schema)
	}

	c.JSON(http.StatusCreated, api.NewSchema(schema))
	return nil
}

// RetrieveSchema returns a single schema by ID.
func (s *Server) RetrieveSchema(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
		out *models.Schema
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.store.RetrieveSchema(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Schema)
	}

	c.JSON(http.StatusOK, api.NewSchema(out))
	return nil
}

// UpdateSchema updates an existing schema.
func (s *Server) UpdateSchema(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		id     any
		in     *api.Schema
		schema *models.Schema
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.Schema{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse schema data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate schema data")
	}

	if schema, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process schema data")
	}

	schema.SetIdentifier(id)
	if err = s.store.UpdateSchema(ctx, schema); err != nil {
		return s.ReplyStoreError(err, resource.Schema)
	}

	c.JSON(http.StatusOK, api.NewSchema(schema))
	return nil
}

// DeleteSchema deletes a schema by ID.
func (s *Server) DeleteSchema(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteSchema(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Schema)
	}

	c.Status(http.StatusNoContent)
	return nil
}
