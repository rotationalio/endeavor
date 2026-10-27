package server

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/requisition"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	testcasesListTemplate   = "studio/testcases/partials/list.html"
	testcasesGoldenTemplate = "studio/testcases/forms/golden_example.html"
)

// List test cases implements the global list testcases endpoint that can be filtered
// by agent ID, task ID, and experiment ID using query parameters.
func (s *Server) ListTestCases(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		// List the test cases.
		var out *api.TestCaseList
		if out, herr = s.listTestCases(ctx, c, nil); herr != nil {
			return herr
		}

		if htmlName == testcasesListTemplate {
			if herr = s.ensureLatestTestCaseVersions(ctx, out); herr != nil {
				return herr
			}
		}

		htmlData := scene.New(c).WithAPIData(out)
		if htmlName == testcasesGoldenTemplate {
			if generationID, err := ulid.Parse(c.Query("generation_id")); err == nil && !generationID.IsZero() {
				for _, tc := range out.TestCases {
					if tc != nil && tc.GoldenExample.Equals(generationID) {
						tc.HasGolden = true
						out.HasGolden = true
					}
				}
			}
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: htmlData,
		})
		return nil
	}
}

// List test cases specifically for an agent (no other filters are allowed).
func (s *Server) ListAgentTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	agentID := c.Param("id")
	// Set the agent parameter from the URL path parameters,
	fn := func(in *api.TestCaseListQuery) *api.TestCaseListQuery {
		in.Agent = agentID
		return in
	}

	// List the test cases.
	var out *api.TestCaseList
	if out, herr = s.listTestCases(ctx, c, fn); herr != nil {
		return herr
	}

	if herr = s.ensureLatestTestCaseVersions(ctx, out); herr != nil {
		return herr
	}

	// Pass the export filter to the template.
	data := scene.New(c).WithAPIData(out)
	data["ExportName"] = "agent"
	data["ExportValue"] = agentID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/list.html",
		HTMLData: data,
	})
	return nil
}

// List test cases specifically for a task (no other filters are allowed).
func (s *Server) ListTaskTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	// Set the agent parameter from the URL path parameters,
	taskID := c.Param("id")
	fn := func(in *api.TestCaseListQuery) *api.TestCaseListQuery {
		in.Task = taskID
		return in
	}

	// List the test cases.
	var out *api.TestCaseList
	if out, herr = s.listTestCases(ctx, c, fn); herr != nil {
		return herr
	}

	// Pass the export filter to the template.
	data := scene.New(c).WithAPIData(out)
	data["ExportName"] = "task"
	data["ExportValue"] = taskID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/list.html",
		HTMLData: data,
	})
	return nil
}

// ListTaskTestCasesOptions returns the test case list HTML used by the experiment draft
// prompt preview dropdown (select + preview content mount).
func (s *Server) ListTaskTestCasesOptions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	fn := func(in *api.TestCaseListQuery) *api.TestCaseListQuery {
		in.Task = c.Param("id")
		return in
	}

	var out *api.TestCaseList
	if out, herr = s.listTestCases(ctx, c, fn); herr != nil {
		return herr
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/preview.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// SelectTaskTestCases returns the test case list HTML used by the task test case select modal.
func (s *Server) SelectTaskTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err                 error
		in                  *api.TestCaseListQuery
		testcases           []*models.TestCase
		experimentTestCases []*models.ExperimentTestCase
		experimentID        ulid.ULID
		out                 *api.TestCaseList
	)

	in = &api.TestCaseListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case list query")
	}
	in.Task = c.Param("id")

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate test case list query")
	}

	taskParam, ok := in.TaskParam("task_")
	if !ok {
		return api.Error(http.StatusBadRequest, nil, "task id is required")
	}

	experiment := c.Query("experiment")
	if experiment != "" {
		if experimentID, err = ulid.Parse(experiment); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse experiment ID")
		}
	}

	query := in.Filter(DefaultListOrder)
	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		var cursor tidal.Cursor[*models.TestCase]
		if cursor, err = tx.ListTestCasesForTask(taskParam, query, in.ContextType, in.InputModality); err != nil {
			return err
		}
		defer cursor.CloseRows()

		if testcases, err = cursor.List(); err != nil {
			return err
		}

		for _, testCase := range testcases {
			if testCase.Latest, err = tx.RetrieveLatestTestCaseVersion(testCase.ID); err != nil {
				return err
			}
		}

		if err = tx.PopulateTestCaseVersions(testcases); err != nil {
			return err
		}

		if experiment != "" {
			if experimentTestCases, err = tx.MaterializeExperimentTestCases(filter.Where("experiment_id", filter.Eq, experimentID)); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.TestCase)
	}

	out = api.NewTestCaseList(testcases, &in.PageQuery)
	attachTestCaseVersionDetails(out, testcases)

	data := scene.New(c).WithAPIData(out)

	// Mark which versions are already on the experiment.
	if experiment != "" {
		if len(experimentTestCases) == 0 {
			data["DefaultSelectAll"] = true
			markLatestTestCaseVersionsSelected(out)
		} else {
			selected := make(map[ulid.ULID]bool, len(experimentTestCases))
			for _, etc := range experimentTestCases {
				if etc != nil {
					selected[etc.TestCaseVersionID] = true
				}
			}
			markTestCaseVersionsSelected(out, selected)
		}

		data["ExperimentID"] = experimentID
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/select.html",
		HTMLData: data,
	})
	return nil
}

// ensureLatestTestCaseVersions attaches the latest version to each test case when
// missing so the list table can show Version, Created, and the expand toggle.
func (s *Server) ensureLatestTestCaseVersions(ctx context.Context, out *api.TestCaseList) *errors.HTTPError {
	if out == nil {
		return nil
	}

	for _, tc := range out.TestCases {
		if tc == nil || tc.Latest != nil {
			continue
		}

		version, err := s.store.RetrieveLatestTestCaseVersion(ctx, tc.ID)
		if err != nil {
			if errors.Is(err, tidal.ErrNotFound) {
				continue
			}
			return s.ReplyStoreError(err, resource.TestCaseVersion)
		}
		tc.Latest = api.NewTestCaseVersion(version)
	}
	return nil
}

// attachTestCaseVersionDetails copies full model versions onto the API list for HTMX select UI.
func attachTestCaseVersionDetails(out *api.TestCaseList, testcases []*models.TestCase) {
	if out == nil {
		return
	}
	for i, tc := range out.TestCases {
		if tc == nil || i >= len(testcases) || testcases[i] == nil {
			continue
		}
		versions := testcases[i].Versions
		tc.VersionDetails = make([]*api.TestCaseVersion, 0, len(versions))
		for _, version := range versions {
			if version == nil {
				continue
			}
			tc.VersionDetails = append(tc.VersionDetails, api.NewTestCaseVersion(version))
		}
	}
}

func markLatestTestCaseVersionsSelected(out *api.TestCaseList) {
	if out == nil {
		return
	}
	for _, tc := range out.TestCases {
		if tc == nil || tc.Latest == nil {
			continue
		}
		count := 0
		for _, version := range tc.VersionDetails {
			if version == nil {
				continue
			}
			version.Selected = version.ID.Equals(tc.Latest.ID)
			if version.Selected {
				count++
			}
		}
		tc.SelectedCount = count
	}
}

func markTestCaseVersionsSelected(out *api.TestCaseList, selected map[ulid.ULID]bool) {
	if out == nil {
		return
	}
	for _, tc := range out.TestCases {
		if tc == nil {
			continue
		}
		count := 0
		for _, version := range tc.VersionDetails {
			if version == nil {
				continue
			}
			version.Selected = selected[version.ID]
			if version.Selected {
				count++
			}
		}
		tc.SelectedCount = count
	}
}

// List test cases specifically for an experiment (no other filters are allowed).
func (s *Server) ListExperimentTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	experimentID := c.Param("id")
	// Set the agent parameter from the URL path parameters,
	fn := func(in *api.TestCaseListQuery) *api.TestCaseListQuery {
		in.Experiment = experimentID
		return in
	}

	// List the test cases.
	var out *api.TestCaseList
	if out, herr = s.listTestCases(ctx, c, fn); herr != nil {
		return herr
	}

	// Pass the export filter to the template.
	data := scene.New(c).WithAPIData(out)
	data["ExportName"] = "experiment"
	data["ExportValue"] = experimentID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/list.html",
		HTMLData: data,
	})
	return nil
}

// Common handler for listing test cases.
func (s *Server) listTestCases(ctx context.Context, c *gin.Context, fn func(*api.TestCaseListQuery) *api.TestCaseListQuery) (out *api.TestCaseList, herr *errors.HTTPError) {
	var (
		err       error
		in        *api.TestCaseListQuery
		query     *filter.Filter
		testcases []*models.TestCase
	)
	// Parse the query parameters.
	in = &api.TestCaseListQuery{}
	if err = c.BindQuery(in); err != nil {
		return nil, api.Error(http.StatusBadRequest, err, "could not parse test case list query")
	}

	// Apply the function to the query parameters.
	if fn != nil {
		in = fn(in)
	}

	// Validate the query parameters.
	if err = in.Validate(); err != nil {
		return nil, api.Error(http.StatusUnprocessableEntity, err, "could not validate test case list query")
	}

	// Execute the query for the test cases, joining on the associated type if necessary.
	query = in.Filter(DefaultListOrder)
	if param, ok := in.AgentParam("agent_"); ok {
		if testcases, err = s.store.ListTestCasesForAgent(ctx, param, query); err != nil {
			return nil, s.ReplyStoreError(err, resource.TestCase)
		}
	} else if param, ok := in.TaskParam("task_"); ok {
		if testcases, err = s.store.ListTestCasesForTask(ctx, param, query, in.ContextType, in.InputModality); err != nil {
			return nil, s.ReplyStoreError(err, resource.TestCase)
		}
	} else if param, ok := in.ExperimentParam("experiment_"); ok {
		if testcases, err = s.store.ListTestCasesForExperiment(ctx, param, query); err != nil {
			return nil, s.ReplyStoreError(err, resource.TestCase)
		}
	} else {
		if testcases, err = s.store.ListTestCases(ctx, query); err != nil {
			return nil, s.ReplyStoreError(err, resource.TestCase)
		}
	}

	out = api.NewTestCaseList(testcases, &in.PageQuery)
	return out, nil

}

// Validate the test case form against the media in the database. This method returns
// api.Error if the attachments are not compatible with the input modality.
func (s *Server) validateTestCaseAttachments(tx *store.Txn, in *api.TestCaseForm) (tc *models.TestCase, tv *models.TestCaseVersion, err error) {
	if tc, tv, err = in.Models(); err != nil {
		return nil, nil, err
	}

	// Ensure the input modality is compatible with the attachments.
	allowed := in.InputModality
	missing := in.InputModality &^ modality.Text

	for _, attachment := range in.Attachments {
		var media *models.Media
		if media, err = tx.RetrieveMedia(attachment); err != nil {
			return nil, nil, err
		}

		modality := detectModality(media.ContentType)
		if allowed&modality == 0 {
			return nil, nil, api.Error(http.StatusUnprocessableEntity, errors.ErrAttachmentType, fmt.Sprintf("attachment is not compatible with input modality: %s", in.InputModality.String()))
		}
		missing &^= modality
	}

	if missing != 0 {
		return nil, nil, api.Error(http.StatusUnprocessableEntity, errors.ErrAttachmentType, fmt.Sprintf("no attachments provided for modalities: %s", missing.String()))
	}

	return tc, tv, nil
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
		if tc, tv, err = s.validateTestCaseAttachments(tx, in); err != nil {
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

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.TestCase)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewTestCase(tc))
	return nil
}

const (
	testcaseDetailTemplate        = "studio/testcases/partials/single.html"
	testcaseEditTemplate          = "studio/testcases/forms/edit.html"
	testcaseDeleteTemplate        = "components/modals/delete.html"
	testcaseVersionDetailTemplate = "studio/testcases/versions/single.html"
	testcaseVersionEditTemplate   = "studio/testcases/versions/edit.html"
	testcaseVersionsListTemplate  = "studio/testcases/versions/list.html"
)

// Retrieves the test case by ID and either renders a template or returns a JSON response.
// The test case also retrieves the latest version of the test case. All other versions
// should be retrieved via the RetrieveTestCaseVersion endpoint.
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

// ListTestCaseVersions returns older versions of a test case (excluding the latest)
// for inline expansion in the test cases table.
func (s *Server) ListTestCaseVersions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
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

	out = api.NewTestCase(testcase)

	summaries, err := s.store.ListTestCaseVersions(ctx, filter.Where("test_case_id", filter.Eq, id).OrderBy("-version"))
	if err != nil {
		return s.ReplyStoreError(err, resource.TestCaseVersion)
	}

	out.VersionDetails = make([]*api.TestCaseVersion, 0, len(summaries))
	for _, summary := range summaries {
		if summary == nil {
			continue
		}
		// Skip the latest version; it is already shown in the parent table row.
		if testcase.Latest != nil && summary.ID.Equals(testcase.Latest.ID) {
			continue
		}

		var full *models.TestCaseVersion
		if full, err = s.store.RetrieveTestCaseVersion(ctx, summary.ID); err != nil {
			return s.ReplyStoreError(err, resource.TestCaseVersion)
		}
		out.VersionDetails = append(out.VersionDetails, api.NewTestCaseVersion(full))
	}

	c.HTML(http.StatusOK, testcaseVersionsListTemplate, scene.New(c).WithAPIData(out))
	return nil
}

// Retrieves the test case version by testcase ID and version number. Can alternatively
// specify the string "latest" instead of a version number to get the most recent version.
func (s *Server) RetrieveTestCaseVersion(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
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
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

// Update TestCase is a single endpoint for both updating a test case and creating a
// new test case version where appropriate. If only the test case name, description,
// etc. is being updated, a new version is not created. If the test case version has
// changed w.r.t the latest version, a new version is created.
//
// This endpoint uses the TestCaseForm for input and returns the test case detail.
func (s *Server) UpdateTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		in  *api.TestCaseForm
		tc  *models.TestCase
		tv  *models.TestCaseVersion
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.TestCaseForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case form data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate test case form data")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if tc, tv, err = s.validateTestCaseAttachments(tx, in); err != nil {
			return err
		}

		// Ensure the model IDs are set from the URL parameters.
		tc.ID = id
		tv.TestCaseID = id

		// Update the test case.
		if err = tx.UpdateTestCase(tc); err != nil {
			return err
		}

		// Retrieve the latest version of the test case for comparison.
		var latestVersion *models.TestCaseVersion
		if latestVersion, err = tx.RetrieveLatestTestCaseVersion(tc.ID); err != nil {
			return err
		}

		// If the test case version has changed, create a new version of the test case.
		if latestVersion.Changed(tv) {
			tv.Version = latestVersion.Version + 1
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

	// Handle HTMX requests as necessary.
	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.TestCase)
		return nil
	}

	c.JSON(http.StatusOK, api.NewTestCase(tc))
	return nil
}

// Mark a generation as a golden example for a test case. A test case can only have one
// golden example, so this endpoint will overwrite the previous golden example.
func (s *Server) UpdateGoldenExample(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		in  *api.GoldenExampleRequest
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.GoldenExampleRequest{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse golden example request")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		// Retrieve the test case for the update.
		var testCase *models.TestCase
		if testCase, err = tx.RetrieveTestCase(id); err != nil {
			return err
		}

		// Set the golden example for the test case.
		if in.GenerationID.IsZero() {
			testCase.GoldenExample = ulid.NullULID{}
		} else {
			testCase.GoldenExample = ulid.NullULID{ULID: in.GenerationID, Valid: true}
		}
		if err = tx.UpdateTestCase(testCase); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.TestCase)
		return nil
	}

	c.Status(http.StatusNoContent)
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
	if htmx.TriggerDeleteEvent(c, resource.TestCase) {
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
	if htmx.TriggerDeleteEvent(c, resource.TestCaseVersion) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

//=============================================================================
// TestCase Download and Upload
//=============================================================================

// Returns a zip file containing the latest version of each selected test case. The
// filter may be supplied as query parameters or as form fields, since browsers must
// post a native form to receive the file as a download.
func (s *Server) DownloadTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	if err := c.Request.ParseForm(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case download form")
	}

	req, err := requisition.ParseTestCaseRequisitionQuery(c.Request.Form)
	if err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case download query")
	}
	if err = req.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate test case download query")
	}

	svc := requisition.Open(s.store, s.blobs)
	crate, err := svc.RequisitionTestCases(ctx, req)
	if err != nil {
		return s.ReplyStoreError(err, resource.TestCase)
	}

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="testcases-%s.zip"`, time.Now().Format("20060102150405")))
	if err = crate.MarshalCrate(c.Writer); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not write test case crate")
	}
	return nil
}

// Uploads a zip file containing test case crates to the server, unpacking them
// into the database as new test cases, versions, and attachments. If task_id is
// supplied, each imported test case is also associated with that task.
func (s *Server) UploadTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		fh     *multipart.FileHeader
		f      multipart.File
		crate  *requisition.TestCaseCrate
		taskID ulid.ULID
		err    error
	)

	if taskIDString := c.PostForm("task_id"); taskIDString != "" {
		if taskID, err = ulid.Parse(taskIDString); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse task ID")
		}
	}

	if fh, err = c.FormFile("file"); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not find form file")
	}

	if f, err = fh.Open(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not open form file")
	}
	defer f.Close()

	if crate, err = requisition.UnmarshalCrate(f, fh.Size); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case crate")
	}

	svc := requisition.Open(s.store, s.blobs)
	if taskID.IsZero() {
		err = svc.ImportTestCases(ctx, crate)
	} else {
		err = svc.ImportTestCasesForTask(ctx, taskID, crate)
	}
	if err != nil {
		return s.ReplyStoreError(err, resource.TestCase)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.TestCase)
		return nil
	}

	c.JSON(http.StatusCreated, gin.H{"testcases": crate.Len()})
	return nil
}

// Update test case associations for an experiment.
func (s *Server) UpdateExperimentTestCases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		experimentID ulid.ULID
		experiment   *models.Experiment
	)

	// Parse the experiment from the URL path parameters.
	if experimentID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in := &api.TestCaseVersions{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case version IDs")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Retrieve the list of test case versions for the experiment.
		query := filter.New()
		query = query.Where("experiment_id", filter.Eq, experimentID)

		var cursor tidal.Cursor[*models.ExperimentTestCase]
		if cursor, err = tx.ListExperimentTestCases(query); err != nil {
			return err
		}
		defer cursor.CloseRows()

		var etcs []*models.ExperimentTestCase
		if etcs, err = cursor.List(); err != nil {
			return err
		}

		// Remove any test case versions that are not in the list.
		exists := make(map[ulid.ULID]bool)
		for _, etc := range etcs {
			exists[etc.TestCaseVersionID] = true

			if !slices.Contains(in.TestCaseVersionIDs, etc.TestCaseVersionID) {
				if _, err = tx.DeleteExperimentTestCase(etc.ExperimentID, etc.TestCaseVersionID); err != nil {
					return err
				}
			}
		}

		// Add any test case version that need to be associated.
		for _, id := range in.TestCaseVersionIDs {
			if !exists[id] {
				etc := &models.ExperimentTestCase{
					ExperimentID:      experimentID,
					TestCaseVersionID: id,
					Status:            status.Pending,
				}
				if _, err = tx.CreateExperimentTestCase(etc); err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
					return err
				}
			}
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

	if experiment, err = s.store.RetrieveExperiment(ctx, experimentID); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.SetTriggerEvent(c, resource.Experiment, htmx.HTMXEventUpdated)
		c.HTML(http.StatusOK, experimentStatusTemplate, api.NewExperiment(experiment).FormStatusView(api.FormSectionTestCases))
		return nil
	}

	c.Status(http.StatusNoContent)
	return nil
}

//============================================================================
// Prompt Rendering
//============================================================================

// Renders a prompt with the test case as the context for testing prompt templates and
// previewing their specific output. This endpoint selects the latest version of the
// test case to render the prompt with. Use PromptRenderTestCaseVersion to render a
// specific version of the test case.
func (s *Server) PromptRenderTestCase(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		testcaseID ulid.ULID
		version    *models.TestCaseVersion
	)

	if testcaseID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if version, err = s.store.RetrieveLatestTestCaseVersion(ctx, testcaseID); err != nil {
		return s.ReplyStoreError(err, resource.TestCaseVersion)
	}

	return promptRenderTestCase(ctx, c, version)
}

// Renders a prompt with the test case version as the context for testing prompt
// templating and previewing their specific output with this specific version of the
// test case. Note that the "latest" version is supported for this endpoint, but you
// can also just use the global test case render endpoint to render the latest version.
func (s *Server) PromptRenderTestCaseVersion(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		testcaseID ulid.ULID
		versionNum int
		version    *models.TestCaseVersion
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

	return promptRenderTestCase(ctx, c, version)
}

func promptRenderTestCase(_ context.Context, c *gin.Context, tc *models.TestCaseVersion) (herr *errors.HTTPError) {
	var (
		err   error
		in    *api.PromptRenderRequest
		input *task.Input
		msgs  prompts.Prompts
		out   *api.RenderedPrompt
	)

	in = &api.PromptRenderRequest{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse prompt render request")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate prompt render request")
	}

	// Generate the rendered prompt.
	if input, err = tc.Horizon(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not prepare test case context: test case is invalid")
	}

	if msgs, err = templates.Render(in.Horizon(), input.Context); err != nil {
		// We expect failed renders to be a part of the normal application flow when
		// the user is editing prompts, therefore we return a 200 OK response instead
		// of a 4XX error to the user.
		out = &api.RenderedPrompt{
			Error: err.Error(),
		}
	} else {
		out = api.NewRenderedPrompt(msgs, in.Renderer)
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/rendered.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}
