package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestBAOCRUDConformance verifies BAO satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestBAOCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*BAO]{
		Table:    "business_aligned_objectives",
		Create:   createConformanceBAO,
		Update:   updateConformanceBAO,
		Equal:    equalBAO,
		FieldMap: map[string]string{"kpis": "KPIs"},
	})
}

// THERE CAN BE ONLY ONE! (BAO owner)
func TestBAO_Validate(t *testing.T) {
	t.Run("ValidCreateAgentOwner", func(t *testing.T) {
		bao := &BAO{
			AgentID:    ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			Objectives: "Here we are, born to be kings, we're the princes of the universe.",
		}
		require.NoError(t, bao.Validate(tidal.Create))
	})

	t.Run("ValidCreateTaskOwner", func(t *testing.T) {
		bao := &BAO{
			TaskID:     ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			Objectives: "Here we belong, fighting to survive, in a world with the darkest powers, hey!",
		}
		require.NoError(t, bao.Validate(tidal.Create))
	})

	t.Run("ValidCreateWorkflowOwner", func(t *testing.T) {
		bao := &BAO{
			WorkflowID: ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			Objectives: "I am immortal, I have inside me blood of kings (yeah, yeah).",
		}
		require.NoError(t, bao.Validate(tidal.Create))
	})

	t.Run("MissingAssociation", func(t *testing.T) {
		bao := &BAO{Objectives: "I have no rival, no man can be my equal."}
		require.ErrorIs(t, bao.Validate(tidal.Create), errors.ErrMissingAssociation)
	})

	t.Run("MultipleOwners", func(t *testing.T) {
		bao := &BAO{
			AgentID:    ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			TaskID:     ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			Objectives: "Take me to the future of your world.",
		}
		require.ErrorIs(t, bao.Validate(tidal.Create), errors.ErrBAOInvalidRef)
	})
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceBAO() *BAO {
	return &BAO{
		AgentID:    ulid.NullULID{ULID: fxAgentID, Valid: true},
		Objectives: "Conformance objective",
		KPIs:       fields.NullJSONB{JSONB: fields.JSONB(`{"latency":"p95"}`), Valid: true},
		EndUsers:   fields.NullStringArray{StringArray: fields.StringArray{"operators"}, Valid: true},
		Sponsor:    fields.NullJSONB{JSONB: fields.JSONB(`{"team":"platform"}`), Valid: true},
	}
}

func updateConformanceBAO(b *BAO) {
	b.Objectives = "Updated conformance objective"
	b.KPIs = fields.NullJSONB{JSONB: fields.JSONB(`{"latency":"p99"}`), Valid: true}
	b.EndUsers = fields.NullStringArray{StringArray: fields.StringArray{"reviewers"}, Valid: true}
	b.Sponsor = fields.NullJSONB{JSONB: fields.JSONB(`{"team":"research"}`), Valid: true}
}

func equalBAO(a, b *BAO) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		equalNullULID(a.AgentID, b.AgentID) &&
		equalNullULID(a.TaskID, b.TaskID) &&
		equalNullULID(a.WorkflowID, b.WorkflowID) &&
		a.Objectives == b.Objectives &&
		a.KPIs.Equal(b.KPIs) &&
		a.EndUsers.Equal(b.EndUsers) &&
		a.Sponsor.Equal(b.Sponsor) &&
		equalTime(a.Created, b.Created) &&
		equalTime(a.Modified, b.Modified)
}

func equalNullULID(a, b ulid.NullULID) bool {
	return a.Valid == b.Valid && a.ULID == b.ULID
}
