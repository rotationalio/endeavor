package models_test

import (
	"database/sql"
	"strings"
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Database Conformance Tests
//=============================================================================

// TestModelCRUDConformance verifies Model satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestModelCRUDConformance() {
	// NOTE: skipping CRUDRoundTrip and CRUDScan because of the custom SQL for the
	// List and Retrieve queries that is added in the `crud` package.
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Model]{
		Table:  "models",
		Create: suite.NewModel,
		Update: suite.UpdateModel,
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape},
	})
}

//=============================================================================
// Unit Tests
//=============================================================================

func TestModel_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		model := &Model{Name: "GPT 4o"}
		model.Prepare(tidal.Create)

		suite.AssertBaseModelPrepared(t, &model.BaseModel, tidal.Create)
		require.Equal(t, "gpt-4o", model.Slug)
	})

	t.Run("Update", func(t *testing.T) {
		model := &Model{BaseModel: suite.MockBase, Name: "GPT 4o"}
		model.Prepare(tidal.Update)

		suite.AssertBaseModelPrepared(t, &model.BaseModel, tidal.Update)
		require.Equal(t, "gpt-4o", model.Slug)
	})
}

func TestModel_ValidateInvalid(t *testing.T) {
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
}

func TestDecodeParameters(t *testing.T) {
	t.Run("array shape", func(t *testing.T) {
		values, err := DecodeParameters([]byte(`[
			{"tag":"temperature","display":"Temperature","category":"parameter"},
			{"tag":"max_tokens","display":"Max Tokens","category":"parameter"}
		]`))
		require.NoError(t, err)
		require.Len(t, values, 2)
		require.Equal(t, "temperature", values[0].Tag)
		require.Equal(t, "max_tokens", values[1].Tag)
	})

	t.Run("legacy object shape", func(t *testing.T) {
		values, err := DecodeParameters([]byte(`{
			"parameters":[
				{"tag":"temperature","display":"Temperature","category":"parameter"},
				{"tag":"top_p","display":"Top P","category":"parameter"}
			],
			"capabilities":[{"tag":"tools","display":"Tools"}]
		}`))
		require.NoError(t, err)
		require.Len(t, values, 2)
		require.Equal(t, "temperature", values[0].Tag)
		require.Equal(t, "top_p", values[1].Tag)
	})

	t.Run("empty and null", func(t *testing.T) {
		values, err := DecodeParameters(nil)
		require.NoError(t, err)
		require.Nil(t, values)

		values, err = DecodeParameters([]byte("null"))
		require.NoError(t, err)
		require.Nil(t, values)
	})
}

func TestModelParameterValuesLegacyObject(t *testing.T) {
	model := &Model{
		Parameters: fields.NullJSONB{
			Valid: true,
			JSONB: fields.JSONB(`{
				"parameters":[{"tag":"temperature","display":"Temperature","category":"parameter"}],
				"capabilities":[{"tag":"tools","display":"Tools"}]
			}`),
		},
	}

	params, err := model.ParameterValues()
	require.NoError(t, err)
	require.Len(t, params, 1)
	require.Equal(t, "Temperature", params["temperature"].Display)
}
