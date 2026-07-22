package server

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

func (s *Server) CreateTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

func (s *Server) RetrieveTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

const (
	testcaseVersionDetailTemplate = "todo"
)

// Retrieves the test case version by testcase ID and version number. Can alternatively
// specify the string "latest" instead of a version number to get the most recent version.
func (s *Server) RetrieveTestCaseVersion(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		testcaseID ulid.ULID
		versionNum int
		version    *models.TestCaseVersion
		out        *api.TestCaseVersion
	)

	if testcaseID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if versionParam := c.Param("version"); versionParam == "latest" {
		if version, err = s.store.RetrieveLatestTestCaseVersion(ctx, testcaseID); err != nil {
			return s.ReplyStoreError(err, resource.TestCaseVersion)
		}
	} else if versionParam == "" {
		return api.Error(http.StatusNotFound, errors.ErrNotFound, "missing version parameter")
	} else {
		if versionNum, err = strconv.Atoi(versionParam); err != nil {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "unknown version number")
		}
		if version, err = s.store.RetrieveVersionForTestCase(ctx, testcaseID, versionNum); err != nil {
			return s.ReplyStoreError(err, resource.TestCaseVersion)
		}
	}

	out = api.NewTestCaseVersion(version)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: testcaseVersionDetailTemplate,
		HTMLData: scene.New(c).WithAPIData(out),
	})

	return nil
}

func (s *Server) UpdateTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

// Deletes the test case and all associated test case versions.
func (s *Server) DeleteTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id  ulid.ULID
		err error
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteTestCase(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.TestCase)
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXTestCase) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

// Deletes the test case version but not the test case itself. Can optionally specify
// "latest" instead of a version number to delete the latest version.
func (s *Server) DeleteTestCaseVersion(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		testcaseID ulid.ULID
		versionNum int
		version    *models.TestCaseVersion
	)

	versionParam := c.Param("version")
	if testcaseID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if versionParam == "" {
		return api.Error(http.StatusNotFound, errors.ErrNotFound, "missing version parameter")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Retrieve the latest version from the database or a specific version number.
		// We need to fetch the ID of the test case version to delete it.
		// NOTE: this can probaby be made more efficient with a single query, but this
		// is not a high performance endpoint and the store does not need to support it.
		if versionParam == "latest" {
			if version, err = s.store.RetrieveLatestTestCaseVersion(ctx, testcaseID); err != nil {
				return err
			}
		} else {
			if versionNum, err = strconv.Atoi(versionParam); err != nil {
				return api.Error(http.StatusNotFound, errors.ErrNotFound, "unknown version number")
			}
			if version, err = s.store.RetrieveVersionForTestCase(ctx, testcaseID, versionNum); err != nil {
				return err
			}
		}

		_, err = tx.DeleteTestCaseVersion(version.ID)
		return err
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.TestCaseVersion)
		}
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXTestCaseVersion) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}
