package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// Score is one persisted score row keyed by reviewer, generation, and metric.
type Score struct {
	ReviewerID   ulid.ULID
	GenerationID ulid.ULID
	MetricID     ulid.ULID
	ReviewID     ulid.NullULID
	Score        float64
	Created      time.Time
	Modified     time.Time
}

var (
	_ tidal.Model    = (*Score)(nil)
	_ tidal.Preparer = (*Score)(nil)
)

var scoreFields = [7]string{
	"reviewer_id",
	"generation_id",
	"metric_id",
	"review_id",
	"score",
	"created",
	"modified",
}

// Scan reads a score row from the database.
func (s *Score) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&s.ReviewerID,
		&s.GenerationID,
		&s.MetricID,
		&s.ReviewID,
		&s.Score,
		&s.Created,
		&s.Modified,
	)
}

// Fields returns the score columns for the given operation.
func (s *Score) Fields(_ tidal.Operation) []string {
	return scoreFields[:]
}

// Params returns named arguments for insert and update operations.
func (s *Score) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "review_id", Value: s.ReviewID},
			{Name: "score", Value: s.Score},
			{Name: "modified", Value: s.Modified},
			// Composite primary key columns must be last.
			{Name: "reviewer_id", Value: s.ReviewerID},
			{Name: "generation_id", Value: s.GenerationID},
			{Name: "metric_id", Value: s.MetricID},
		}
	default:
		return []sql.NamedArg{
			{Name: "reviewer_id", Value: s.ReviewerID},
			{Name: "generation_id", Value: s.GenerationID},
			{Name: "metric_id", Value: s.MetricID},
			{Name: "review_id", Value: s.ReviewID},
			{Name: "score", Value: s.Score},
			{Name: "created", Value: s.Created},
			{Name: "modified", Value: s.Modified},
		}
	}
}

// Prepare sets timestamps before persistence.
func (s *Score) Prepare(op tidal.Operation) {
	now := time.Now().UTC()
	switch op {
	case tidal.Create:
		if s.Created.IsZero() {
			s.Created = now
		}
		if s.Modified.IsZero() {
			s.Modified = now
		}
	case tidal.Update:
		s.Modified = now
	}
}
