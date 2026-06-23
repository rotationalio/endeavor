package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestBAOCRUDConformance verifies BAO satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestBAOCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*BAO]{
		Table:    "business_aligned_objectives",
		Create:   suite.NewBAO,
		Update:   suite.UpdateBAO,
		Equal:    suite.EqualBAO,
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
		require.ErrorIs(t, bao.Validate(tidal.Create), errors.ErrBAOInvalidRef)
	})

	t.Run("MultipleOwners", func(t *testing.T) {
		bao := &BAO{
			AgentID:    ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			TaskID:     ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			Objectives: "Take me to the future of your world.",
		}
		require.ErrorIs(t, bao.Validate(tidal.Create), errors.ErrBAOInvalidRef)
	})

	t.Run("AllOwners", func(t *testing.T) {
		bao := &BAO{
			AgentID:    ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			TaskID:     ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			WorkflowID: ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			Objectives: "<loud rock music playing in the background>",
		}
		require.ErrorIs(t, bao.Validate(tidal.Create), errors.ErrBAOInvalidRef)
	})
}
