package models

import (
	"database/sql"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// ReleasePrompt
//=============================================================================

// ReleasePrompt snapshots an experiment prompt association for a Release.
type ReleasePrompt struct {
	ReleaseID ulid.ULID
	PromptID  ulid.ULID
	Created   fields.Timestamp
}

var (
	_ tidal.Model    = (*ReleasePrompt)(nil)
	_ tidal.Preparer = (*ReleasePrompt)(nil)
)

// Scan loads a ReleasePrompt from a database row.
func (r *ReleasePrompt) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(&r.ReleaseID, &r.PromptID, &r.Created)
}

// Fields returns the database fields persisted for a ReleasePrompt.
func (r *ReleasePrompt) Fields(_ tidal.Operation) []string {
	return []string{"release_id", "prompt_id", "created"}
}

// Params returns named database parameters for a ReleasePrompt.
func (r *ReleasePrompt) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "release_id", Value: r.ReleaseID},
		{Name: "prompt_id", Value: r.PromptID},
		{Name: "created", Value: r.Created},
	}
}

// Prepare initializes the association timestamp before insertion.
func (r *ReleasePrompt) Prepare(op tidal.Operation) {
	if op == tidal.Create && r.Created.IsZero() {
		r.Created = fields.TimeNow()
	}
}

//=============================================================================
// ReleaseResource
//=============================================================================

// ReleaseResource snapshots an experiment resource association for a Release.
type ReleaseResource struct {
	ReleaseID  ulid.ULID
	ResourceID ulid.ULID
	Created    fields.Timestamp
}

var (
	_ tidal.Model    = (*ReleaseResource)(nil)
	_ tidal.Preparer = (*ReleaseResource)(nil)
)

// Scan loads a ReleaseResource from a database row.
func (r *ReleaseResource) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(&r.ReleaseID, &r.ResourceID, &r.Created)
}

// Fields returns the database fields persisted for a ReleaseResource.
func (r *ReleaseResource) Fields(_ tidal.Operation) []string {
	return []string{"release_id", "resource_id", "created"}
}

// Params returns named database parameters for a ReleaseResource.
func (r *ReleaseResource) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "release_id", Value: r.ReleaseID},
		{Name: "resource_id", Value: r.ResourceID},
		{Name: "created", Value: r.Created},
	}
}

// Prepare initializes the association timestamp before insertion.
func (r *ReleaseResource) Prepare(op tidal.Operation) {
	if op == tidal.Create && r.Created.IsZero() {
		r.Created = fields.TimeNow()
	}
}

//=============================================================================
// ReleaseTool
//=============================================================================

// ReleaseTool snapshots an experiment tool association for a Release.
type ReleaseTool struct {
	ReleaseID ulid.ULID
	ToolID    ulid.ULID
	Created   fields.Timestamp
}

var (
	_ tidal.Model    = (*ReleaseTool)(nil)
	_ tidal.Preparer = (*ReleaseTool)(nil)
)

// Scan loads a ReleaseTool from a database row.
func (r *ReleaseTool) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(&r.ReleaseID, &r.ToolID, &r.Created)
}

// Fields returns the database fields persisted for a ReleaseTool.
func (r *ReleaseTool) Fields(_ tidal.Operation) []string {
	return []string{"release_id", "tool_id", "created"}
}

// Params returns named database parameters for a ReleaseTool.
func (r *ReleaseTool) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "release_id", Value: r.ReleaseID},
		{Name: "tool_id", Value: r.ToolID},
		{Name: "created", Value: r.Created},
	}
}

// Prepare initializes the association timestamp before insertion.
func (r *ReleaseTool) Prepare(op tidal.Operation) {
	if op == tidal.Create && r.Created.IsZero() {
		r.Created = fields.TimeNow()
	}
}
