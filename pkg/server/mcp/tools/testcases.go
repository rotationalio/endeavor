package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
)

// GetTestCaseInput identifies the test case to retrieve.
type GetTestCaseInput struct {
	Identifier string `json:"identifier" jsonschema:"Test case ULID."`
}

// ListTestCasesInput lists test cases. At most one of agent, task, or
// experiment may be used to narrow the list.
type ListTestCasesInput struct {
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
	tool := typedTool(CreateTestCaseToolName, "Create a test case, with an optional initial version.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: false},
		func(ctx context.Context, in api.TestCaseCreate) (*api.TestCase, error) {
			if in.ContextJSON != nil {
				return nil, NewToolError("context_json is available through the HTTP API; use context and context_type in MCP", nil).
					WithOutcome(OutcomeInvalidArgs).
					WithCategory(CategoryUnknownField).
					WithField("context_json")
			}
			out, err := operations.CreateTestCase(ctx, st, in)
			return out, safeOperationError("invalid create_test_case arguments", err)
		},
		nil,
	)
	tool.InputSchema = omitInputSchemaProperties(tool.InputSchema, "context_json")
	return tool
}

// GetTestCaseTool registers single test case retrieval by ULID.
func GetTestCaseTool(st *store.Store) Tool {
	return typedTool(GetTestCaseToolName, "Get one test case, with its latest version, by ULID.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in GetTestCaseInput) (*api.TestCase, error) {
			if in.Identifier == "" {
				return nil, NewToolError("identifier is required", nil).WithOutcome(OutcomeInvalidArgs)
			}
			out, err := operations.RetrieveTestCase(ctx, st, in.Identifier)
			return out, safeOperationError("unable to retrieve test case", err)
		},
		nil,
	)
}

// ListTestCasesTool registers test case listing with an optional selector and pagination.
func ListTestCasesTool(st *store.Store) Tool {
	return typedTool(ListTestCasesToolName, "List test cases with their latest version IDs.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListTestCasesInput) (any, error) {
			// List with paging and the optional selector.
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
