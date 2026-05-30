package models_test

import (
	"database/sql"
	"fmt"
	"reflect"
	"testing"
	"time"

	. "go.rtnl.ai/endeavor/pkg/store/models/v2"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

var (
	mvULID      = ulid.ULID{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10}
	mvNullULID  = ulid.NullULID{ULID: mvULID, Valid: true}
	mvCreated   = time.Date(2026, 1, 2, 15, 16, 17, 0, time.UTC).Truncate(time.Millisecond)
	mvModified  = time.Date(2026, 2, 3, 16, 17, 18, 0, time.UTC).Truncate(time.Millisecond)
	mvInt       = int64(42)
	mvIntNull   = sql.NullInt64{Int64: mvInt, Valid: true}
	mvFloat     = float64(3.14)
	mvFloatNull = sql.NullFloat64{Float64: mvFloat, Valid: true}
	mvString    = "test"
	mvBase      = BaseModel{ID: mvULID, Created: mvCreated, Modified: mvModified}
)

func ScanTest(op Operation, fields []any, into, expected Model) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()

		scanner := &MockScanner{fields: fields}
		err := into.Scan(op, scanner)

		require.NoError(t, err, "received unexpected error scanning model")
		require.Equal(t, expected, into, "scanned model does not match expected")
	}
}

type MockScanner struct {
	fields []any
}

func (m *MockScanner) Scan(dest ...any) error {
	if len(m.fields) != len(dest) {
		return fmt.Errorf("expected %d fields, got %d", len(m.fields), len(dest))
	}

	for i, field := range m.fields {
		ptr := dest[i]
		v := reflect.ValueOf(ptr)
		if v.Kind() != reflect.Ptr || v.IsNil() {
			return fmt.Errorf("field %d is not a pointer or is nil", i)
		}

		v.Elem().Set(reflect.ValueOf(field))
	}

	return nil
}

func AssertBaseModelPrepared(t *testing.T, base *BaseModel, op Operation) {
	t.Helper()

	require.False(t, base.ID.IsZero(), "ID should be set but is %q", base.ID)
	require.False(t, base.Created.IsZero(), "Created should be set but is %q", base.Created)
	require.False(t, base.Modified.IsZero(), "Modified should be set but is %q", base.Modified)

	if op == Create {
		require.Equal(t, base.Created, base.Modified, "Created and Modified should be the same on create")
	}

	if op == Update {
		require.True(t, base.Modified.After(base.Created), "Modified should be after than Created on update")
	}
}
