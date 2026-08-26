package models

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Score is one persisted score row keyed by reviewer, generation, and metric.
type Score struct {
	ReviewerID   ulid.ULID
	GenerationID ulid.ULID
	MetricID     ulid.ULID
	ReviewID     ulid.NullULID
	Score        float64
	Created      fields.Timestamp
	Modified     fields.Timestamp

	// Associations
	Reviewer *User
	Comments []*Comment
}

type ScoreSummary struct {
	GenerationID ulid.ULID
	MetricID     ulid.ULID
	Total        int64
	RawAverage   float64
	Counts       ScoreCounts
}

// ScoreCounts represents unique score values in a summary.
type ScoreCounts map[string]int64

var (
	_ tidal.Model     = (*Score)(nil)
	_ tidal.Preparer  = (*Score)(nil)
	_ tidal.Validator = (*Score)(nil)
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
	switch op {
	case tidal.Create:
		if s.Created.IsZero() {
			s.Created = fields.TimeNow()
		}
		if s.Modified.IsZero() {
			s.Modified = s.Created
		}
	case tidal.Update:
		s.Modified.Now()
	}
}

func (s *Score) Validate(_ tidal.Operation) error {
	return requireFiniteFloat64(s.Score)
}

// Compare provides a stable total ordering over all persisted Score fields.
func (s *Score) Compare(other *Score) int {
	if s == nil || other == nil {
		if s == other {
			return 0
		}
		if s == nil {
			return -1
		}
		return 1
	}

	if c := s.ReviewerID.Compare(other.ReviewerID); c != 0 {
		return c
	}
	if c := s.GenerationID.Compare(other.GenerationID); c != 0 {
		return c
	}
	if c := s.MetricID.Compare(other.MetricID); c != 0 {
		return c
	}
	if c := CompareNullULID(s.ReviewID, other.ReviewID); c != 0 {
		return c
	}
	if c := CompareFloat64(s.Score, other.Score); c != 0 {
		return c
	}
	if c := s.Created.Compare(other.Created); c != 0 {
		return c
	}
	return s.Modified.Compare(other.Modified)
}

// Equal reports whether two Score values are field-for-field identical.
func (s *Score) Equal(other *Score) bool {
	if s == nil || other == nil {
		return s == other
	}
	return s.Compare(other) == 0
}

func (s *ScoreCounts) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), s)
	case []byte:
		return json.Unmarshal(v, s)
	}
	return fmt.Errorf("cannot scan %T into score counts", src)
}
