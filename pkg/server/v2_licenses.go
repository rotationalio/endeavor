package server

// JSON-only APIv2 license routes and handlers.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
)

//=============================================================================
// License Handlers
//=============================================================================

// ListLicenses returns a paginated list of licenses.
func (s *Server) ListLicenses(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.listLicenses")
	defer func() { spanEnd("listed licenses", err) }()

	query := &api.LicenseListQuery{}
	if !s.BindQuery(c, query, "could not parse license list query") {
		return
	}

	licenses, err := s.storev2.ListLicenses(ctx, query.Filter(DefaultListOrder))
	if err != nil {
		s.ReplyStoreError(c, err, "license already exists", "could not list licenses")
		return
	}

	c.JSON(http.StatusOK, api.NewLicenseList(licenses, &query.PageQuery))
}

// CreateLicense creates a new license.
func (s *Server) CreateLicense(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.createLicense")
	defer func() { spanEnd("created license", err) }()

	in := &api.License{}
	if !s.BindJSON(c, in, "could not parse license data") {
		return
	}
	if err = in.Validate(true); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	license, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process license data"))
		return
	}

	if err = s.storev2.CreateLicense(ctx, license); err != nil {
		s.ReplyStoreError(c, err, "license already exists", "could not create license")
		return
	}

	c.JSON(http.StatusCreated, api.NewLicense(license))
}

// RetrieveLicense returns a single license by ID.
func (s *Server) RetrieveLicense(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.retrieveLicense")
	defer func() { spanEnd("retrieved license", err) }()

	id, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	license, err := s.storev2.RetrieveLicense(ctx, id)
	if err != nil {
		s.ReplyStoreError(c, err, "license already exists", "could not retrieve license")
		return
	}

	c.JSON(http.StatusOK, api.NewLicense(license))
}

// UpdateLicense updates an existing license.
func (s *Server) UpdateLicense(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.updateLicense")
	defer func() { spanEnd("updated license", err) }()

	pathID, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	in := &api.License{}
	if !s.BindJSON(c, in, "could not parse license data") {
		return
	}
	if !s.CheckIDMatch(c, pathID, in.ID) {
		return
	}
	if err = in.Validate(false); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	license, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process license data"))
		return
	}

	if err = s.storev2.UpdateLicense(ctx, license); err != nil {
		s.ReplyStoreError(c, err, "license already exists", "could not update license")
		return
	}

	c.JSON(http.StatusOK, api.NewLicense(license))
}

// DeleteLicense deletes a license by ID.
func (s *Server) DeleteLicense(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.deleteLicense")
	defer func() { spanEnd("deleted license", err) }()

	id, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	if err = s.storev2.DeleteLicense(ctx, id); err != nil {
		s.ReplyStoreError(c, err, "license already exists", "could not delete license")
		return
	}

	c.Status(http.StatusNoContent)
}
