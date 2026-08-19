package horizon

import (
	"context"
	"encoding/json"
	"io"
	"iter"
	"log/slog"
	"sort"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/params"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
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

// If the runner implements this interface, it will be used to pre-process the input
// before it is rendered into prompts. This is useful for adding additional context
// or metadata to the input or managing any attachments with the input.
type InputPreProcessor interface {
	Process(*Input) (*Input, error)
}

// If the runner implements this interface, it will be used to pre-process the context
// before it is rendered into prompts. Generally speaking this is done to convert the
// context into a renderable format or to validate the context matches some schema, or
// otherwise preparing the context for rendering.
type ContextPreProcessor interface {
	PreProcess(Context) (Context, error)
}

// Runners can optionally implement the render interface to prepare the input being
// sent to the LLM. If a runner does not implement this interface, the prompts will be
// rendered using the default renderer.
type Renderer interface {
	Render(Prompts, Context) ([]Message, error)
}

// InputGuards are used to validate the input before it is sent to the LLM, particularly
// to detect security or privacy issues that should be prevented from being sent to the
// the LLM. The InputGuard interface is used to validate every request, even tool calls
// before being sent to the LLM.
type InputGuard interface {
	ProtectInput(*Request) error
}

// OutputGuards are used to validate LLM output responses to ensure that they are not
// leaking sensitive information or other data that should not be returned to the user.
// The OutputGuard is applied to every LLM response, even ones that are requesting tool
// calls or other intermediate responses.
type OutputGuard interface {
	ProtectOutput(*Response) error
}

//============================================================================
// Import/Export Interface Definition
//============================================================================

// Exporter is used to load agents and tasks from a source such as a file or a database.
type Exporter interface {
	io.Closer
	Agents() iter.Seq[*Agent]
	Tasks() iter.Seq[*Task]
	Err() error
}

// Importer is used to save agents and tasks into a destination such as a file or a database.
type Importer interface {
	io.Closer
	Agent(...*Agent) error
	Task(...*Task) error
}

//============================================================================
// Import/Export Implementation
//============================================================================

// Transfer the agents and tasks from the source importer to the destination exporter.
func Transfer(src Exporter, dst Importer) error {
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
//
// Order of Execution:
//  1. [Runner.Prepare]
//  2. (optional) [InputPreProcessor.Process]
//  3. (optional) [ContextPreProcessor.PreProcess]
//  4. (optional) [Renderer.Render]
//  5. [Generate]
//     a. (optional) [InputGuard.ProtectInput]
//     b. [Runner.Generate]
//     c. (optional) [OutputGuard.ProtectOutput]
//  6. [Runner.Finalize]
func Run(ctx context.Context, input *Input, task *Task, runner Runner) (result *Result, err error) {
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

	// Step 1a: Input Pre-Processing Before Rendering
	if preprocessor, ok := runner.(InputPreProcessor); ok {
		if input, err = preprocessor.Process(input); err != nil {
			return nil, err
		}
	}

	// Step 1b: Context Pre-Processing Before Rendering
	if preprocessor, ok := runner.(ContextPreProcessor); ok {
		if input.Context, err = preprocessor.PreProcess(input.Context); err != nil {
			return nil, err
		}
	}

	// This is a long running operation, check if the context is done.
	if err = ctx.Err(); err != nil {
		return nil, err
	}

	// Create the request object to send the first LLM message.
	request := &Request{
		Model:        task.Model.Slug,
		Params:       params.New(task.Model.Params),
		Attachments:  input.Attachments,
		OutputSchema: task.Output,
	}

	// Step 2: Render the prompts.
	if renderer, ok := runner.(Renderer); ok {
		if request.Input, err = renderer.Render(task.Prompts, input.Context); err != nil {
			return nil, err
		}
	} else {
		// Use the default renderer to render the prompts.
		if request.Input, err = Render(task.Prompts, input.Context); err != nil {
			return nil, err
		}
	}

	// This is a long running operation, check if the context is done.
	if err = ctx.Err(); err != nil {
		return nil, err
	}

	// TODO: Step 3: Execute the tool calling and inference loop.
	// TODO: The code below is only one pass of the tool calling and inference loop.
	var response *Response
	if response, err = Generate(ctx, request, runner); err != nil {
		return nil, err
	}

	// TODO: Better result handling and aggregation of responses.
	// TODO: Identify any used capabilities and add them to the result.
	// TODO: Action log for explainability and traceability including all requests and responses.
	// TODO: Handle attachments and mime type better.
	// TODO: Identify the params that were actually used by the LLM and add them to the result.
	result.Attachments = response.Attachments
	if len(response.Output) == 0 && len(response.Attachments) == 0 {
		return nil, errors.ErrNoModelOutput
	}

	// TODO: Handle multiple outputs better.
	// TODO: Better type handling and JSON handling for output content.
	if task.Output != nil && task.Output.MimeType.IsImage() {
		result.MimeType = task.Output.MimeType
		if len(response.Attachments) > 0 && !response.Attachments[0].MimeType.IsUnknown() {
			result.MimeType = response.Attachments[0].MimeType
		}
		if len(response.Output) > 0 {
			result.Output = response.Output[0].Content
		}
	} else if len(response.Output) == 0 {
		return nil, errors.ErrNoModelOutput
	} else {
		output := response.Output[0]
		if task.Output != nil && (task.Output.MimeType == media.ApplicationJSON || task.Output.MimeType == media.ApplicationSchemaJSON) {
			// TODO: Handle output strings that have markdown backticks e.g. ```json
			result.MimeType = media.ApplicationJSON
			result.Output = json.RawMessage(output.Content)
		} else {
			result.MimeType = media.TextPlain
			result.Output = output.Content
		}
	}

	result.Usage = response.Usage
	result.LLM = Model{
		Slug:   response.Model,
		Params: task.Model.Params,
	}

	// Step 4: Finalize the runner for the task.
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

var (
	rendererCache *render.Cache
	renderInit    sync.Once
	renderErr     error
)

// The default renderer uses a cache to avoid repeated parsing of the same template.
// NOTE: that the data context is passed to every single prompt template.
func Render(prompts Prompts, context Context) (input []Message, err error) {
	// Ensure the renderer cache is initialized only once.
	renderInit.Do(func() {
		config, _ := GetConfig()
		size := config.RendererCacheSize

		if rendererCache, renderErr = render.NewCache(size, nil); renderErr != nil {
			slog.Error("could not initialize renderer cache", slog.Any("error", renderErr))
		}
	})

	if renderErr != nil {
		return nil, renderErr
	}

	// TODO: This will create a race condition if Task.Prompts is accessed concurrently.
	// To deal with this, we may have to simply return an error if the prompts are not sorted.
	// and sort the prompts when they are loaded from disk or the database.
	// TODO: see prompts.IsSorted() to prevent sorting if not required.
	// NOTE: we do not enforce an index order requirement, which is why we sort rather
	// than inserting messages by their index (otherwise if there were duplicate
	// indices, the message would be overwritten).
	sort.Slice(prompts, func(i, j int) bool {
		return prompts[i].Index < prompts[j].Index
	})

	// Render the prompts into LLM message inputs.
	input = make([]Message, 0, len(prompts))
	for _, prompt := range prompts {
		var rendered string
		if rendered, err = rendererCache.Render(prompt.Renderer, prompt.Template, context); err != nil {
			return nil, err
		}

		input = append(input, Message{
			Role:    prompt.Role,
			Content: rendered,
		})
	}

	return input, nil
}

// A single generation pass to the LLM. This applies the input guardrails, executes
// the generation with the LLM, applies the output guardrails, then returns the response.
// If any error occurs during the generation or the guardrails, an error is returned.
func Generate(ctx context.Context, request *Request, runner Runner) (response *Response, err error) {
	// Input Guardrails
	if guard, ok := runner.(InputGuard); ok {
		if err = guard.ProtectInput(request); err != nil {
			return nil, err
		}
	}

	// Execute LLM and Tool Calling Requests
	if response, err = runner.Generate(ctx, request); err != nil {
		return nil, err
	}

	// Output Guardrails
	if guard, ok := runner.(OutputGuard); ok {
		if err = guard.ProtectOutput(response); err != nil {
			return nil, err
		}
	}

	return response, nil
}
