package models_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Database Conformance Tests
//=============================================================================

// TestModelCRUDConformance verifies Model satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestModelCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Model]{
		Table: "models",
		Create: func() *Model {
			suffix := ulid.MakeSecure().String()
			return &Model{
				Name:        fmt.Sprintf("Conformance Model %s", suffix),
				Description: "A conformance test model",
			}
		},
		Update: func(m *Model) {
			m.Name = "Updated Conformance Model"
			m.Author = sql.NullString{Valid: true, String: "Endeavor Tests"}
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
	})
}

//=============================================================================
// Unit Tests
//=============================================================================

func TestModel_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		model := &Model{Name: "GPT 4o"}
		model.Prepare(tidal.Create)

		assertBaseModelPrepared(t, &model.BaseModel, tidal.Create)
		require.Equal(t, "gpt-4o", model.Slug)
	})

	t.Run("Update", func(t *testing.T) {
		model := &Model{BaseModel: mvBase, Name: "GPT 4o"}
		model.Prepare(tidal.Update)

		assertBaseModelPrepared(t, &model.BaseModel, tidal.Update)
		require.Equal(t, "gpt-4o", model.Slug)
	})
}

func TestModel_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		testCases := []struct {
			model     *Model
			operation tidal.Operation
		}{
			{
				model:     &Model{Name: "GPT 4o"},
				operation: tidal.Create,
			},
			{
				model:     &Model{Name: "GPT 4o", Slug: "gpt-4o"},
				operation: tidal.Create,
			},
			{
				model:     &Model{BaseModel: mvBase, Name: "GPT 4o", Slug: "gpt-4o"},
				operation: tidal.Update,
			},
		}

		for i, tc := range testCases {
			tc.model.Prepare(tc.operation)
			err := tc.model.Validate(tc.operation)
			require.NoError(t, err, "test case %d", i)
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		testCases := []struct {
			name      string
			model     *Model
			operation tidal.Operation
			err       error
		}{
			{
				name:      "missing name",
				model:     &Model{Slug: "gpt-4o"},
				operation: tidal.Create,
				err:       errors.ErrNotNull,
			},
			{
				name:      "missing slug",
				model:     &Model{Name: ""},
				operation: tidal.Create,
				err:       errors.ErrNotNull,
			},
			{
				name: "name too long",
				model: &Model{
					Name: strings.Repeat("a", 257),
				},
				operation: tidal.Create,
				err:       errors.ErrConstraint,
			},
			{
				name: "author too long",
				model: &Model{
					Name:   "GPT 4o",
					Author: sql.NullString{Valid: true, String: strings.Repeat("a", 513)},
				},
				operation: tidal.Create,
				err:       errors.ErrConstraint,
			},
			{
				name: "size too long",
				model: &Model{
					Name: "GPT 4o",
					Size: sql.NullString{Valid: true, String: strings.Repeat("a", 65)},
				},
				operation: tidal.Create,
				err:       errors.ErrConstraint,
			},
			{
				name: "endpoint too long",
				model: &Model{
					Name:     "GPT 4o",
					Endpoint: sql.NullString{Valid: true, String: strings.Repeat("a", 2001)},
				},
				operation: tidal.Create,
				err:       errors.ErrConstraint,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				tc.model.Prepare(tc.operation)
				err := tc.model.Validate(tc.operation)
				require.ErrorIs(t, err, tc.err)
			})
		}
	})
}
