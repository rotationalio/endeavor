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
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

const (
	maxExperimentGenerationAttempts = 3
	kindExperimentGeneration        = "gyro.experiment.generation"
)

//============================================================================
// Experiment Generation
//============================================================================

type ExperimentGeneration struct {
	ExperimentID      ulid.ULID `json:"experiment"`
	TestCaseVersionID ulid.ULID `json:"testcase"`
}

func (e *ExperimentGeneration) Kind() string {
	return kindExperimentGeneration
}

type ExperimentGenerator struct {
	radish.WorkerDefaults[*ExperimentGeneration]
}

func (w *ExperimentGenerator) Retry(info *radish.TaskInfo[*ExperimentGeneration]) *radish.Retry {
	if info.Attempts >= maxExperimentGenerationAttempts {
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
	)

	// Step 1: Load the required resources from the database and update the status.
	if err = gyro.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) (terr error) {
		// Fetch the experiment test case association.
		if etc, terr = tx.RetrieveExperimentTestCase(info.Task.ExperimentID, info.Task.TestCaseVersionID); terr != nil {
			return terr
		}

		// Update the status of the experiment test case.
		etc.Status = status.Running
		etc.RadishID = sql.NullInt64{Int64: info.ID, Valid: true}
		if terr = tx.UpdateExperimentTestCase(etc); terr != nil {
			return terr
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

	// Step 2: Execute the Horizon runner via Gyro.
	if generation, err = gyro.ExecuteExperiment(ctx, etc); err != nil {
		// Update the experiment test case with the execution error.
		if generation != nil {
			etc.GenerationID = ulid.NullULID{ULID: generation.ID, Valid: !generation.ID.IsZero()}
		}

		etc.Status = status.Failed
		if dberr := gyro.db.UpdateExperimentTestCase(ctx, etc); dberr != nil {
			rlog.ErrorContext(ctx, "failed to update experiment test case", slog.Any("error", dberr))
		}

		return err
	}

	// Step 3: Update the status and save the experiment test case.
	etc.Status = status.Succeeded
	etc.GenerationID = ulid.NullULID{ULID: generation.ID, Valid: !generation.ID.IsZero()}
	if err = gyro.db.UpdateExperimentTestCase(ctx, etc); err != nil {
		return err
	}

	// Step 4: TODO: run any computed metrics against the output.

	// Step 5: Check if the experiment is complete and update its status.
	if err = gyro.db.UpdateExperimentStatus(ctx, info.Task.ExperimentID); err != nil {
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
		if err := daikon.Register(&ExperimentGenerator{}); err != nil {
			rlog.FatalAttrs(
				context.Background(),
				"failed to register experiment generation worker",
				slog.Any("err", err),
			)
		}
	})
}
