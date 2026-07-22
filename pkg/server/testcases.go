package server

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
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

func (s *Server) DeleteTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

func (s *Server) DeleteTestCaseVersion(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}
