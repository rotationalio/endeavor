package horizon

import (
	"context"
	"io"
	"iter"
	"time"

	"go.opentelemetry.io/otel"
)

var (
	tracer = otel.Tracer("go.rtnl.ai/endeavor/horizon")
)

//============================================================================
// Horizon Interface Definition
//============================================================================

// A horizon runner defines the methods required to execute a task. Horizon execution
// uses the runner to manage the execution process and to provide a consistent interface
// to the results and the audit logging.
type Runner interface {
	// The prepare method will always be called first allowing the runner to get access
	// to the task configuration and to perform any necessary setup. Task validation
	// should occur at this step as in general, the runner should error as early as
	// possible in the task flow.
	Prepare(context.Context, *Task) error

	// Execute an LLM generation or model inference request to the runner backend.
	Generate(context.Context, *Request) (*Response, error)

	// The finalize method will always be called last allowing the runner to perform any
	// necessary cleanup or modify the results of the task execution.
	Finalize(context.Context, *Result) error
}

// Runners can optionally implement the render interface to prepare the input being
// sent to the LLM.
type Renderer[T LLMInput] interface {
	Render(Prompts, map[string]any) (T, error)
}

//============================================================================
// Import/Export Interface Definition
//============================================================================

type Importer interface {
	io.Closer
	Agents() iter.Seq[*Agent]
	Tasks() iter.Seq[*Task]
	Err() error
}

type Exporter interface {
	io.Closer
	Agent(...*Agent) error
	Task(...*Task) error
}

//============================================================================
// Import/Export Implementation
//============================================================================

// Transfer the agents and tasks from the source importer to the destination exporter.
func Transfer(src Importer, dst Exporter) error {
	// Transfer the agents from the source importer to the destination exporter.
	for agent := range src.Agents() {
		if err := dst.Agent(agent); err != nil {
			return err
		}
	}

	// Transfer the tasks from the source importer to the destination exporter.
	for task := range src.Tasks() {
		if err := dst.Task(task); err != nil {
			return err
		}
	}

	return src.Err()
}

//============================================================================
// Run a task using horizon.
//============================================================================

// Executes the specified task using the provided runner and input context.
func Run(ctx context.Context, task *Task, runner Runner) (result *Result, err error) {
	// Step 0: Prepare the runner for the task.
	if err = runner.Prepare(ctx, task); err != nil {
		return nil, err
	}

	// This is a long running operation, check if the context is done.
	if err = ctx.Err(); err != nil {
		return nil, err
	}

	// Create the result object and execute the task.
	result = &Result{
		Started: time.Now(),
	}

	// TODO: Step 1: Context Processing Before Rendering

	// Step 2: Render the prompts.
	if result.Input, err = Render(task, runner); err != nil {
		return nil, err
	}

	// This is a long running operation, check if the context is done.
	if err = ctx.Err(); err != nil {
		return nil, err
	}

	// TODO: Step 3: Input Guardrails

	// TODO: Step 4: Execute LLM and Tool Calling Requests

	// TODO: Step 5: Output Guardrails

	// Step 6: Finalize the runner for the task.
	result.Finished = time.Now()
	if err = runner.Finalize(ctx, result); err != nil {
		return nil, err
	}

	// This is a long running operation, check if the context is done.
	if err = ctx.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func Render(task *Task, runner any) (input []Message, err error) {
	return input, nil
}
