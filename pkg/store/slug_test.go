package store_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	stderrors "errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/ulid"
)

// connTxWrapper deliberately exposes only conn.Tx. This prevents the mock
// backend's model-specific interfaces from bypassing the generic Txn methods
// under test.
type connTxWrapper struct {
	conn.Tx
}

type mockRowSpec struct {
	values []any
	noRows bool
	error  bool
}

type slugTestCase struct {
	name        string
	inputName   string
	inputSlug   string
	id          ulid.ULID
	update      bool
	rows        []mockRowSpec
	wantSlug    string
	wantRegexp  string
	wantErr     error
	wantAnyErr  bool
	wantQueries int
}

func TestUniqueSlug(t *testing.T) {
	existingID := ulid.MakeSecure()

	tests := []slugTestCase{
		{
			name:    "empty inputs",
			wantErr: errors.ErrEmptySlug,
		},
		{
			name:        "generates slug from name",
			inputName:   "Hello World",
			wantSlug:    "hello-world",
			rows:        []mockRowSpec{{values: []any{false}}},
			wantQueries: 1,
		},
		{
			name:        "uses valid supplied slug",
			inputName:   "Some Name",
			inputSlug:   "custom-slug",
			wantSlug:    "custom-slug",
			rows:        []mockRowSpec{{values: []any{false}}},
			wantQueries: 1,
		},
		{
			name:        "regenerates invalid supplied slug",
			inputName:   "Hello World",
			inputSlug:   "Not A Slug",
			wantSlug:    "hello-world",
			rows:        []mockRowSpec{{values: []any{false}}},
			wantQueries: 1,
		},
		{
			name:        "regenerates reserved supplied slug",
			inputName:   "Hello World",
			inputSlug:   "default",
			wantSlug:    "hello-world",
			wantQueries: 1,
			rows:        []mockRowSpec{{values: []any{false}}},
		},
		{
			name:        "valid supplied slug without name",
			inputSlug:   "custom-slug",
			wantSlug:    "custom-slug",
			rows:        []mockRowSpec{{values: []any{false}}},
			wantQueries: 1,
		},
		{
			name:      "invalid supplied slug without name",
			inputSlug: "Not A Slug",
			wantErr:   errors.ErrEmptySlug,
		},
		{
			name:        "preserves existing slug when inputs are empty",
			id:          existingID,
			update:      true,
			rows:        []mockRowSpec{{values: []any{"existing-slug"}}},
			wantSlug:    "existing-slug",
			wantQueries: 1,
		},
		{
			name:        "preserves matching existing slug",
			inputSlug:   "existing-slug",
			id:          existingID,
			update:      true,
			rows:        []mockRowSpec{{values: []any{"existing-slug"}}},
			wantSlug:    "existing-slug",
			wantQueries: 1,
		},
		{
			name:      "checks uniqueness when ID has no row",
			inputSlug: "custom-slug",
			id:        existingID,
			update:    true,
			rows: []mockRowSpec{
				{noRows: true},
				{values: []any{false}},
			},
			wantSlug:    "custom-slug",
			wantQueries: 2,
		},
		{
			name:        "returns existing slug lookup error",
			inputName:   "Some Name",
			inputSlug:   "custom-slug",
			id:          existingID,
			update:      true,
			rows:        []mockRowSpec{{error: true}},
			wantAnyErr:  true,
			wantQueries: 1,
		},
		{
			name:        "returns slug availability lookup error",
			inputName:   "Some Name",
			inputSlug:   "custom-slug",
			rows:        []mockRowSpec{{error: true}},
			wantAnyErr:  true,
			wantQueries: 1,
		},
		{
			name:      "retries after a collision",
			inputName: "Some Name",
			inputSlug: "custom-slug",
			rows: []mockRowSpec{
				{values: []any{true}},
				{values: []any{false}},
			},
			wantRegexp:  `^custom-slug-[a-z]{4}$`,
			wantQueries: 2,
		},
		{
			name:      "returns constraint error after maximum collisions",
			inputName: "Some Name",
			inputSlug: "custom-slug",
			rows: []mockRowSpec{
				{values: []any{true}},
				{values: []any{true}},
				{values: []any{true}},
			},
			wantErr:     errors.ErrSlugConstraint,
			wantQueries: 3,
		},
		{
			name:      "regenerates invalid slug before checking existing value",
			inputName: "hello world",
			inputSlug: "Not A Slug",
			id:        existingID,
			update:    true,
			rows: []mockRowSpec{
				{values: []any{"different-slug"}},
				{values: []any{false}},
			},
			wantSlug:    "hello-world",
			wantQueries: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx, backend, cleanup := newSlugTxn(t, tc.rows)
			t.Cleanup(cleanup)

			task := &models.Task{Name: tc.inputName, Slug: tc.inputSlug}
			task.ID = tc.id

			var err error
			if tc.update {
				err = tx.UpdateTask(task)
			} else {
				_, err = tx.CreateTask(task)
			}

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			} else if tc.wantAnyErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				if tc.wantSlug != "" {
					require.Equal(t, tc.wantSlug, task.Slug)
				}
				if tc.wantRegexp != "" {
					require.Regexp(t, tc.wantRegexp, task.Slug)
				}
			}

			backend.AssertCalls(t, mock.QueryRow, tc.wantQueries)
			if err != nil {
				backend.AssertNotCalled(t, mock.Exec)
			} else {
				backend.AssertCalls(t, mock.Exec, 1)
			}
		})
	}
}

func TestSlugTakenReservedSlug(t *testing.T) {
	tx, backend, cleanup := newSlugTxn(t, []mockRowSpec{
		{values: []any{"task-slug"}},
		{values: []any{false}},
		{values: []any{int64(0), int64(0), int64(1), "draft"}},
	})
	t.Cleanup(cleanup)

	metric := &models.Metric{
		TaskID:  ulid.MakeSecure(),
		Name:    "Quality",
		Slug:    "default",
		Scoring: scoring.Boolean,
	}

	_, err := tx.CreateMetric(metric)
	require.NoError(t, err)
	require.Equal(t, "task-slug-default", metric.Slug)
	backend.AssertCalls(t, mock.QueryRow, 3)
	backend.AssertCalls(t, mock.Exec, 1)
}

func newSlugTxn(t *testing.T, specs []mockRowSpec) (*store.Txn, *mock.Store, func()) {
	t.Helper()

	backend, err := mock.Open(nil)
	require.NoError(t, err)

	rows := make([]*conn.Row, 0, len(specs))
	cleanup := make([]func(), 0, len(specs))
	for _, spec := range specs {
		row, closeRow := newMockRow(t, spec)
		rows = append(rows, row)
		cleanup = append(cleanup, closeRow)
	}

	nextRow := 0
	backend.OnQueryRow = func(string, ...sql.NamedArg) *conn.Row {
		require.Less(t, nextRow, len(rows), "unexpected database row request")
		row := rows[nextRow]
		nextRow++
		return row
	}
	backend.OnExec = func(string, ...sql.NamedArg) (sql.Result, error) {
		return mockResult{}, nil
	}

	mockTx, err := backend.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	tx := &store.Txn{Tx: connTxWrapper{Tx: mockTx}}
	return tx, backend, func() {
		for _, closeRow := range cleanup {
			closeRow()
		}
	}
}

func newMockRow(t *testing.T, spec mockRowSpec) (*conn.Row, func()) {
	t.Helper()

	db, err := sql.Open("endeavor_slug_row", "")
	require.NoError(t, err)

	var row *sql.Row
	switch {
	case spec.noRows:
		row = db.QueryRow("NO_ROWS")
	case spec.error:
		row = db.QueryRow("ERROR")
	default:
		require.NotEmpty(t, spec.values)
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(spec.values)), ",")
		row = db.QueryRow("SELECT "+placeholders, spec.values...)
	}

	out := &conn.Row{}
	value := reflect.ValueOf(out).Elem()
	setPrivateField(value.FieldByName("row"), row)
	setPrivateField(value.FieldByName("mapErr"), func(err error) error { return err })

	return out, func() { require.NoError(t, db.Close()) }
}

func setPrivateField(field reflect.Value, value any) {
	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(reflect.ValueOf(value))
}

type mockResult struct{}

func (mockResult) LastInsertId() (int64, error) {
	return 1, nil
}

func (mockResult) RowsAffected() (int64, error) {
	return 1, nil
}

type slugRowDriver struct{}

type slugRowConn struct{}

type slugRowTx struct{}

type slugRows struct {
	values []driver.Value
	done   bool
	noRows bool
}

func init() {
	sql.Register("endeavor_slug_row", slugRowDriver{})
}

func (slugRowDriver) Open(string) (driver.Conn, error) {
	return slugRowConn{}, nil
}

func (slugRowConn) Prepare(string) (driver.Stmt, error) {
	return nil, driver.ErrSkip
}

func (slugRowConn) Close() error {
	return nil
}

func (slugRowConn) Begin() (driver.Tx, error) {
	return slugRowTx{}, nil
}

func (slugRowConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch query {
	case "ERROR":
		return nil, stderrors.New("mock row query failed")
	case "NO_ROWS":
		return &slugRows{values: []driver.Value{nil}, noRows: true}, nil
	default:
		values := make([]driver.Value, 0, len(args))
		for _, arg := range args {
			values = append(values, arg.Value)
		}
		return &slugRows{values: values}, nil
	}
}

func (slugRowTx) Commit() error {
	return nil
}

func (slugRowTx) Rollback() error {
	return nil
}

func (r *slugRows) Columns() []string {
	columns := make([]string, len(r.values))
	for i := range columns {
		columns[i] = "value"
	}
	return columns
}

func (r *slugRows) Close() error {
	return nil
}

func (r *slugRows) Next(dest []driver.Value) error {
	if r.done || r.noRows {
		r.done = true
		return io.EOF
	}
	r.done = true
	copy(dest, r.values)
	return nil
}
