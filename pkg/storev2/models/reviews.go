package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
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
