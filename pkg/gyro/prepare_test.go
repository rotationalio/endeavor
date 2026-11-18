package gyro_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// Exercises release preparation for missing IDs, lookup failures, and successful attribution.
func TestRunnerPrepareRelease(t *testing.T) {
	t.Run("requires a release ID", func(t *testing.T) {
		runner := gyro.NewRunnerWithDependenciesForTest(gyro.MCPDependencies{})
		tsk := &task.Task{}
		require.NoError(t, execution.Stamp(tsk, execution.Release))

		err := runner.Prepare(context.Background(), tsk)

		require.ErrorIs(t, err, errors.ErrNoReleaseID)
	})

	t.Run("returns release lookup failures", func(t *testing.T) {
		st, backend, err := store.OpenMock("mock:///prepare-release-lookup")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, st.Close()) })
		backend.OnRetrieveRelease = func(ulid.ULID) (*models.Release, error) {
			return nil, errors.ErrNotFound
		}
		runner := gyro.NewRunnerWithStoreForTest(st, nil, gyro.MCPDependencies{})
		tsk := &task.Task{ID: ulid.Make()}
		require.NoError(t, execution.Stamp(tsk, execution.Release))

		err = runner.Prepare(context.Background(), tsk)

		require.ErrorIs(t, err, errors.ErrNotFound)
	})

	t.Run("prepares a stored release with its task provider", func(t *testing.T) {
		st, backend, err := store.OpenMock("mock:///prepare-release-success")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, st.Close()) })

		releaseID := ulid.Make()
		release := &models.Release{
			Task:        &models.Task{},
			Environment: &models.Environment{},
		}
		release.ID = releaseID
		backend.OnRetrieveRelease = func(ulid.ULID) (*models.Release, error) { return release, nil }
		runner := gyro.NewRunnerWithStoreForTest(st, nil, gyro.MCPDependencies{})
		tsk := &task.Task{
			ID:    releaseID,
			Name:  "Human Readable Task",
			Model: task.Model{Slug: "mock/model"},
			Provider: &provider.Config{
				ID:           ulid.Make(),
				ProviderType: provider.ProviderTypeMock,
				APIType:      provider.APITypeMock,
				Credentials:  auth.NewNone(),
			},
		}
		require.NoError(t, execution.Stamp(tsk, execution.Release))

		err = runner.Prepare(context.Background(), tsk)

		require.NoError(t, err)
		require.Nil(t, tsk.Capabilities)
		generation := gyro.RunnerGenerationForTest(runner)
		require.NotNil(t, generation)
		require.True(t, generation.ReleaseID.Valid)
		require.Equal(t, releaseID, generation.ReleaseID.ULID)
		require.Equal(t, "Human Readable Task", generation.Title.String)
	})

	t.Run("loads and binds release-owned tool selections", func(t *testing.T) {
		st, backend, err := store.OpenMock("mock:///prepare-release-tools")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, st.Close()) })

		releaseID := ulid.Make()
		release := &models.Release{Task: &models.Task{}, Environment: &models.Environment{}}
		release.ID = releaseID
		backend.OnRetrieveRelease = func(ulid.ULID) (*models.Release, error) { return release, nil }
		selectedID := mcp.ToolID(ulid.Make())
		toolSet := &testToolSet{
			definitions: []mcp.Tool{{
				ID:          selectedID,
				ServerName:  "GitHub",
				Name:        "search",
				InputSchema: json.RawMessage(`{"type":"object"}`),
			}},
			serverIDs: map[mcp.ToolID]mcp.ServerID{selectedID: mcp.ServerID(ulid.Make())},
		}
		selections := &releaseToolSelectionStub{ids: []mcp.ToolID{selectedID}}
		loader := &testToolLoader{set: toolSet}
		runner := gyro.NewRunnerWithStoreForTest(st, nil, gyro.MCPDependencies{
			Selections: selections,
			Tools:      loader,
			Usage:      testToolUsageRecorder{},
		})
		tsk := &task.Task{
			ID:           releaseID,
			Model:        task.Model{Slug: "mock/model"},
			Capabilities: []capabilities.Name{"stale__name"},
			Provider: &provider.Config{
				ID:           ulid.Make(),
				ProviderType: provider.ProviderTypeMock,
				APIType:      provider.APITypeMock,
				Credentials:  auth.NewNone(),
			},
		}
		require.NoError(t, execution.Stamp(tsk, execution.Release))

		err = runner.Prepare(context.Background(), tsk)

		require.NoError(t, err)
		require.Equal(t, releaseID, selections.releaseID)
		require.Equal(t, []mcp.ToolID{selectedID}, loader.ids)
		require.Equal(t, []capabilities.Name{"github__search"}, tsk.Capabilities)
	})

	for _, test := range []struct {
		name         string
		selectionErr error
		ids          []mcp.ToolID
		want         error
	}{
		{name: "tool selection fails", selectionErr: errors.ErrNotFound, want: errors.ErrNotFound},
		{name: "selected tools cannot execute", ids: []mcp.ToolID{ulid.Make()}, want: gyro.ErrMCPToolExecutionDependenciesRequired},
	} {
		t.Run(test.name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///prepare-release-selection")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, st.Close()) })

			releaseID := ulid.Make()
			release := &models.Release{Task: &models.Task{}, Environment: &models.Environment{}}
			release.ID = releaseID
			backend.OnRetrieveRelease = func(ulid.ULID) (*models.Release, error) { return release, nil }
			selections := &releaseToolSelectionStub{err: test.selectionErr, ids: test.ids}
			runner := gyro.NewRunnerWithStoreForTest(st, nil, gyro.MCPDependencies{Selections: selections})
			tsk := &task.Task{ID: releaseID}
			require.NoError(t, execution.Stamp(tsk, execution.Release))

			// Missing provider callbacks also catch preparation continuing after failure.
			err = runner.Prepare(context.Background(), tsk)

			require.ErrorIs(t, err, test.want)
			require.Equal(t, releaseID, selections.releaseID)
		})
	}
}

// Missing providers must fail preparation, not silently use another provider.
func TestRunnerPrepareProviderFailures(t *testing.T) {
	for _, override := range []bool{false, true} {
		name := "default provider missing"
		if override {
			name = "release override missing"
		}
		t.Run(name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///prepare-provider-failure")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, st.Close()) })

			providerID := ulid.Make()
			release := &models.Release{Task: &models.Task{}, Environment: &models.Environment{}}
			release.ID = ulid.Make()
			if override {
				release.ProviderID = ulid.NullULID{ULID: providerID, Valid: true}
			}
			backend.OnRetrieveRelease = func(id ulid.ULID) (*models.Release, error) {
				require.Equal(t, release.ID, id)
				return release, nil
			}

			// Count both lookups so an unwanted fallback cannot pass unnoticed.
			var defaultCalls, overrideCalls int
			backend.OnRetrieveDefaultProvider = func() (*models.Provider, error) {
				defaultCalls++
				return nil, errors.ErrNotFound
			}
			backend.OnRetrieveProvider = func(id sql.NamedArg) (*models.Provider, error) {
				overrideCalls++
				require.Equal(t, providerID, id.Value)
				return nil, errors.ErrNotFound
			}
			runner := gyro.NewRunnerWithStoreForTest(st, nil, gyro.MCPDependencies{})
			tsk := &task.Task{ID: release.ID}
			require.NoError(t, execution.Stamp(tsk, execution.Release))

			err = runner.Prepare(context.Background(), tsk)

			require.ErrorIs(t, err, errors.ErrNotFound)
			if override {
				require.Equal(t, 1, overrideCalls)
				require.Zero(t, defaultCalls)
			} else {
				require.Equal(t, 1, defaultCalls)
				require.Zero(t, overrideCalls)
			}
		})
	}
}

// releaseToolSelectionStub records the release ID and returns configured tool selections.
type releaseToolSelectionStub struct {
	releaseID ulid.ULID
	ids       []mcp.ToolID
	err       error
}

// ExperimentTools rejects experiment selection during release preparation.
func (s *releaseToolSelectionStub) ExperimentTools(context.Context, ulid.ULID) ([]mcp.ToolID, error) {
	return nil, errors.New("unexpected experiment tool selection")
}

// ReleaseTools records which release owns the requested selection.
func (s *releaseToolSelectionStub) ReleaseTools(_ context.Context, releaseID ulid.ULID) ([]mcp.ToolID, error) {
	s.releaseID = releaseID
	return s.ids, s.err
}

// Checks that execution metadata selects a valid policy and rejects conflicts.
func TestRunnerResolveExecutionPolicyChecksMetadata(t *testing.T) {
	for _, test := range []struct {
		name      string
		initial   execution.Kind
		value     any
		want      execution.Kind
		wantError bool
	}{
		{name: "experiment", initial: execution.Experiment, value: string(execution.Experiment), want: execution.Experiment},
		{name: "release", value: string(execution.Release), want: execution.Release},
		{name: "usage only", value: string(execution.UsageOnly), want: execution.UsageOnly},
		{name: "missing", wantError: true},
		{name: "wrong type", value: 3, wantError: true},
		{name: "unknown", value: "other", wantError: true},
		{name: "conflict", initial: execution.Experiment, value: string(execution.Release), wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			tsk := &task.Task{Metadata: metadata.Metadata{}}
			if test.value != nil {
				tsk.Metadata[execution.MetadataKey] = test.value
			}
			got, err := gyro.ResolveExecutionPolicyForTest(test.initial, tsk)
			if test.wantError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

// Rejects a task with no execution policy before accessing storage.
func TestRunnerPrepareRejectsMissingPolicyBeforeStorage(t *testing.T) {
	runner := gyro.NewRunnerWithDependenciesForTest(gyro.MCPDependencies{})
	err := runner.Prepare(context.Background(), &task.Task{})
	require.ErrorContains(t, err, "execution kind")
}

// Fails preparation when experiment generation attribution is incomplete.
func TestRunnerPrepareExperimentFailures(t *testing.T) {
	for _, test := range []struct {
		name       string
		generation *models.Generation
		modelID    ulid.ULID
		want       error
	}{
		{name: "missing generation", want: gyro.ErrExperimentRunnerGenerationRequired},
		{name: "missing model ID", generation: &models.Generation{}, want: gyro.ErrExperimentRunnerModelIDRequired},
		{name: "model lookup fails", generation: &models.Generation{}, modelID: ulid.Make(), want: errors.ErrNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///prepare-experiment-failure")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, st.Close()) })

			var lookups int
			backend.OnRetrieveModel = func(id sql.NamedArg) (*models.Model, error) {
				lookups++
				require.Equal(t, test.modelID, id.Value)
				return nil, errors.ErrNotFound
			}
			runner := gyro.NewRunnerWithAttributionForTest(st, test.generation, test.modelID)
			tsk := &task.Task{}
			require.NoError(t, execution.Stamp(tsk, execution.Experiment))

			require.ErrorIs(t, runner.Prepare(context.Background(), tsk), test.want)
			if test.modelID.IsZero() {
				require.Zero(t, lookups, "invalid attribution must not query providers")
			} else {
				require.Equal(t, 1, lookups)
			}
		})
	}
}
