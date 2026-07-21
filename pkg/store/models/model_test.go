package models_test

import (
	"database/sql"
	"strings"
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Database Conformance Tests
//=============================================================================

// TestModelCRUDConformance verifies Model satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestModelCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Model]{
		Table:  "models",
		Create: suite.NewModel,
		Update: suite.UpdateModel,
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

func TestModel_ApplyPolicy(t *testing.T) {
	t.Run("LicensePolicy", func(t *testing.T) {
		policy := &ModelGovernancePolicy{
			PolicyType:  enum.PolicyTypeLicense,
			Constraints: []byte(`{"includes": ["MIT", "Apache-2.0", "GPL-3.0"]}`),
		}
		model := &Model{License: &License{Name: "MIT"}}
		err := model.ApplyPolicy(policy)
		require.NoError(t, err)
		require.False(t, model.Restricted)
	})

	t.Run("ModelPolicy", func(t *testing.T) {
		policy := &ModelGovernancePolicy{
			PolicyType:  enum.PolicyTypeModel,
			Constraints: []byte(`{"context_size": {"max": 1000}}`),
		}
		model := &Model{ContextSize: sql.NullInt32{Int32: 1024, Valid: true}}
		err := model.ApplyPolicy(policy)
		require.NoError(t, err)
		require.True(t, model.Restricted)
	})

	t.Run("InvalidPolicyType", func(t *testing.T) {
		policy := &ModelGovernancePolicy{
			PolicyType: enum.PolicyTypeUnknown,
		}
		model := &Model{ContextSize: sql.NullInt32{Int32: 1024, Valid: true}}
		err := model.ApplyPolicy(policy)
		require.Error(t, err)
	})
}
