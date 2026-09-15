package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation
//=============================================================================

// Generation is a persisted generation row.
type Generation struct {
	tidal.BaseModel
	ReleaseID      ulid.NullULID
	ExperimentID   ulid.NullULID
	Title          sql.NullString
	Error          sql.NullString
	Invocations    sql.NullInt64 // Number of inference calls in this generation.
	ToolCalls      sql.NullInt64 // Number of capability tool calls in this generation.
	Context        fields.NullJSONB
	Prompt         fields.NullJSONB
	Model          fields.NullJSONB
	InputModality  modality.NullModality
	OutputModality modality.NullModality
	OutputText     sql.NullString
	Started        fields.Timestamp
	Latency        sql.NullInt64
	InputTokens    sql.NullInt64
	OutputTokens   sql.NullInt64
	TotalTokens    sql.NullInt64
	TokenUsage     fields.NullJSONB
	APICost        sql.NullFloat64
	EnergyCost     sql.NullFloat64
	EnergyUsage    fields.NullJSONB

	// Attachments may be available on retrieval
	InputAttachments  []*Media
	OutputAttachments []*Media
	Examples          []*TestCase
}

var _ tidal.Model = (*Generation)(nil)
var _ tidal.Validator = (*Generation)(nil)

var generationFields = [24]string{
	"id",
	"release_id",
	"experiment_id",
	"title",
	"error",
	"invocations",
	"tool_calls",
	"context",
	"prompt",
	"model",
	"input_modality",
	"output_modality",
	"output_text",
	"started",
	"latency",
	"input_tokens",
	"output_tokens",
	"total_tokens",
	"token_usage",
	"api_cost",
	"energy_cost",
	"energy_usage",
	"created",
	"modified",
}

func (g *Generation) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&g.ID,
		&g.ReleaseID,
		&g.ExperimentID,
		&g.Title,
		&g.Error,
		&g.Invocations,
		&g.ToolCalls,
		&g.Context,
		&g.Prompt,
		&g.Model,
		&g.InputModality,
		&g.OutputModality,
		&g.OutputText,
		&g.Started,
		&g.Latency,
		&g.InputTokens,
		&g.OutputTokens,
		&g.TotalTokens,
		&g.TokenUsage,
		&g.APICost,
		&g.EnergyCost,
		&g.EnergyUsage,
		&g.Created,
		&g.Modified,
	)
}

func (g *Generation) Fields(_ tidal.Operation) []string {
	return generationFields[:]
}

func (g *Generation) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "title", Value: g.Title},
			{Name: "error", Value: g.Error},
			{Name: "invocations", Value: g.Invocations},
			{Name: "tool_calls", Value: g.ToolCalls},
			{Name: "context", Value: g.Context},
			{Name: "prompt", Value: g.Prompt},
			{Name: "model", Value: g.Model},
			{Name: "input_modality", Value: g.InputModality},
			{Name: "output_modality", Value: g.OutputModality},
			{Name: "output_text", Value: g.OutputText},
			{Name: "started", Value: g.Started},
			{Name: "latency", Value: g.Latency},
			{Name: "input_tokens", Value: g.InputTokens},
			{Name: "output_tokens", Value: g.OutputTokens},
			{Name: "total_tokens", Value: g.TotalTokens},
			{Name: "token_usage", Value: g.TokenUsage},
			{Name: "api_cost", Value: g.APICost},
			{Name: "energy_cost", Value: g.EnergyCost},
			{Name: "energy_usage", Value: g.EnergyUsage},
			{Name: "modified", Value: g.Modified},
			{Name: "id", Value: g.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: g.ID},
			{Name: "release_id", Value: g.ReleaseID},
			{Name: "experiment_id", Value: g.ExperimentID},
			{Name: "title", Value: g.Title},
			{Name: "error", Value: g.Error},
			{Name: "invocations", Value: g.Invocations},
			{Name: "tool_calls", Value: g.ToolCalls},
			{Name: "context", Value: g.Context},
			{Name: "prompt", Value: g.Prompt},
			{Name: "model", Value: g.Model},
			{Name: "input_modality", Value: g.InputModality},
			{Name: "output_modality", Value: g.OutputModality},
			{Name: "output_text", Value: g.OutputText},
			{Name: "started", Value: g.Started},
			{Name: "latency", Value: g.Latency},
			{Name: "input_tokens", Value: g.InputTokens},
			{Name: "output_tokens", Value: g.OutputTokens},
			{Name: "total_tokens", Value: g.TotalTokens},
			{Name: "token_usage", Value: g.TokenUsage},
			{Name: "api_cost", Value: g.APICost},
			{Name: "energy_cost", Value: g.EnergyCost},
			{Name: "energy_usage", Value: g.EnergyUsage},
			{Name: "created", Value: g.Created},
			{Name: "modified", Value: g.Modified},
		}
	}
}

// Validate checks generation parent requirements before persistence.
func (g *Generation) Validate(op tidal.Operation) (err error) {
	err = joinValidation(err,
		requireNullFloat64Finite(g.APICost),
		requireNullFloat64Finite(g.EnergyCost),
	)

	if op != tidal.Create {
		return err
	}

	// Parent can be: Release OR Experiment, but not both (XOR).
	hasRelease := g.ReleaseID.Valid && !g.ReleaseID.ULID.IsZero()
	hasExperiment := g.ExperimentID.Valid && !g.ExperimentID.ULID.IsZero()
	if hasRelease == hasExperiment {
		err = errors.Join(err, errors.ErrGenerationParent)
	}

	return err
}

// Usage returns the usage delta represented by the generation.
func (g *Generation) Usage() (out Usage) {
	if g.Invocations.Valid {
		out.Invocations = uint64(max(g.Invocations.Int64, 0))
	} else {
		// Generations created before per-generation counters were introduced
		// still represent one inference attempt.
		out.Invocations = 1
	}
	if g.Error.Valid {
		out.Errors = 1
	}
	if g.Latency.Valid {
		out.Latency.Update(time.Duration(g.Latency.Int64))
	}
	if g.InputTokens.Valid {
		out.InputTokens.Update(g.InputTokens.Int64)
	}
	if g.OutputTokens.Valid {
		out.OutputTokens.Update(g.OutputTokens.Int64)
	}
	if g.TotalTokens.Valid {
		out.TotalTokens.Update(g.TotalTokens.Int64)
	}
	if g.APICost.Valid {
		out.APICost.Update(g.APICost.Float64)
	}
	if g.EnergyCost.Valid {
		out.EnergyCost.Update(g.EnergyCost.Float64)
	}
	return out
}

//=============================================================================
// GenerationMedia
//=============================================================================

// GenerationMedia is an association between a generation and media.
type GenerationMedia struct {
	GenerationID ulid.ULID
	MediaID      ulid.ULID
	IsOutput     bool
	Created      fields.Timestamp
}

var (
	_ tidal.Model    = (*GenerationMedia)(nil)
	_ tidal.Preparer = (*GenerationMedia)(nil)
)

var generationMediaFields = [4]string{
	"generation_id",
	"media_id",
	"is_output",
	"created",
}

func (g *GenerationMedia) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&g.GenerationID,
		&g.MediaID,
		&g.IsOutput,
		&g.Created,
	)
}

func (g *GenerationMedia) Fields(_ tidal.Operation) []string {
	return generationMediaFields[:]
}

func (g *GenerationMedia) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "generation_id", Value: g.GenerationID},
		{Name: "media_id", Value: g.MediaID},
		{Name: "is_output", Value: g.IsOutput},
		{Name: "created", Value: g.Created},
	}
}

func (g *GenerationMedia) Prepare(op tidal.Operation) {
	if op == tidal.Create && g.Created.IsZero() {
		g.Created = fields.TimeNow()
	}
}

//=============================================================================
// Equality and Comparison
//=============================================================================

// Compare provides a stable total ordering over all persisted Generation fields.
func (g *Generation) Compare(other *Generation) int {
	if g == nil || other == nil {
		if g == other {
			return 0
		}
		if g == nil {
			return -1
		}
		return 1
	}
	if c := g.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := CompareNullULID(g.ReleaseID, other.ReleaseID); c != 0 {
		return c
	}
	if c := CompareNullULID(g.ExperimentID, other.ExperimentID); c != 0 {
		return c
	}
	if c := CompareNullString(g.Title, other.Title); c != 0 {
		return c
	}
	if c := CompareNullString(g.Error, other.Error); c != 0 {
		return c
	}
	if c := CompareNullInt64(g.Invocations, other.Invocations); c != 0 {
		return c
	}
	if c := CompareNullInt64(g.ToolCalls, other.ToolCalls); c != 0 {
		return c
	}
	if c := CompareNullJSONB(g.Context, other.Context); c != 0 {
		return c
	}
	if c := CompareNullJSONB(g.Prompt, other.Prompt); c != 0 {
		return c
	}
	if c := CompareNullModality(g.InputModality, other.InputModality); c != 0 {
		return c
	}
	if c := CompareNullModality(g.OutputModality, other.OutputModality); c != 0 {
		return c
	}
	if c := CompareNullString(g.OutputText, other.OutputText); c != 0 {
		return c
	}
	if c := g.Started.Compare(other.Started); c != 0 {
		return c
	}
	if c := CompareNullInt64(g.Latency, other.Latency); c != 0 {
		return c
	}
	if c := CompareNullInt64(g.InputTokens, other.InputTokens); c != 0 {
		return c
	}
	if c := CompareNullInt64(g.OutputTokens, other.OutputTokens); c != 0 {
		return c
	}
	if c := CompareNullInt64(g.TotalTokens, other.TotalTokens); c != 0 {
		return c
	}
	if c := CompareNullJSONB(g.TokenUsage, other.TokenUsage); c != 0 {
		return c
	}
	if c := CompareNullFloat64(g.APICost, other.APICost); c != 0 {
		return c
	}
	if c := CompareNullFloat64(g.EnergyCost, other.EnergyCost); c != 0 {
		return c
	}
	if c := CompareNullJSONB(g.EnergyUsage, other.EnergyUsage); c != 0 {
		return c
	}
	if c := g.Created.Compare(other.Created); c != 0 {
		return c
	}
	return g.Modified.Compare(other.Modified)
}

// Equal reports whether two Generation values are field-for-field identical.
func (g *Generation) Equal(other *Generation) bool {
	if g == nil || other == nil {
		return g == other
	}
	return g.BaseModel.Equal(other.BaseModel) &&
		CompareNullULID(g.ReleaseID, other.ReleaseID) == 0 &&
		CompareNullULID(g.ExperimentID, other.ExperimentID) == 0 &&
		g.Title == other.Title &&
		g.Error == other.Error &&
		g.Invocations == other.Invocations &&
		g.ToolCalls == other.ToolCalls &&
		g.Context.Equal(other.Context) &&
		g.Prompt.Equal(other.Prompt) &&
		g.InputModality == other.InputModality &&
		g.OutputModality == other.OutputModality &&
		g.OutputText == other.OutputText &&
		g.Started.Equal(other.Started) &&
		g.Latency == other.Latency &&
		g.InputTokens == other.InputTokens &&
		g.OutputTokens == other.OutputTokens &&
		g.TotalTokens == other.TotalTokens &&
		g.TokenUsage.Equal(other.TokenUsage) &&
		g.APICost == other.APICost &&
		g.EnergyCost == other.EnergyCost &&
		g.EnergyUsage.Equal(other.EnergyUsage)
}

// Compare provides a stable total ordering over all persisted GenerationMedia fields.
func (g *GenerationMedia) Compare(other *GenerationMedia) int {
	if g == nil || other == nil {
		if g == other {
			return 0
		}
		if g == nil {
			return -1
		}
		return 1
	}

	if c := g.GenerationID.Compare(other.GenerationID); c != 0 {
		return c
	}
	if c := g.MediaID.Compare(other.MediaID); c != 0 {
		return c
	}
	switch {
	case g.IsOutput && !other.IsOutput:
		return 1
	case !g.IsOutput && other.IsOutput:
		return -1
	}
	return g.Created.Compare(other.Created)
}

// Equal reports whether two GenerationMedia values are field-for-field identical.
func (g *GenerationMedia) Equal(other *GenerationMedia) bool {
	if g == nil || other == nil {
		return g == other
	}
	return g.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (g *Generation) Resource() resource.Resource {
	return resource.Generation
}
