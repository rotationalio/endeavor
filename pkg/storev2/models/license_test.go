package models_test

import (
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

// TestLicenseCRUDConformance verifies License satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestLicenseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*License]{
		Table:  "licenses",
		Create: createConformanceLicense,
		Update: updateConformanceLicense,
	})
}

//=============================================================================
// Unit Tests
//=============================================================================

func TestLicense_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		license := &License{Name: "MIT License"}
		license.Prepare(tidal.Create)

		assertBaseModelPrepared(t, &license.BaseModel, tidal.Create)
		require.Equal(t, "mit-license", license.Slug)
	})

	t.Run("Update", func(t *testing.T) {
		license := &License{BaseModel: mvBase, Name: "MIT License"}
		license.Prepare(tidal.Update)

		assertBaseModelPrepared(t, &license.BaseModel, tidal.Update)
		require.Equal(t, "mit-license", license.Slug)
	})
}

func TestLicense_ValidateInvalid(t *testing.T) {
	testCases := []struct {
		name      string
		license   *License
		operation tidal.Operation
		err       error
	}{
		{
			name:      "missing name",
			license:   &License{Slug: "mit"},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name:      "missing slug",
			license:   &License{Name: ""},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name: "name too long",
			license: &License{
				Name: strings.Repeat("a", 257),
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
		{
			name: "category too long",
			license: &License{
				Name:     "MIT License",
				Category: strings.Repeat("a", 257),
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.license.Prepare(tc.operation)
			err := tc.license.Validate(tc.operation)
			require.ErrorIs(t, err, tc.err)
		})
	}
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceLicense() *License {
	suffix := ulid.MakeSecure().String()
	return &License{
		Name:     fmt.Sprintf("Conformance License %s", suffix),
		License:  "MIT License text",
		Category: "permissive",
	}
}

func updateConformanceLicense(l *License) {
	l.Name = "Updated Conformance License"
	l.Slug = "updated-conformance-license"
	l.License = "Apache License text"
	l.Category = "copyleft"
}
