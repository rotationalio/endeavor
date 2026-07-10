package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// Review is one persisted review request row.
type Review struct {
	tidal.BaseModel
	ExperimentID ulid.ULID
	UserID       ulid.ULID
	Status       enum.ReviewStatus
}

var _ tidal.Model = (*Review)(nil)

var reviewFields = [6]string{
	"id",
	"experiment_id",
	"user_id",
	"status",
	"created",
	"modified",
}

// Scan reads a review row from the database.
func (r *Review) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&r.ID,
		&r.ExperimentID,
		&r.UserID,
		&r.Status,
		&r.Created,
		&r.Modified,
	)
}

// Fields returns the review columns for the given operation.
func (r *Review) Fields(_ tidal.Operation) []string {
	return reviewFields[:]
}

// Params returns named arguments for insert and update operations.
func (r *Review) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "status", Value: r.Status},
			{Name: "modified", Value: r.Modified},
			{Name: "id", Value: r.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: r.ID},
			{Name: "experiment_id", Value: r.ExperimentID},
			{Name: "user_id", Value: r.UserID},
			{Name: "status", Value: r.Status},
			{Name: "created", Value: r.Created},
			{Name: "modified", Value: r.Modified},
		}
	}
}

// Compare provides a stable total ordering over all persisted Review fields.
func (r *Review) Compare(other *Review) int {
	if r == nil || other == nil {
		if r == other {
			return 0
		}
		if r == nil {
			return -1
		}
		return 1
	}

	if c := r.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := r.ExperimentID.Compare(other.ExperimentID); c != 0 {
		return c
	}
	if c := r.UserID.Compare(other.UserID); c != 0 {
		return c
	}
	switch {
	case r.Status < other.Status:
		return -1
	case r.Status > other.Status:
		return 1
	}
	if c := r.Created.Compare(other.Created); c != 0 {
		return c
	}
	return r.Modified.Compare(other.Modified)
}

// Equal reports whether two Review values are field-for-field identical.
func (r *Review) Equal(other *Review) bool {
	if r == nil || other == nil {
		return r == other
	}
	return r.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (r *Review) Resource() resource.Resource {
	return resource.Review
}
