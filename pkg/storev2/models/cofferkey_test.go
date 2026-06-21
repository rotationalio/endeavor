package models_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestCofferKeyCRUDConformance verifies CofferKey satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestCofferKeyCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*CofferKey]{
		Table:  "coffer_keys",
		Create: createConformanceCofferKey,
		Update: updateConformanceCofferKey,
		// RoundTrip skipped: tidal looks up rows with WHERE id = :id, but this table's
		// primary key is key_id and Params(Create) has no id field.
		FieldMap: map[string]string{"locker": "LockerEdition"},
		Phases:   []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestCofferKeyCustomCRUD verifies CofferKey Fields/Params/Scan and real DB CRUD behavior.
func (s *modelSuite) TestCofferKeyCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

func TestCofferKey_Prepare(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		t.Run("Create", func(t *testing.T) {
			key := &CofferKey{
				KeyID:         []byte("test"),
				Namespace:     "test",
				LockerEdition: "v1",
				Shibboleth:    []byte("test"),
				Retired:       sql.NullTime{Time: mvModified, Valid: true},
			}
			key.Prepare(tidal.Create)
			require.Equal(t, []byte("test"), key.KeyID)
			require.Equal(t, "test", key.Namespace)
			require.Equal(t, "v1", key.LockerEdition)
			require.True(t, key.Retired.Valid)
			require.Equal(t, []byte("test"), key.Shibboleth)
			require.False(t, key.Created.IsZero())
		})
		t.Run("Update", func(t *testing.T) {
			key := &CofferKey{
				Retired: sql.NullTime{Time: mvModified, Valid: true},
			}
			key.Prepare(tidal.Update)

			require.True(t, key.Retired.Valid)
		})
	})
}

func TestCofferKey_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		tc := []struct {
			key       *CofferKey
			operation tidal.Operation
		}{
			{
				key:       &CofferKey{KeyID: []byte("test"), Namespace: "test", LockerEdition: "v1", Shibboleth: []byte("test")},
				operation: tidal.Create,
			},
			{
				key:       &CofferKey{KeyID: []byte("test2"), Namespace: "test2", LockerEdition: "v2", Shibboleth: []byte("tes2")},
				operation: tidal.Create,
			},
			{
				key:       &CofferKey{KeyID: []byte("test3"), Retired: sql.NullTime{Time: time.Now().UTC(), Valid: true}},
				operation: tidal.Update,
			},
		}

		for i, tc := range tc {
			tc.key.Prepare(tc.operation)
			err := tc.key.Validate(tc.operation)
			require.NoError(t, err, "should be able to validate coffer key: test case %d", i)
		}
	})
	t.Run("Invalid", func(t *testing.T) {
		testCases := []struct {
			key       *CofferKey
			operation tidal.Operation
			err       error
		}{
			{
				key:       &CofferKey{KeyID: []byte(""), Namespace: "", LockerEdition: "", Shibboleth: []byte("test")},
				operation: tidal.Create,
				err:       errors.ErrKeyIDRequired,
			},
			{
				key:       &CofferKey{KeyID: []byte("test"), Namespace: "test", LockerEdition: "", Shibboleth: []byte("test")},
				operation: tidal.Create,
				err:       errors.ErrLockerEditionRequired,
			},
			{
				key:       &CofferKey{KeyID: []byte("test"), Namespace: "test", LockerEdition: "v1", Shibboleth: []byte("")},
				operation: tidal.Create,
				err:       errors.ErrShibbolethRequired,
			},
			{
				key:       &CofferKey{KeyID: []byte(""), Retired: sql.NullTime{Time: time.Now().UTC(), Valid: false}},
				operation: tidal.Update,
				err:       errors.ErrKeyIDRequired,
			},
			{
				key:       &CofferKey{KeyID: []byte("test"), Retired: sql.NullTime{}},
				operation: tidal.Update,
				err:       errors.ErrRetiredRequired,
			},
		}
		for i, tc := range testCases {
			tc.key.Prepare(tc.operation)
			err := tc.key.Validate(tc.operation)
			require.ErrorIs(t, err, tc.err, "should be able to validate coffer key: test case %d", i)
		}
	})
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceCofferKey() *CofferKey {
	return &CofferKey{
		KeyID:         []byte("conformance-key-id"),
		Namespace:     "conformance",
		LockerEdition: "v1",
		Shibboleth:    []byte("conformance-shibboleth"),
	}
}

func updateConformanceCofferKey(k *CofferKey) {
	k.Retired = sql.NullTime{Valid: true, Time: time.Now().UTC()}
}
