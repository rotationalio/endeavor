package api

// Generation API types and conversions for storev2 generations.

import (
	"net/url"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation
//=============================================================================

// Generation is the API representation of a storev2 generation.
type Generation struct {
	DTO
	ReleaseID      ulid.ULID         `json:"release_id,omitzero"`
	ExperimentID   ulid.ULID         `json:"experiment_id,omitzero"`
	PrevID         ulid.ULID         `json:"prev_id,omitzero"`
	NextID         ulid.ULID         `json:"next_id,omitzero"`
	Title          string            `json:"title,omitzero"`
	Error          string            `json:"error,omitzero"`
	Context        NestedJSON        `json:"context,omitempty"`
	Prompt         []*Message        `json:"prompt,omitzero"`
	InputModality  modality.Modality `json:"input_modality,omitzero"`
	OutputModality modality.Modality `json:"output_modality,omitzero"`
	OutputText     string            `json:"output_text,omitzero"`
	Started        time.Time         `json:"started,omitzero"`
	Latency        *int64            `json:"latency,omitempty"`
	Invocations    *int64            `json:"invocations,omitempty"` // Number of inference calls.
	ToolCalls      *int64            `json:"tool_calls,omitempty"`  // Number of capability tool calls.
	InputTokens    *int64            `json:"input_tokens,omitempty"`
	OutputTokens   *int64            `json:"output_tokens,omitempty"`
	TotalTokens    *int64            `json:"total_tokens,omitempty"`
	TokenUsage     NestedJSON        `json:"token_usage,omitempty"`
	APICost        *float64          `json:"api_cost,omitempty"`
	EnergyCost     *float64          `json:"energy_cost,omitempty"`
	EnergyUsage    NestedJSON        `json:"energy_usage,omitempty"`

	// Associations
	Attachments []*Media    `json:"attachments,omitempty"`
	Examples    []*TestCase `json:"examples,omitempty"`
}

// TestCaseConvertRequest is the request body for converting a resource to a test case.
type TestCaseConvertRequest struct {
	FromInput bool      `json:"from_input,omitempty"`
	TaskID    ulid.ULID `json:"task_id,omitzero"`
	Name      string    `json:"name,omitempty"`
}

// SetGoldenExamplesRequest is the request body for setting golden examples for a list
// of test cases.
type SetGoldenExamplesRequest struct {
	TestCaseIDs []ulid.ULID `json:"test_case_ids"`
}

// GenerationList is the paginated list response for generations.
type GenerationList struct {
	Page         *paging.Page  `json:"page"`
	ExperimentID ulid.ULID     `json:"experiment_id,omitzero"`
	ReleaseID    ulid.ULID     `json:"release_id,omitzero"`
	Generations  []*Generation `json:"generations"`
}

// GenerationListQuery binds list query parameters for generations. Only one of
// experiment_id or release_id may be provided.
type GenerationListQuery struct {
	paging.PageQuery
	ExperimentID ulid.ULID `json:"experiment_id,omitzero" form:"experiment_id,parser=encoding.TextUnmarshaler"`
	ReleaseID    ulid.ULID `json:"release_id,omitzero" form:"release_id,parser=encoding.TextUnmarshaler"`
}

// NewGeneration converts a store generation into an API generation.
func NewGeneration(g *models.Generation) *Generation {
	if g == nil {
		return nil
	}

	out := &Generation{
		DTO:            DTO{ID: g.ID, Created: g.Created.Time(), Modified: g.Modified.Time()},
		ReleaseID:      ulidValue(g.ReleaseID),
		ExperimentID:   ulidValue(g.ExperimentID),
		Title:          stringValue(g.Title),
		Error:          stringValue(g.Error),
		Context:        jsonValue(g.Context),
		InputModality:  modalityValue(g.InputModality),
		OutputModality: modalityValue(g.OutputModality),
		OutputText:     stringValue(g.OutputText),
		Started:        g.Started.Time(),
		Latency:        int64Ptr(g.Latency),
		Invocations:    int64Ptr(g.Invocations),
		ToolCalls:      int64Ptr(g.ToolCalls),
		InputTokens:    int64Ptr(g.InputTokens),
		OutputTokens:   int64Ptr(g.OutputTokens),
		TotalTokens:    int64Ptr(g.TotalTokens),
		TokenUsage:     jsonValue(g.TokenUsage),
		APICost:        float64Ptr(g.APICost),
		EnergyCost:     float64Ptr(g.EnergyCost),
		EnergyUsage:    jsonValue(g.EnergyUsage),
	}

	out.Prompt, _ = UnmarshalMessages(g.Prompt)

	for _, example := range g.Examples {
		out.Examples = append(out.Examples, NewTestCase(example))
	}

	return out
}

// NewGenerationList builds a paginated generation list response.
func NewGenerationList(generations []*models.Generation, query *GenerationListQuery) *GenerationList {
	out := &GenerationList{
		Page:         paging.NewPage(&query.PageQuery),
		ExperimentID: query.ExperimentID,
		ReleaseID:    query.ReleaseID,
		Generations:  make([]*Generation, 0, len(generations)),
	}

	for _, g := range generations {
		if g == nil {
			continue
		}
		out.Generations = append(out.Generations, NewGeneration(g))
	}

	return out
}

// NewAttachments builds a list of attachments for a generation API response.
func NewAttachments(generation *models.Generation, baseURL *url.URL) []*Media {
	if generation == nil {
		return nil
	}

	out := make([]*Media, 0, len(generation.Attachments))
	for _, attachment := range generation.Attachments {
		out = append(out, NewMedia(attachment, baseURL))
	}

	return out
}

func (q *GenerationListQuery) Validate() (err error) {
	err = q.PageQuery.Validate()

	if !q.ExperimentID.IsZero() && !q.ReleaseID.IsZero() {
		err = errors.ValidationError(err, errors.OneOfTooMany("experiment_id", "release_id"))
	}

	return err
}

func (q *GenerationListQuery) Filter(order string) (filter *filter.Filter) {
	filter = q.PageQuery.Filter(order)
	switch {
	case !q.ExperimentID.IsZero():
		filter = filter.And("experiment_id", tidal.Eq, q.ExperimentID)
	case !q.ReleaseID.IsZero():
		filter = filter.And("release_id", tidal.Eq, q.ReleaseID)
	}

	return filter
}

func (g *Generation) URL(deleted bool) string {
	switch {
	case deleted && !g.ID.IsZero():
		return "/v2/generations/" + g.ID.String()
	case !g.ID.IsZero():
		return "/v2/generations/" + g.ID.String()
	default:
		return "#undef"
	}
}

// ExampleOf returns the test case that this generation is an example of. Generations
// can be golden examples for multiple test cases, but this helper returns the first
// one for consistency with the frontend.
func (g *Generation) ExampleOf() *TestCase {
	for _, example := range g.Examples {
		if !example.GoldenExample.IsZero() {
			return example
		}
	}
	return nil
}

func (t *TestCaseConvertRequest) Normalize() {
	t.Name = strings.TrimSpace(t.Name)
}

func (t *TestCaseConvertRequest) Validate() (err error) {
	t.Normalize()
	if t.TaskID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("task_id"))
	}

	return err
}

func (t *SetGoldenExamplesRequest) Validate() (err error) {
	for _, testCaseID := range t.TestCaseIDs {
		if testCaseID.IsZero() {
			err = errors.ValidationError(err, errors.IncorrectField("test_case_ids", "test case ID must be a non-zero ULID"))
		}
	}

	return err
}

//=============================================================================
// Generation Media
//=============================================================================

// TODO: generation media API models are intentionally deferred.
// We need the v2 media API merged first, then generation media should follow the
// same parent-relation helper pattern used by provider/models.
