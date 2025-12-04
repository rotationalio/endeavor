package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListTestCases(c *gin.Context) {
	out, err := s.fetchTestCases(c)
	if err != nil {
		return
	}

	ctx := scene.New(c).WithAPIData(out)

	// The compact flag is used to conditionally render styles in the test case list.
	// For example, the card styling in the partial is not needed in all places where the test case list is rendered.
	compact := c.Query("compact") == "true"

	if compact {
		ctx["Compact"] = compact
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/list.html",
		HTMLData: ctx,
	})
}

func (s *Server) PreviewTestCases(c *gin.Context) {
	out, err := s.fetchTestCases(c)
	if err != nil {
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/preview.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) fetchTestCases(c *gin.Context) (out *api.TestCaseList, err error) {
	var (
		in     *api.TestCaseListQuery
		taskID ulid.ULID
		cursor *models.ULIDCursor
		page   *models.TestCasePage
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Parse the URL parameters from the input request
	in = &api.TestCaseListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse test case list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of test cases from the store
	if page, err = s.store.ListTestCases(c.Request.Context(), taskID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list test cases"))
		return
	}

	// Convert the test case page to an API response
	if out, err = api.NewTestCaseList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process test case list request"))
		return
	}

	return out, nil
}

func (s *Server) CreateTestCase(c *gin.Context) {
	var (
		err      error
		in       *api.TestCase
		out      *api.TestCase
		task     *models.Task
		taskID   ulid.ULID
		testCase *models.TestCase
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Bind the request body to the test case model
	in = &api.TestCase{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse test case data"))
		return
	}

	// Retrieve the parent task details
	if task, err = s.store.RetrieveTask(c.Request.Context(), taskID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}

		c.JSON(http.StatusInternalServerError, api.Error("could not create test case"))
		return
	}

	// Set input type if not provided
	if in.InputType == enum.MimeTypeUnknown {
		in.InputType = task.InputType
	}

	// Set output type if not provided
	if in.OutputType == enum.MimeTypeUnknown {
		in.OutputType = task.OutputType
	}

	// Generate a name if not provided
	if in.Name == "" {
		in.Name = fmt.Sprintf("Test Case %d", task.CountTestCases()+1)
	}

	// Validate the test case input
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API test case to a store model
	if testCase, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert test case data"))
		return
	}
	testCase.TaskID = taskID

	if err = s.store.CreateTestCase(c.Request.Context(), testCase); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create test case"))
		return
	}

	// If this is an HTMX request, trigger the test case update event
	if htmx.TriggerCreateEvent(c, htmx.HTMXTestCase) {
		return
	}

	// Convert the created test case back to API format for response
	if out, err = api.NewTestCase(testCase); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error(err))
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) GetTestCase(c *gin.Context) {
	out, err := s.fetchTestCase(c)
	if err != nil {
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) EditTestCase(c *gin.Context) {
	out, err := s.fetchTestCase(c)
	if err != nil {
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/forms/edit.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) fetchTestCase(c *gin.Context) (out *api.TestCase, err error) {
	var (
		id       ulid.ULID
		testCase *models.TestCase
	)

	// Parse the test case ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("test case not found"))
		return
	}

	// Fetch the test case from the store
	if testCase, err = s.store.RetrieveTestCase(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("test case not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve test case"))
		return
	}

	// Convert the test case to API format for response
	if out, err = api.NewTestCase(testCase); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process test case data"))
		return
	}

	// Return the appropriate HTML view.
	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "test case", testCase.Name, "/v1/testcases/"+id.String())
		return
	}

	return out, nil
}

func (s *Server) UpdateTestCase(c *gin.Context) {
	var (
		err      error
		id       ulid.ULID
		in       *api.TestCase
		testCase *models.TestCase
		out      *api.TestCase
	)

	// Parse the test case ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("test case not found"))
		return
	}

	// Bind the request body to the test case model
	in = &api.TestCase{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse test case data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the test case input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API test case to a store model
	in.ID = id
	if testCase, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert test case data"))
		return
	}

	// Update the test case in the store
	if err = s.store.UpdateTestCase(c.Request.Context(), testCase); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("test case not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update test case"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerUpdateEvent(c, htmx.HTMXTestCase) {
		return
	}

	// Convert the updated test case back to API format for response
	if out, err = api.NewTestCase(testCase); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated test case"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteTestCase(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the test case ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("test case not found"))
		return
	}

	// Delete the test case from the store
	if err = s.store.DeleteTestCase(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("test case not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete test case"))
		return
	}

	if htmx.TriggerDeleteEvent(c, htmx.HTMXTestCase) {
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (s *Server) PreviewTestCase(c *gin.Context) {
	var (
		id       ulid.ULID
		testCase *models.TestCase
		in       *api.PromptPreviewRequest
		out      *api.RenderedPrompt
		err      error
	)

	// Parse the test case ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("test case not found"))
		return
	}

	// Parse the request body
	in = &api.PromptPreviewRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse prompt preview request"))
		return
	}

	// Validate the request
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the test case from the store
	if testCase, err = s.store.RetrieveTestCase(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("test case not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve test case"))
		return
	}

	// Generate the prompt preview
	out = &api.RenderedPrompt{}
	if out.Prompts, err = in.Prompts.Render(testCase.InputContext); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// TODO: Return HTMX response if needed
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/rendered.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) DownloadTestCases(c *gin.Context) {
	var (
		err       error
		taskID    ulid.ULID
		task      *models.Task
		page      *models.TestCasePage
		format    string
		fileName  string
		tx        txn.Txn
		testCases *api.TestCaseList
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Get the format type from the query parameters
	if format = c.DefaultQuery("format", "json"); format != "json" && format != "csv" {
		c.JSON(http.StatusBadRequest, api.Error("invalid format type, expected json or csv"))
		return
	}

	// Start a read-only transaction to retrieve the task and its test cases
	if tx, err = s.store.Begin(c.Request.Context(), &sql.TxOptions{ReadOnly: true}); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not download test cases"))
		return
	}
	defer tx.Rollback()

	// Retrieve the parent task details
	if task, err = tx.RetrieveTask(taskID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}

		c.JSON(http.StatusInternalServerError, api.Error("could not download test cases"))
		return
	}

	// Retrieve test cases for download
	if page, err = tx.ListTestCases(taskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not download test cases"))
		return
	}
	tx.Commit()

	// Convert test cases to API format
	if testCases, err = api.NewTestCaseList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process test case data"))
		return
	}

	// Set the file name for the download
	fileName = fmt.Sprintf("%s_test_cases.%s", task.Slug, format)

	// Return the test cases in the requested format
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	if format == "json" {
		c.Header("Content-Type", "application/json")
		c.JSON(http.StatusOK, testCases.TestCases)
	} else {
		c.Header("Content-Type", "text/csv")
		testCases.WriteCSV(c.Writer)
	}
}

func (s *Server) UploadTestCases(c *gin.Context) {
	var (
		err    error
		taskID ulid.ULID
		tx     txn.Txn
		in     []*api.TestCase
		out    []*api.TestCase
		file   *multipart.FileHeader
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Process the uploaded file
	if file, err = c.FormFile("file"); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("could not process uploaded file"))
		return
	}

	fileName := file.Filename
	switch {
	case strings.HasSuffix(fileName, ".json"):
		if in, err = s.readJSONTestCases(file); err != nil {
			c.JSON(http.StatusUnprocessableEntity, api.Error(err))
			return
		}
	case strings.HasSuffix(fileName, ".csv"):
		if in, err = s.readCSVTestCases(file); err != nil {
			c.JSON(http.StatusUnprocessableEntity, api.Error(err))
			return
		}
	default:
		c.JSON(http.StatusBadRequest, api.Error("unsupported file type, expected application/json or text/csv"))
		return
	}

	// Validate the test cases
	for i, tc := range in {
		if err = tc.Validate(true); err != nil {
			c.JSON(http.StatusUnprocessableEntity, api.Error(fmt.Errorf("test case %d: %w", i+1, err)))
			return
		}
	}

	// Start a read-write transaction to upload test cases
	if tx, err = s.store.Begin(c.Request.Context(), nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not upload test cases"))
		return
	}
	defer tx.Rollback()

	// Create each test case in the store
	out = make([]*api.TestCase, 0, len(in))
	for _, tc := range in {
		var testCase *models.TestCase
		if testCase, err = tc.Model(); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not convert test case data"))
			return
		}
		testCase.TaskID = taskID

		if err = tx.CreateTestCase(testCase); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not create test case"))
			return
		}

		var created *api.TestCase
		if created, err = api.NewTestCase(testCase); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process created test case"))
			return
		}
		out = append(out, created)
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not upload test cases"))
		return
	}

	// If this is an HTMX request, trigger the test case update event
	if htmx.TriggerCreateEvent(c, htmx.HTMXTestCase) {
		return
	}

	c.JSON(http.StatusCreated, out)
}

// Read test cases from a JSON file
func (s *Server) readJSONTestCases(file *multipart.FileHeader) (testCases []*api.TestCase, err error) {
	var f multipart.File
	if f, err = file.Open(); err != nil {
		return nil, err
	}
	defer f.Close()

	decoder := json.NewDecoder(f)
	if err = decoder.Decode(&testCases); err != nil {
		return nil, err
	}

	for _, tc := range testCases {
		// These fields are readonly
		tc.ID = ulid.Null
	}
	return testCases, nil
}

// Read test cases from a CSV file
func (s *Server) readCSVTestCases(file *multipart.FileHeader) (testCases []*api.TestCase, err error) {
	var f multipart.File
	if f, err = file.Open(); err != nil {
		return nil, err
	}
	defer f.Close()

	t := &api.TestCaseList{}
	if err = t.ReadCSV(f); err != nil {
		return nil, err
	}
	return t.TestCases, nil
}
