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

// Creates a new test case along with the first test case version using the supplied
// TestCaseForm data. The test case doesn't have to be associated with a task or an
// experiment, but if it is, then then the association is also created.
func (s *Server) CreateTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		in  *api.TestCaseForm
		tc  *models.TestCase
		tv  *models.TestCaseVersion
	)

	in = &api.TestCaseForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case form data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate test case form data")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if tc, tv, err = in.Models(); err != nil {
			return err
		}

		// Create the test case and its ID
		if _, err = tx.CreateTestCase(tc); err != nil {
			return err
		}

		// Associate the test case version with the newly created test case.
		tv.TestCaseID = tc.ID
		if _, err = tx.CreateTestCaseVersion(tv); err != nil {
			return err
		}

		// Handle any attachments on the version.
		for _, attachment := range in.Attachments {
			if _, err = tx.CreateTestCaseAttachment(&models.TestCaseAttachment{
				TestCaseVersionID: tv.ID,
				MediaID:           attachment,
			}); err != nil {
				return err
			}
		}

		// Handle any associations on create only
		if !in.TaskID.IsZero() {
			if _, err = tx.CreateTaskTestCase(&models.TaskTestCase{
				TaskID:     in.TaskID,
				TestCaseID: tc.ID,
			}); err != nil {
				return err
			}
		}

		// NOTE: associate the version with the experiment, not the whole test case.
		if !in.ExperimentID.IsZero() {
			if _, err = tx.CreateExperimentTestCase(&models.ExperimentTestCase{
				ExperimentID:      in.ExperimentID,
				TestCaseVersionID: tv.ID,
			}); err != nil {
				return err
			}
		}

		// Retrieve the test case to return to the frontend.
		if tc, err = tx.RetrieveTestCase(tc.ID); err != nil {
			return err
		}

		return nil
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.TestCase)
		}
	}

	// TODO: do we need to redirect or do other HTMX handling here?
	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, htmx.HTMXTestCase)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewTestCase(tc))
	return nil
}

const (
	testcaseDetailTemplate = "studio/testcases/partials/single.html"
	testcaseEditTemplate   = "studio/testcases/forms/edit.html"
	testcaseDeleteTemplate = "components/modals/delete.html"
)

// Retrieves the test case by ID and either renders a template or returns a JSON response.
func (s *Server) RetrieveTestCase(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err      error
			id       ulid.ULID
			testcase *models.TestCase
			out      *api.TestCase
		)

		if id, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}

		if testcase, err = s.store.RetrieveTestCase(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.TestCase)
		}

		// NOTE: the handling for the delete modal is handled the same way as edit.
		out = api.NewTestCase(testcase)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.TestCase, out.Title, out.URL()).WithAPIData(out),
		})
		return nil
	}
}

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
		HTMLName: "studio/testcases/versions/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})

	return nil
}

func (s *Server) UpdateTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		in  *api.TestCaseForm
	)

	in = &api.TestCaseForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case form data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate test case form data")
	}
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
