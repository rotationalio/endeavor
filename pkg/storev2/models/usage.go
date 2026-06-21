package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/x/stats"
)

// Usage is one persisted aggregate usage row from the usage table.
type Usage struct {
	tidal.BaseModel
	Invocations  stats.Statistics[int64]         // Aggregate invocation counts.
	Latency      stats.Statistics[time.Duration] // Aggregate latency statistics.
	InputTokens  stats.Statistics[int64]         // Aggregate input token statistics.
	OutputTokens stats.Statistics[int64]         // Aggregate output token statistics.
	TotalTokens  stats.Statistics[int64]         // Aggregate total token statistics.
	APICost      stats.Statistics[float64]       // Aggregate API cost statistics.
	EnergyCost   stats.Statistics[float64]       // Aggregate energy cost statistics.
}

var _ tidal.Model = (*Usage)(nil)

//===========================================================================
// Usage Model Methods
//===========================================================================

var usageFields = [10]string{
	"id",
	"invocations",
	"latency",
	"input_tokens",
	"output_tokens",
	"total_tokens",
	"api_cost",
	"energy_cost",
	"created",
	"modified",
}

// Scan reads a usage row from the database.
func (u *Usage) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&u.ID,
		&u.Invocations,
		&u.Latency,
		&u.InputTokens,
		&u.OutputTokens,
		&u.TotalTokens,
		&u.APICost,
		&u.EnergyCost,
		&u.Created,
		&u.Modified,
	)
}

// Fields returns the usage columns for the given operation.
func (u *Usage) Fields(_ tidal.Operation) []string {
	return usageFields[:]
}

// Params returns named arguments for insert and update operations.
// NOTE: [stats.Statistics.Value] implements the sql/driver.Valuer interface on
// a pointer receiver, so we must pass a pointer below, unlike many other
// sql/driver.Valuer implementations.
func (u *Usage) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "invocations", Value: &u.Invocations},
			{Name: "latency", Value: &u.Latency},
			{Name: "input_tokens", Value: &u.InputTokens},
			{Name: "output_tokens", Value: &u.OutputTokens},
			{Name: "total_tokens", Value: &u.TotalTokens},
			{Name: "api_cost", Value: &u.APICost},
			{Name: "energy_cost", Value: &u.EnergyCost},
			{Name: "modified", Value: u.Modified},
			{Name: "id", Value: u.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: u.ID},
			{Name: "invocations", Value: &u.Invocations},
			{Name: "latency", Value: &u.Latency},
			{Name: "input_tokens", Value: &u.InputTokens},
			{Name: "output_tokens", Value: &u.OutputTokens},
			{Name: "total_tokens", Value: &u.TotalTokens},
			{Name: "api_cost", Value: &u.APICost},
			{Name: "energy_cost", Value: &u.EnergyCost},
			{Name: "created", Value: u.Created},
			{Name: "modified", Value: u.Modified},
		}
	}
}
