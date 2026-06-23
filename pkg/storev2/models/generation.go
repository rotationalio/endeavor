package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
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
	TaskVersionID  ulid.NullULID
	ExperimentID   ulid.NullULID
	Title          sql.NullString
	Error          sql.NullString
	Context        fields.NullJSONB
	Prompt         sql.NullString
	InputModality  sql.NullInt16
	OutputModality sql.NullInt16
	OutputText     sql.NullString
	Started        sql.NullTime
	Latency        sql.NullInt64
	InputTokens    sql.NullInt64
	OutputTokens   sql.NullInt64
	TotalTokens    sql.NullInt64
	TokenUsage     fields.NullJSONB
	APICost        sql.NullFloat64
	EnergyCost     sql.NullFloat64
	EnergyUsage    fields.NullJSONB
}

var _ tidal.Model = (*Generation)(nil)
var _ tidal.Validator = (*Generation)(nil)

var generationFields = [21]string{
	"id",
	"task_version_id",
	"experiment_id",
	"title",
	"error",
	"context",
	"prompt",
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
		&g.TaskVersionID,
		&g.ExperimentID,
		&g.Title,
		&g.Error,
		&g.Context,
		&g.Prompt,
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
			{Name: "context", Value: g.Context},
			{Name: "prompt", Value: g.Prompt},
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
			{Name: "task_version_id", Value: g.TaskVersionID},
			{Name: "experiment_id", Value: g.ExperimentID},
			{Name: "title", Value: g.Title},
			{Name: "error", Value: g.Error},
			{Name: "context", Value: g.Context},
			{Name: "prompt", Value: g.Prompt},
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
	if op != tidal.Create {
		return nil
	}

	// Parent can be: TaskVersion OR Experiment, but not both (XOR).
	hasTaskVersion := g.TaskVersionID.Valid && !g.TaskVersionID.ULID.IsZero()
	hasExperiment := g.ExperimentID.Valid && !g.ExperimentID.ULID.IsZero()
	if hasTaskVersion == hasExperiment {
		return errors.Join(err, errors.ErrGenerationParent)
	}

	return nil
}

//=============================================================================
// GenerationMedia
//=============================================================================

// GenerationMedia is an association between a generation and media.
type GenerationMedia struct {
	GenerationID ulid.ULID
	MediaID      ulid.ULID
	IsOutput     bool
	Created      time.Time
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
		g.Created = time.Now().UTC()
	}
}
