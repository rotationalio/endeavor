package refresh

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Refresh Scheduling
//=============================================================================

// Disabled or user-action integrations are skipped, unknown/pending/
// initializing integrations run immediately, and connected integrations run
// after their configured interval.
func TestShouldQueueIntegrationRefresh(t *testing.T) {
	// Set up a fixed clock and the interval used by the controller.
	now := time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC)
	interval := time.Hour

	tests := []struct {
		name        string
		integration *models.Integration
		wantQueue   bool
	}{
		{
			name: "nil integration",
		},
		{
			name: "disabled",
			integration: &models.Integration{
				Status: provider.StatusDisabled,
			},
		},
		{
			name: "authorization required",
			integration: &models.Integration{
				Status: provider.StatusAuthRequired,
			},
		},
		{
			name: "registration required",
			integration: &models.Integration{
				Status: provider.StatusRegRequired,
			},
		},
		{
			name: "unknown status",
			integration: &models.Integration{
				Status:      provider.StatusUnknown,
				LastRefresh: fields.Time(now.Add(time.Hour)),
			},
			wantQueue: true,
		},
		{
			name: "pending status",
			integration: &models.Integration{
				Status:      provider.StatusPending,
				LastRefresh: fields.Time(now.Add(time.Hour)),
			},
			wantQueue: true,
		},
		{
			name: "initializing status",
			integration: &models.Integration{
				Status:      provider.StatusInitializing,
				LastRefresh: fields.Time(now.Add(time.Hour)),
			},
			wantQueue: true,
		},
		{
			name: "recently refreshed",
			integration: &models.Integration{
				Status:      provider.StatusConnected,
				LastRefresh: fields.Time(now.Add(-59 * time.Minute)),
			},
		},
		{
			name: "refresh interval elapsed",
			integration: &models.Integration{
				Status:      provider.StatusConnected,
				LastRefresh: fields.Time(now.Add(-time.Hour)),
			},
			wantQueue: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.wantQueue, shouldQueueIntegrationRefresh(test.integration, interval, now))
		})
	}
}

// A configured clock gives controller tests a stable scheduling timestamp.
func TestControllerConfigUsesConfiguredClock(t *testing.T) {
	// Set up the clock value returned by the controller configuration.
	expected := time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC)
	config := ControllerConfig{Now: func() time.Time { return expected }}

	// Assert that the controller reads the injected time unchanged.
	require.Equal(t, expected, config.now())
}

// The controller queues only integrations that need refreshing and schedules
// its next run at the configured interval.
func TestControllerWorkerQueuesDueIntegrationsAndSchedulesNextCycle(t *testing.T) {
	// Set up integrations covering disabled, fresh, and due states.
	now := time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC)
	dueID := ulid.MakeSecure()
	due := &models.Integration{
		Status:      provider.StatusConnected,
		LastRefresh: fields.Time(now.Add(-time.Hour)),
	}
	due.ID = dueID
	integrations := []*models.Integration{
		{Status: provider.StatusDisabled},
		{
			Status:      provider.StatusConnected,
			LastRefresh: fields.Time(now.Add(-30 * time.Minute)),
		},
		due,
	}
	var queued []ulid.ULID
	var scheduled time.Time
	worker := NewControllerWorker(func(context.Context) ([]*models.Integration, error) {
		return integrations, nil
	}, ControllerConfig{
		RefreshControllerInterval:  time.Minute,
		IntegrationRefreshInterval: time.Hour,
		Now:                        func() time.Time { return now },
	})
	worker.enqueueRefresh = func(_ context.Context, integrationID ulid.ULID) error {
		queued = append(queued, integrationID)
		return nil
	}
	worker.scheduleNext = func(_ context.Context, _ *radish.TaskInfo[*RefreshControllerTask], executeAfter time.Time) error {
		scheduled = executeAfter
		return nil
	}
	info := &radish.TaskInfo[*RefreshControllerTask]{
		TaskMeta: &radishmodels.TaskMeta{ID: 1},
		Task:     &RefreshControllerTask{},
	}

	// Run one controller cycle.
	err := worker.Do(context.Background(), info)
	require.NoError(t, err)

	// Assert that the due integration was queued and the next cycle was scheduled.
	require.Equal(t, []ulid.ULID{dueID}, queued)
	require.Equal(t, now.Add(time.Minute), scheduled)
}

// The controller does not retry work failures, but delegates scheduling
// failures to Radish's configured retry policy.
func TestControllerWorkerRetryPolicy(t *testing.T) {
	worker := NewControllerWorker(nil, ControllerConfig{})
	tests := []struct {
		name        string
		lastError   string
		wantDefault bool
	}{
		{
			name:      "listing failure",
			lastError: "database unavailable",
		},
		{
			name:      "refresh enqueue failure",
			lastError: "queue unavailable",
		},
		{
			name:      "invalid configuration",
			lastError: "MCP refresh controller intervals must be positive",
		},
		{
			name:        "next cycle scheduling failure",
			lastError:   errControllerSchedule.Error() + ": queue unavailable",
			wantDefault: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			info := &radish.TaskInfo[*RefreshControllerTask]{
				TaskMeta: &radishmodels.TaskMeta{
					Errors: radishmodels.AttemptErrors{{
						Error: test.lastError,
					}},
				},
				Task: &RefreshControllerTask{},
			}

			retry := worker.Retry(info)
			if test.wantDefault {
				require.Nil(t, retry)
				return
			}
			require.NotNil(t, retry)
			require.False(t, retry.Retry)
		})
	}
}

// A controller failure still schedules the next periodic cycle so a transient
// store error does not permanently stop catalog refreshes.
func TestControllerWorkerSchedulesNextCycleAfterListingFailure(t *testing.T) {
	// Set up a fixed controller clock and a lister that fails.
	now := time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC)
	worker := NewControllerWorker(func(context.Context) ([]*models.Integration, error) {
		return nil, errRunnerUnavailable
	}, ControllerConfig{
		RefreshControllerInterval:  time.Minute,
		IntegrationRefreshInterval: time.Hour,
		Now:                        func() time.Time { return now },
	})
	var scheduled time.Time
	worker.scheduleNext = func(_ context.Context, _ *radish.TaskInfo[*RefreshControllerTask], executeAfter time.Time) error {
		scheduled = executeAfter
		return nil
	}
	info := &radish.TaskInfo[*RefreshControllerTask]{
		TaskMeta: &radishmodels.TaskMeta{ID: 1},
		Task:     &RefreshControllerTask{},
	}

	// Run the failing controller cycle.
	err := worker.Do(context.Background(), info)

	// Assert that the original error is returned and the next cycle was scheduled.
	require.ErrorIs(t, err, errRunnerUnavailable)
	require.Equal(t, now.Add(time.Minute), scheduled)
}
