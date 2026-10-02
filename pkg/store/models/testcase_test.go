package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// TestCase
//=============================================================================

// TestTestCaseCRUDConformance verifies TestCase satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCase]{
		Table:  "test_cases",
		Create: suite.NewTestCase,
		Update: suite.UpdateTestCase,
	})
}

func TestTestCase_ValidateInvalid(t *testing.T) {
	t.Run("MissingTitle", func(t *testing.T) {
		tc := &TestCase{}
		require.ErrorIs(t, tc.Validate(0), errors.ErrNotNull)
	})
}

//=============================================================================
// TestCaseVersion
//=============================================================================

func TestTestCaseVersion_Attachments(t *testing.T) {
	attachmentA := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	attachmentB := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAW")

	base := &TestCaseVersion{
		ContextType:   media.TextPlain,
		InputModality: modality.Text,
		Attachments: []*Media{
			{BaseModel: tidal.BaseModel{ID: attachmentA}},
		},
	}

	t.Run("AttachmentsNotChanged", func(t *testing.T) {
		other := &TestCaseVersion{
			ContextType:   base.ContextType,
			InputModality: base.InputModality,
			Attachments: []*Media{
				{BaseModel: tidal.BaseModel{ID: attachmentA}},
			},
		}
		other.Context = base.Context
		require.False(t, base.Changed(other))
	})

	t.Run("RemovedAttachmentsCountAsChanged", func(t *testing.T) {
		other := &TestCaseVersion{
			ContextType:   base.ContextType,
			InputModality: base.InputModality,
		}
		other.Context = base.Context
		require.True(t, base.Changed(other))
	})

	t.Run("DifferentAttachmentsCountAsChanged", func(t *testing.T) {
		other := &TestCaseVersion{
			ContextType:   base.ContextType,
			InputModality: base.InputModality,
			Attachments: []*Media{
				{BaseModel: tidal.BaseModel{ID: attachmentB}},
			},
		}
		other.Context = base.Context
		require.True(t, base.Changed(other))
	})
}

// TestTestCaseVersionCRUDConformance verifies TestCaseVersion satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseVersionCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCaseVersion]{
		Table:  "test_case_versions",
		Create: suite.NewTestCaseVersion,
		Update: suite.UpdateTestCaseVersion,
	})
}

//=============================================================================
// TestCaseAttachment
//=============================================================================

// TestTestCaseAttachmentCRUDConformance verifies TestCaseAttachment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseAttachmentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCaseAttachment]{
		Table:  "test_case_attachments",
		Create: suite.NewTestCaseAttachment,
		Update: func(_ *TestCaseAttachment) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is test_case_id + media_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}
