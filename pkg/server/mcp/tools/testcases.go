package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
)

// ListTestCasesInput retrieves one test case or lists test cases. At most one of
// agent, task, or experiment may be used to narrow the list.
type ListTestCasesInput struct {
	Identifier string `json:"identifier,omitempty" jsonschema:"Retrieve one test case by ULID."`
	Agent      string `json:"agent,omitempty" jsonschema:"List test cases for an agent ULID or slug."`
	Task       string `json:"task,omitempty" jsonschema:"List test cases for a task ULID or slug."`
	Experiment string `json:"experiment,omitempty" jsonschema:"List test cases for an experiment ULID or slug."`
	PageSize   int    `json:"page_size,omitempty" jsonschema:"Maximum number of test cases to return."`
	Offset     int    `json:"offset,omitempty" jsonschema:"Number of test cases to skip."`
	Compact    bool   `json:"compact,omitempty" jsonschema:"Return only the basic test case fields and latest version ID."`
}

// TestCaseSummary is the compact test case projection returned by list_test_cases.
type TestCaseSummary struct {
	ID              ulid.ULID `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	LatestVersionID ulid.ULID `json:"latest_version_id,omitzero"`
	LatestVersion   int       `json:"latest_version,omitzero"`
}

// TestCaseResults keeps full and compact list results in the same envelope.
type TestCaseResults[T any] struct {
	Page      *paging.Page `json:"page"`
	TestCases []T          `json:"testcases"`
}

// CreateTestCaseTool registers the API-backed test case create operation. The
// initial version is optional: omit the context and modality fields to create a
// test case with no versions.
func CreateTestCaseTool(st *store.Store) Tool {
	return typedTool(CreateTestCaseToolName, "Create a test case, with an optional initial version.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: false},
		func(ctx context.Context, in api.TestCaseCreate) (*api.TestCase, error) {
			form, err := in.Form()
			if err != nil {
				return nil, safeOperationError("invalid create_test_case arguments", err)
			}
			out, err := operations.CreateTestCase(ctx, st, *form)
			return out, safeOperationError("invalid create_test_case arguments", err)
		},
		nil,
	)
}

// ListTestCasesTool registers combined test case list and retrieve behavior.
func ListTestCasesTool(st *store.Store) Tool {
	return typedTool(ListTestCasesToolName, "List test cases with their latest version IDs, or retrieve one by identifier.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListTestCasesInput) (any, error) {
			// Retrieve a single test case if an identifier is specified.
			if in.Identifier != "" {
				if in.Agent != "" || in.Task != "" || in.Experiment != "" || in.PageSize != 0 || in.Offset != 0 {
					return nil, NewToolError("identifier cannot be combined with agent, task, experiment, or pagination", nil)
				}
				testCase, err := operations.RetrieveTestCase(ctx, st, in.Identifier)
				if err != nil {
					return nil, safeOperationError("unable to retrieve test case", err)
				}
				if in.Compact {
					return TestCaseResults[TestCaseSummary]{TestCases: []TestCaseSummary{testCaseSummary(testCase)}}, nil
				}
				return TestCaseResults[*api.TestCase]{TestCases: []*api.TestCase{testCase}}, nil
			}

			// Otherwise list with paging and the optional selector.
			query := &api.TestCaseListQuery{
				PageQuery:  paging.PageQuery{PageSize: in.PageSize, Offset: in.Offset},
				Agent:      in.Agent,
				Task:       in.Task,
				Experiment: in.Experiment,
			}
			testCases, err := operations.ListTestCases(ctx, st, query)
			if err != nil {
				return nil, safeOperationError("invalid list_test_cases arguments", err)
			}
			page := paging.NewPage(&query.PageQuery)
			if in.Compact {
				out := make([]TestCaseSummary, 0, len(testCases))
				for _, testCase := range testCases {
					out = append(out, testCaseSummary(testCase))
				}
				return TestCaseResults[TestCaseSummary]{Page: page, TestCases: out}, nil
			}
			return &api.TestCaseList{Page: page, TestCases: testCases}, nil
		},
		nil,
	)
}

// testCaseSummary constructs a compact projection from a test case.
func testCaseSummary(testCase *api.TestCase) TestCaseSummary {
	out := TestCaseSummary{ID: testCase.ID, Title: testCase.Title, Description: testCase.Description}
	if testCase.Latest != nil {
		out.LatestVersionID = testCase.Latest.ID
		out.LatestVersion = testCase.Latest.Version
	}
	return out
}
