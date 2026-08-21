package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/x/stats"
)

// Usage is one persisted aggregate usage row from the usage table.
type Usage struct {
	tidal.BaseModel
	Invocations  uint64                          // Total number of invocations including errors.
	Errors       uint64                          // Total number of errors.
	ToolCalls    uint64                          // Total number of validated tool calls.
	Latency      stats.Statistics[time.Duration] // Aggregate latency statistics.
	InputTokens  stats.Statistics[int64]         // Aggregate input token statistics.
	OutputTokens stats.Statistics[int64]         // Aggregate output token statistics.
	TotalTokens  stats.Statistics[int64]         // Aggregate total token statistics.
	APICost      stats.Statistics[float64]       // Aggregate API cost statistics.
	EnergyCost   stats.Statistics[float64]       // Aggregate energy cost statistics.

	// TODO: Include ToolCalls in the persisted usage field list and schema during
	// the implementation checkpoint.
}

var _ tidal.Model = (*Usage)(nil)

//===========================================================================
// Usage Model Methods
//===========================================================================

var usageFields = [11]string{
	"id",
	"invocations",
	"errors",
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
		&u.Errors,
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
func (u *Usage) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "invocations", Value: u.Invocations},
			{Name: "errors", Value: u.Errors},
			{Name: "latency", Value: u.Latency},
			{Name: "input_tokens", Value: u.InputTokens},
			{Name: "output_tokens", Value: u.OutputTokens},
			{Name: "total_tokens", Value: u.TotalTokens},
			{Name: "api_cost", Value: u.APICost},
			{Name: "energy_cost", Value: u.EnergyCost},
			{Name: "modified", Value: u.Modified},
			{Name: "id", Value: u.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: u.ID},
			{Name: "invocations", Value: u.Invocations},
			{Name: "errors", Value: u.Errors},
			{Name: "latency", Value: u.Latency},
			{Name: "input_tokens", Value: u.InputTokens},
			{Name: "output_tokens", Value: u.OutputTokens},
			{Name: "total_tokens", Value: u.TotalTokens},
			{Name: "api_cost", Value: u.APICost},
			{Name: "energy_cost", Value: u.EnergyCost},
			{Name: "created", Value: u.Created},
			{Name: "modified", Value: u.Modified},
		}
	}
}

// Compare provides a stable total ordering over all persisted Usage fields.
func (u *Usage) Compare(other *Usage) int {
	if u == nil || other == nil {
		if u == other {
			return 0
		}
		if u == nil {
			return -1
		}
		return 1
	}

	if c := u.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := CompareUint64(u.Invocations, other.Invocations); c != 0 {
		return c
	}
	if c := CompareUint64(u.Errors, other.Errors); c != 0 {
		return c
	}
	if c := CompareStats(u.Latency, other.Latency); c != 0 {
		return c
	}
	if c := CompareStats(u.InputTokens, other.InputTokens); c != 0 {
		return c
	}
	if c := CompareStats(u.OutputTokens, other.OutputTokens); c != 0 {
		return c
	}
	if c := CompareStats(u.TotalTokens, other.TotalTokens); c != 0 {
		return c
	}
	if c := CompareStats(u.APICost, other.APICost); c != 0 {
		return c
	}
	if c := CompareStats(u.EnergyCost, other.EnergyCost); c != 0 {
		return c
	}
	if c := u.Created.Compare(other.Created); c != 0 {
		return c
	}
	return u.Modified.Compare(other.Modified)
}

// Equal reports whether two Usage values are field-for-field identical.
func (u *Usage) Equal(other *Usage) bool {
	if u == nil || other == nil {
		return u == other
	}
	return u.BaseModel.Equal(other.BaseModel) &&
		u.Invocations == other.Invocations &&
		u.Errors == other.Errors &&
		EqualStats(u.Latency, other.Latency) &&
		EqualStats(u.InputTokens, other.InputTokens) &&
		EqualStats(u.OutputTokens, other.OutputTokens) &&
		EqualStats(u.TotalTokens, other.TotalTokens) &&
		EqualStats(u.APICost, other.APICost) &&
		EqualStats(u.EnergyCost, other.EnergyCost)
}

// Merge merges the usage data from other into u.
func (u *Usage) Merge(other Usage) {
	u.Invocations += other.Invocations
	u.Errors += other.Errors
	// TODO: Merge ToolCalls after the usage schema is updated.
	u.Latency.Append(&other.Latency)
	u.InputTokens.Append(&other.InputTokens)
	u.OutputTokens.Append(&other.OutputTokens)
	u.TotalTokens.Append(&other.TotalTokens)
	u.APICost.Append(&other.APICost)
	u.EnergyCost.Append(&other.EnergyCost)
	u.Modified = fields.TimeNow()
}
