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
