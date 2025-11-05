package flask

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

var (
	queueDelay = 600 * time.Millisecond
	checkDelay = 150 * time.Second
)

// Flask is a handler for managing experiment runs. It is constructed with the same
// store and queue as the server, but does not depend on the server itself. The server
// can then request that this object handle requests for experiment runs and it manages
// the experiment run lifecycle.
type Flask struct {
	store  store.Store
	queue  *radish.TaskManager
	router inference.Client
}

// Create a new Flask handler.
func New(store store.Store, queue *radish.TaskManager, router inference.Client) (*Flask, error) {
	return &Flask{
		store:  store,
		queue:  queue,
		router: router,
	}, nil
}

// Run checks the state of an experiment and determine is if can be run. If so it
// creates an experimental run record in the database and enqueues the required
// inference tasks needed to finish the execution of the experiment.
func (f *Flask) Run(ctx context.Context, experimentID ulid.ULID) (err error) {
	log := logger.Tracing(ctx)
	log.Debug().Str("experiment_id", experimentID.String()).Msg("starting experiment run")

	var tx txn.Txn
	if tx, err = f.store.Begin(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	var experiment *models.Experiment
	if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
		return err
	}

	// Can we run this experiment?
	var tasks []radish.Task
	if experiment.Status == enum.ExperimentStatusReady {
		if tasks, err = f.run(ctx, tx, experiment); err != nil {
			log.Error().Err(err).Str("experiment_id", experiment.ID.String()).Msg("could not run experiment")
			return err
		}
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	// Ensure that we enqueue the tasks after the transaction has been committed.
	for _, task := range tasks {
		switch task.(type) {
		case *GenerationTask:
			if err = f.queue.Delay(queueDelay, task, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff())); err != nil {
				return err
			}
		case *CheckExperimentStatusTask:
			if err = f.queue.Delay(checkDelay, task, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff())); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown task type: %T", task)
		}
	}

	log.Debug().Str("experiment_id", experiment.ID.String()).Msg("experiment run started")
	return nil
}

func (f *Flask) run(ctx context.Context, tx txn.Txn, experiment *models.Experiment) (out []radish.Task, err error) {
	// Check if the experiment is runnable.
	if _, err = experiment.IsRunnable(); err != nil {
		return nil, err
	}

	// Fetch the LLM to be used for the experiment.
	// NOTE: the LLM is fetched into memory and remains in memory until all generations
	// are complete; this is to ensure changes to the LLM model do not affect the run.
	// However, this does represent a potential memory leak since the pointer to this
	// LLM is shared across go routines. Tasks must enure that they nil out their LLM
	// pointer when they are done with it so the garbage collector can reclaim the memory.
	var llm *models.LLM
	if llm, err = tx.RetrieveLLM(experiment.LLMID); err != nil {
		return nil, err
	}

	// Activate the LLM by setting the model parameters and retrieving the API key from the environment.
	llm.SetParameters(experiment.ModelParams)
	llm.APIKey()

	// Create the database record for the experimental run
	run := &models.Run{
		ExperimentID: experiment.ID,
		Status:       enum.TaskStatusRunning,
	}

	if err = tx.CreateRun(run); err != nil {
		return nil, err
	}

	// Telemetry metric
	telemetry.RunsCreatedCounter.Add(ctx, 1, metric.WithAttributes(
		semconv.UserID("TODO"),            //FIXME: add user ID here
		semconv.ServiceInstanceID("TODO"), //FIXME: organization ID here
		//FIXME: other attributes?
	))

	// Update the experiment status and the experiment
	experiment.Status = enum.ExperimentStatusActive
	if err = tx.UpdateExperiment(experiment); err != nil {
		return nil, err
	}

	// Enqueue the tasks needed to complete the experiment run.
	// TODO: handle pagination if there are a lot of test cases.
	var testcases *models.TestCasePage
	if testcases, err = tx.ListTestCases(experiment.TaskID, nil); err != nil {
		return nil, err
	}

	// If there are no test cases, this experiment is not runable.
	if len(testcases.TestCases) == 0 {
		return nil, errors.ErrNoTestCases
	}

	out = make([]radish.Task, 0, len(testcases.TestCases)+1)
	for _, testcase := range testcases.TestCases {
		// Create the run task record in the database.
		runTask := &models.RunTask{
			RunID:      run.ID,
			TestCaseID: testcase.ID,
			Status:     enum.TaskStatusRunning,
		}
		if err = tx.CreateRunTask(runTask); err != nil {
			return nil, err
		}

		// Create a task to generate the output for this test case.
		task := &GenerationTask{
			Task:  runTask,
			LLM:   llm,
			flask: f,
		}
		out = append(out, task)
	}

	// Enqueue a task to check the status of the experiment run.
	out = append(out, &CheckExperimentStatusTask{
		RunID: run.ID,
		flask: f,
	})
	return out, nil
}

// RunAll runs all ready experiments that have been defined for a specific task.
func (f *Flask) RunAll(ctx context.Context, taskID ulid.ULID) (err error) {
	log := logger.Tracing(ctx)
	log.Debug().Str("task_id", taskID.String()).Msg("running all ready experiments for task")

	var tx txn.Txn
	if tx, err = f.store.Begin(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	var task *models.Task
	if task, err = tx.RetrieveTask(taskID); err != nil {
		return err
	}

	// Create a new run for each experiment that is in the ready state.
	// TODO: deal with pagination if there are a lot of experiments.
	var tasks []radish.Task
	var experiments *models.ExperimentPage
	if experiments, err = tx.ListExperiments(task.ID, nil); err != nil {
		return err
	}

	for _, experiment := range experiments.Experiments {
		if experiment.Status == enum.ExperimentStatusReady {
			var subtasks []radish.Task
			if subtasks, err = f.run(ctx, tx, experiment); err != nil {
				// Log the error and continue with the next experiment.
				// NOTE: if the experiment is ready but not runable, we do not return an
				// error since the experiment was created successfully, just not run. The
				// user will have to mark the experiment as a draft and re-run it again.
				log.Error().Err(err).Str("experiment_id", experiment.ID.String()).Msg("could not run experiment")
			}
			tasks = append(tasks, subtasks...)
		}
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	// Ensure that we enqueue the tasks after the transaction has been committed.
	for _, task := range tasks {
		switch task.(type) {
		case *GenerationTask:
			if err = f.queue.Delay(queueDelay, task, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff())); err != nil {
				return err
			}
		case *CheckExperimentStatusTask:
			if err = f.queue.Delay(checkDelay, task, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff())); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown task type: %T", task)
		}
	}

	log.Debug().Str("task_id", taskID.String()).Str("task", task.Name).Msg("started all ready experiments for task")
	return nil
}
