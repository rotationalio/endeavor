package server

// JSON-only APIv2 license routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// License Handlers
//=============================================================================

// ListLicenses returns a paginated list of licenses.
func (s *Server) ListLicenses(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err error
		in  *api.LicenseListQuery
		out []*models.License
	)

	in = &api.LicenseListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse license list query")
	}

	if out, err = s.store.ListLicenses(ctx, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.License)
	}

	c.JSON(http.StatusOK, api.NewLicenseList(out, &in.PageQuery))
	return nil
}

// CreateLicense creates a new license.
// TODO: can users create licenses via the API? If not, this needs to be removed.
func (s *Server) CreateLicense(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err     error
		in      *api.License
		license *models.License
	)

	in = &api.License{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse license data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate license data")
	}

	if license, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process license data")
	}

	if err = s.store.CreateLicense(ctx, license); err != nil {
		return s.ReplyStoreError(err, resource.License)
	}

	c.JSON(http.StatusCreated, api.NewLicense(license))
	return nil
}

// RetrieveLicense returns a single license by ID.
func (s *Server) RetrieveLicense(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
		out *models.License
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.store.RetrieveLicense(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.License)
	}

	c.JSON(http.StatusOK, api.NewLicense(out))
	return nil
}

// UpdateLicense updates an existing license.
// TODO: can users update licenses via the API? If not, this needs to be removed.
func (s *Server) UpdateLicense(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		id      any
		in      *api.License
		license *models.License
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.License{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse license data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate license data")
	}

	if license, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process license data")
	}

	// TODO: need to update the CRUD parameters to accept any type of identifier.
	license.ID = id.(ulid.ULID)
	if err = s.store.UpdateLicense(ctx, license); err != nil {
		return s.ReplyStoreError(err, resource.License)
	}

	c.JSON(http.StatusOK, api.NewLicense(license))
	return nil
}

// DeleteLicense deletes a license by ID.
func (s *Server) DeleteLicense(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteLicense(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.License)
	}

	c.Status(http.StatusNoContent)
	return nil
}
