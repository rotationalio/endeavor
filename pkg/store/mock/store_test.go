package mock_test

import (
	"context"
	"database/sql"
	stderrors "errors"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/tidal/conn"
)

// Verify that the mock backend works through the production store open and
// transaction paths.
func TestStoreBackend(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	err = st.WithTx(context.Background(), nil, func(tx *store.Txn) error {
		agentStore, ok := tx.Tx.(store.AgentStore)
		require.True(t, ok)
		require.NotNil(t, agentStore)
		return nil
	})
	require.NoError(t, err)

	err = st.WithReadOnly(context.Background(), func(tx *store.Txn) error {
		_, ok := tx.Tx.(store.ProviderStore)
		require.True(t, ok)
		return nil
	})
	require.NoError(t, err)

	require.NotNil(t, backend)
	require.NoError(t, st.Close())

	backend.AssertCalls(t, mock.WithTx, 2)      // 1 write, 1 readonly via WithReadTx default.
	backend.AssertCalls(t, mock.WithReadTx, 1)  // 1 readonly call.
	backend.AssertCalls(t, mock.BeginTx, 2)     // one begin per WithTx call.
	backend.AssertCalls(t, mock.BeginReadTx, 0) // no read-only begin calls.
	backend.AssertCalls(t, mock.Close, 1)
	backend.AssertNotCalled(t, mock.Exec)
}

// Verify production store paths can use backend-level With* overrides.
func TestStoreBackendWithOverrides(t *testing.T) {
	t.Run("WithTx", func(t *testing.T) {
		st, backend, err := store.OpenMock("mock:///")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, st.Close()) })

		withTxErr := stderrors.New("withtx override")
		backend.OnWithTx = func(context.Context, *sql.TxOptions, func(conn.Tx) error) error {
			return withTxErr
		}

		err = st.WithTx(context.Background(), nil, func(*store.Txn) error {
			t.Fatal("store callback should not run when backend WithTx override returns early")
			return nil
		})
		require.ErrorIs(t, err, withTxErr)
		backend.AssertCalls(t, mock.WithTx, 1)
	})

	t.Run("WithReadOnly", func(t *testing.T) {
		st, backend, err := store.OpenMock("mock:///")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, st.Close()) })

		withReadTxErr := stderrors.New("withreadtx override")
		backend.OnWithReadTx = func(context.Context, func(conn.Tx) error) error {
			return withReadTxErr
		}

		err = st.WithReadOnly(context.Background(), func(*store.Txn) error {
			t.Fatal("store callback should not run when backend WithReadTx override returns early")
			return nil
		})
		require.ErrorIs(t, err, withReadTxErr)
		backend.AssertCalls(t, mock.WithReadTx, 1)
	})
}

// Verify write operations are blocked when the mock is configured as readonly.
func TestStoreReadOnlyWrites(t *testing.T) {
	// Open the mock store in readonly mode; prepare a backend and get the
	// reflection type of the mock store.
	st, backend, err := store.OpenMock("mock:///?readonly=true")
	require.NoError(t, err)
	mockType := reflect.TypeFor[*mock.Store]()

	// Discover all write methods on mock.Store and verify readonly short-circuits
	// before any On* callback is invoked.
	methodsTested := 0
	for method := range mockType.Methods() {
		// Only test Create/Update/Delete methods.
		if !(strings.HasPrefix(method.Name, "Create") || strings.HasPrefix(method.Name, "Update") || strings.HasPrefix(method.Name, "Delete")) {
			continue
		}

		methodsTested++
		t.Run(method.Name, func(t *testing.T) {
			testStoreReadOnlyWrite(t, backend, method)
		})
	}

	// Test additional read-only write methods that are not covered by the previous loop.
	for _, name := range mock.AdditionalReadOnlyWriteMethods {
		methodsTested++
		t.Run(name, func(t *testing.T) {
			method, ok := mockType.MethodByName(name)
			require.True(t, ok, "expected method %s on mock.Store", name)
			testStoreReadOnlyWrite(t, backend, method)
		})
	}

	require.Greater(t, methodsTested, len(mock.AdditionalReadOnlyWriteMethods), "expected more write methods on mock.Store than AdditionalReadOnlyWriteMethods")
	require.NoError(t, st.Close())
	backend.AssertNotCalled(t, mock.Exec) // no exec calls should be made in readonly mode
}

// Verify transaction callbacks can be overridden without changing default behavior.
func TestTxOverrideCallbacks(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)

	// Ensure the order of callbacks is deterministic.
	committed := 0
	rolledBack := 0
	order := 1
	st.OnCommit = func() error {
		committed = order
		order++
		return nil
	}
	st.OnRollback = func() error {
		rolledBack = order
		order++
		return nil
	}

	err = st.WithTx(context.Background(), nil, func(connTx conn.Tx) error {
		_, ok := mock.FromTx(connTx)
		require.True(t, ok)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, committed)
	require.Equal(t, 2, rolledBack)

	st.AssertCalls(t, mock.WithTx, 1)
	st.AssertCalls(t, mock.BeginTx, 1)
	st.AssertCalls(t, mock.Commit, 1)
	st.AssertCalls(t, mock.Rollback, 1)
}

// Ensures the mock store implements the [store.CompleteStore] interface, which
// embeds all the model interfaces.
func TestMockHasInterfaces(t *testing.T) {
	// NOTE: uncomment below to determine which interfaces are not implemented by the
	// mock store. if this test fails (require.Implements does not say).
	// var _ store.CompleteStore = &mock.Store{}
	require.Implements(t, (*store.CompleteStore)(nil), &mock.Store{})

}

//===========================================================================
// Helpers
//===========================================================================

// testStoreReadOnlyWrite verifies a mock.Store write method returns
// [errors.ErrReadOnly] without invoking its On* callback.
func testStoreReadOnlyWrite(t *testing.T, backend *mock.Store, method reflect.Method) {
	t.Helper()

	callbackField := reflect.ValueOf(backend).Elem().FieldByName("On" + method.Name)
	require.True(t, callbackField.IsValid(), "expected callback field for %s", method.Name)
	require.Equal(t, reflect.Func, callbackField.Kind(), "expected callback field On%s to be a function", method.Name)

	callbackInvoked := false
	callbackField.Set(reflect.MakeFunc(callbackField.Type(), func([]reflect.Value) []reflect.Value {
		callbackInvoked = true
		return make([]reflect.Value, callbackField.Type().NumOut())
	}))

	args := make([]reflect.Value, method.Type.NumIn()-1)
	for idx := 1; idx < method.Type.NumIn(); idx++ {
		args[idx-1] = mockMethodArg(method.Type.In(idx))
	}

	results := reflect.ValueOf(backend).MethodByName(method.Name).Call(args)
	require.NotEmpty(t, results, "expected %s to return at least one value", method.Name)

	errResult := results[len(results)-1].Interface()
	err, ok := errResult.(error)
	require.True(t, ok, "expected last return value from %s to be an error", method.Name)
	require.ErrorIs(t, err, errors.ErrReadOnly)

	if len(results) == 2 {
		require.Nil(t, results[0].Interface(), "expected %s to return nil primary result in readonly mode", method.Name)
	}

	require.False(t, callbackInvoked, "%s callback should not be called in readonly mode", method.Name)
	backend.AssertNotCalled(t, method.Name)
}

// mockMethodArg returns a simple argument value suitable for calling
// [mock.Store] methods.
func mockMethodArg(t reflect.Type) reflect.Value {
	switch {
	case t.Kind() == reflect.Pointer:
		return reflect.New(t.Elem())
	case t == reflect.TypeFor[sql.NamedArg]():
		return reflect.ValueOf(sql.Named("id", "test"))
	default:
		return reflect.Zero(t)
	}
}
