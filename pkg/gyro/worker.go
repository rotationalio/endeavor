package gyro

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"

	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

const (
	maxTaskAttempts          = 3
	kindEnqueueExperiment    = "gyro.experiment.enqueue"
	kindExperimentGeneration = "gyro.experiment.generation"
)

//============================================================================
// Enqueue Experiment Tasks
//============================================================================

type EnqueueExperiment struct {
	ExperimentID ulid.ULID `json:"experiment"`
	EnqueueAll   bool      `json:"enqueue_all"`
}

func (e *EnqueueExperiment) Kind() string {
	return kindEnqueueExperiment
}

type ExperimentEnqueuer struct {
	radish.WorkerDefaults[*EnqueueExperiment]
}

func (w *ExperimentEnqueuer) Retry(info *radish.TaskInfo[*EnqueueExperiment]) *radish.Retry {
	if info.Attempts >= maxTaskAttempts {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *ExperimentEnqueuer) Do(ctx context.Context, info *radish.TaskInfo[*EnqueueExperiment]) (err error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return errors.ErrGyroNotInitialized
	}

	// Update the status of the experiment.
	if err = gyro.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) (terr error) {
		// Fetch all the test cases associated with the experiment.
		query := filter.Where("experiment_id", tidal.Eq, info.Task.ExperimentID)

		// If we're not enqueuing all the test cases, only include test cases that are pending.
		if !info.Task.EnqueueAll {
			query = query.And("status", tidal.Eq, status.Pending)
		}

		// Materialize the rows before enqueueing or updating anything. Keeping
		// the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var testcases []*models.ExperimentTestCase
		if testcases, terr = tx.MaterializeExperimentTestCases(query); terr != nil {
			return terr
		}

		// Iterate over the test cases and enqueue them.
		for _, etc := range testcases {
			task := &ExperimentGeneration{
				ExperimentID:      etc.ExperimentID,
				TestCaseVersionID: etc.TestCaseVersionID,
			}

			if etc.RadishID.Int64, terr = daikon.Enqueue(ctx, task); terr != nil {
				return terr
			}
			etc.RadishID.Valid = etc.RadishID.Int64 > 0

			// Update the status of the test case to pending.
			etc.Status = status.Pending
			if terr = tx.UpdateExperimentTestCase(etc); terr != nil {
				return terr
			}
		}

		// Update the status of the experiment.
		if terr = tx.UpdateExperimentStatus(info.Task.ExperimentID); terr != nil {
			return terr
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

//============================================================================
// Experiment Generation
//============================================================================

type ExperimentGeneration struct {
	ExperimentID      ulid.ULID `json:"experiment"`
	TestCaseVersionID ulid.ULID `json:"testcase"`

	// Prevent another inference attempt when saving the result or recording usage
	// fails. Do sets this flag; Radish checks it in Retry after Do returns. Don't
	// set it on a new task.
	stopRetry bool
}

func (e *ExperimentGeneration) Kind() string {
	return kindExperimentGeneration
}

type ExperimentGenerator struct {
	radish.WorkerDefaults[*ExperimentGeneration]
}

func (w *ExperimentGenerator) Retry(info *radish.TaskInfo[*ExperimentGeneration]) *radish.Retry {
	if info.Task.stopRetry || info.Attempts >= maxTaskAttempts {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *ExperimentGenerator) Do(ctx context.Context, info *radish.TaskInfo[*ExperimentGeneration]) (err error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return errors.ErrGyroNotInitialized
	}

	var (
		etc        *models.ExperimentTestCase
		generation *models.Generation
		claimed    bool
	)

	// Step 1: Load and claim the test case before invoking the provider. A retry
	// from this task retains its claim; duplicate tasks exit without generating.
	if err = gyro.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) (terr error) {
		// Fetch the experiment test case association.
		if etc, terr = tx.RetrieveExperimentTestCase(info.Task.ExperimentID, info.Task.TestCaseVersionID); terr != nil {
			return terr
		}

		// Claim execution only if no other task owns this association, or if this
		// task is retrying an earlier failed attempt.
		if claimed, terr = tx.ClaimExperimentTestCaseGeneration(etc, info.ID); terr != nil {
			return terr
		}
		if !claimed {
			return nil
		}

		// Update the status of the experiment
		etc.Experiment.Status = enum.ExperimentStatusActive
		if terr = tx.UpdateExperiment(etc.Experiment); terr != nil {
			return terr
		}

		return nil
	}); err != nil {
		return err
	}
	if !claimed {
		return nil
	}

	info.Task.stopRetry = false

	// Step 2: Execute the Horizon runner via Gyro.
	if generation, err = gyro.ExecuteExperiment(ctx, etc); err != nil {
		// Keep the test case running while Radish retries it. On the final attempt,
		// mark it failed and reconcile the parent experiment in one transaction.
		var finalizeErr *finalizationError
		info.Task.stopRetry = errors.As(err, &finalizeErr)
		if info.Task.stopRetry || info.Attempts >= maxTaskAttempts {
			if generation != nil {
				etc.GenerationID = ulid.NullULID{ULID: generation.ID, Valid: !generation.ID.IsZero()}
			}

			etc.Status = status.Failed
			if generation != nil && !generation.Error.Valid {
				// Inference succeeded; an accounting error must not turn its
				// persisted result into a failed generation or trigger inference again.
				etc.Status = status.Succeeded
			}
			if dberr := gyro.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) error {
				if dberr := tx.UpdateExperimentTestCase(etc); dberr != nil {
					return dberr
				}
				return tx.UpdateExperimentStatus(info.Task.ExperimentID)
			}); dberr != nil {
				rlog.ErrorContext(ctx, "failed to update experiment test case", slog.Any("error", dberr))
			}
		}

		return err
	}

	// Step 3: Update the status and save the experiment test case.
	etc.Status = status.Succeeded
	etc.GenerationID = ulid.NullULID{ULID: generation.ID, Valid: !generation.ID.IsZero()}
	if err = gyro.db.UpdateExperimentTestCase(ctx, etc); err != nil {
		info.Task.stopRetry = true
		return err
	}

	// Step 4: TODO: run any computed metrics against the output.

	// Step 5: Check if the experiment is complete and update its status.
	if err = gyro.db.UpdateExperimentStatus(ctx, info.Task.ExperimentID); err != nil {
		info.Task.stopRetry = true
		return err
	}

	return nil
}

//============================================================================
// Register Workers
//============================================================================

var (
	registerOnce sync.Once
)

func registerWorkers() {
	registerOnce.Do(func() {
		if err := daikon.Register(&ExperimentEnqueuer{}); err != nil {
			rlog.FatalAttrs(
				context.Background(),
				"failed to register experiment enqueuer worker",
				slog.Any("err", err),
			)
		}

		if err := daikon.Register(&ExperimentGenerator{}); err != nil {
			rlog.FatalAttrs(
				context.Background(),
				"failed to register experiment generation worker",
				slog.Any("err", err),
			)
		}
	})
}
