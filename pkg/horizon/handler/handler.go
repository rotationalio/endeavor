package handler

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

var (
	tracer = otel.Tracer("go.rtnl.ai/endeavor/horizon")
)

type Handler struct {
	agent *horizon.Agent
	task  horizon.Task
}

func Handlers(src horizon.Importer) (handlers []Handler, err error) {
	// Load the agents to match the tasks to their agents.
	agentIDs := make(map[ulid.ULID]*horizon.Agent)
	agentSlugs := make(map[string]*horizon.Agent)
	for agent := range src.Agents() {
		for _, environment := range agent.Environments {
			for _, task := range environment.Tasks {
				if !task.ID.IsZero() {
					agentIDs[task.ID] = agent
				}

				if task.Slug != "" {
					agentSlugs[task.Slug] = agent
				}
			}
		}
	}

	// Load the tasks and create handlers for each task.
	// TODO: how do we handle task versions?
	handlers = make([]Handler, 0)
	for task := range src.Tasks() {
		handler := Handler{task: *task}

		// Attempt to find an agent associated with the task.
		if agent, ok := agentIDs[task.ID]; !task.ID.IsZero() && ok {
			handler.agent = agent
		} else if agent, ok := agentSlugs[task.Slug]; task.Slug != "" && ok {
			handler.agent = agent
		}

		handlers = append(handlers, handler)
	}

	if err = src.Err(); err != nil {
		return nil, err
	}
	return handlers, nil
}

func (h Handler) Route(r gin.IRouter) {
	for path := range h.routes() {
		r.POST(path, h.Handle)
	}
}

func (h Handler) routes() iter.Seq[string] {
	var prefixes [][]string
	if h.agent != nil {
		agentPrefixes := make([]string, 0, 2)
		if !h.agent.ID.IsZero() {
			agentPrefixes = append(agentPrefixes, h.agent.ID.String())
		}

		if h.agent.Slug != "" {
			agentPrefixes = append(agentPrefixes, h.agent.Slug)
		}

		for _, environment := range h.agent.Environments {
			for _, agentPrefix := range agentPrefixes {
				prefixes = append(prefixes, []string{agentPrefix, environment.Slug})

				// Allow production environments to be accessed with the environment.
				if environment.Slug == "production" || environment.Slug == "prod" {
					prefixes = append(prefixes, []string{agentPrefix, ""})
				}
			}
		}

	} else {
		prefixes = [][]string{{"tasks"}}
	}

	// Return only the task ID and/or slug routes if they're set.
	return func(yield func(string) bool) {
		if !h.task.ID.IsZero() {
			for _, prefix := range prefixes {
				if !yield(joinURI(append(prefix, h.task.ID.String())...)) {
					return
				}
			}
		}

		if h.task.Slug != "" {
			for _, prefix := range prefixes {
				if !yield(joinURI(append(prefix, h.task.Slug)...)) {
					return
				}
			}
		}
	}
}

// TODO: this is just a simple handler, we need more robust handling that isn't simply
// attached to the gin context for service. This is just a prototype to get us going
// on compass integration.
func (h Handler) Handle(c *gin.Context) {
	var (
		err      error
		context  map[string]any
		messages models.MessagePrompt
		output   any
	)

	kvs := teltrace.UlidAttrs("task.id", h.task.ID)
	kvs = append(kvs, teltrace.UlidAttrs("agent.id", h.agent.ID)...)
	kvs = append(kvs, teltrace.EndeavorString("agent.slug", h.agent.Slug))
	kvs = append(kvs, teltrace.EndeavorString("task.slug", h.task.Slug))
	kvs = append(kvs, teltrace.EndeavorString("task.version", h.task.Version.String()))
	kvs = append(kvs, teltrace.EndeavorString("llm.slug", h.task.LLM.Slug))

	ctx, _, spanEnd := teltrace.StartSpan(c.Request.Context(), tracer, "horizon.handler.handle", trace.WithAttributes(kvs...))
	defer func() { spanEnd("horizon handler completed", err) }()

	// Load the JSON payload from the request body
	// TODO: handle other mime types
	// TODO: validate the input using the input schema
	if err = c.BindJSON(&context); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse input payload"))
		return
	}

	// TODO: move prompt handling to the task prompt instead of the database prompt
	prompts := make(models.Prompts, 0, len(h.task.Prompts))
	for _, prompt := range h.task.Prompts {
		// TODO: ensure we're sorted by index
		prompts = append(prompts, &models.Prompt{
			Index:    prompt.Index,
			Role:     prompt.Role,
			Template: prompt.Template,
			Renderer: prompt.Renderer,
		})
	}

	// Render the prompt
	if messages, err = prompts.Render(context); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not render prompts"))
		return
	}

	// Execute the inference
	// TODO: better error handling
	if output, err = h.inference(ctx, messages); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not execute inference"))
		return
	}

	// Return the output based on the MIME type
	// TODO: handle other mime types and better mime handling
	switch h.task.Output.MimeType {
	case enum.MimeTypeTextPlain:
		c.String(http.StatusOK, output.(string))
	case enum.MimeTypeApplicationJSON:
		c.JSON(http.StatusOK, output)
	}

	c.JSON(http.StatusOK, h.task)
}

func (h Handler) inference(ctx context.Context, messages models.MessagePrompt) (_ any, err error) {
	// TODO: get the API key from the client config
	conf := config.Get()

	// TODO: use the client factory instead of creating a per-task client
	var client inference.Client
	if client, err = inference.New(conf.Inference); err != nil {
		return nil, err
	}

	// TODO directly use the LLM model instead of the databaser model
	opts := []ai.Option{
		ai.ReturnUsage(),
		ai.WithParams(h.task.LLM.Params),
		ai.WithAPIKey(conf.Inference.APIKey),
	}

	// TODO: handle MCP tools

	// Execute the inference
	// TODO: handle the mcp tool loop
	var response *ai.ChatResponse
	if response, err = client.ChatComplete(ctx, h.task.LLM.Slug, messages.Messages(), opts...); err != nil {
		return nil, err
	}

	if len(response.Choices) == 0 {
		return nil, ai.ErrNoCompletions
	}

	// TODO: collect multiple generations here?
	outputs := response.Choices[0].Message.Content
	if h.task.Output.MimeType == enum.MimeTypeApplicationJSON {
		outputs = strings.TrimPrefix(outputs, "```json")
		outputs = strings.TrimSuffix(outputs, "```")

		// TODO: enforce output schema validation
		outobj := make(map[string]any)
		if err = json.Unmarshal([]byte(outputs), &outobj); err != nil {
			return nil, err
		}
		return outobj, nil
	}

	return outputs, nil
}

//============================================================================
// Helper Functions
//============================================================================

func joinURI(parts ...string) string {
	sb := &strings.Builder{}
	for i, part := range parts {
		if part != "" {
			sb.WriteString(part)
			if i < len(parts)-1 {
				sb.WriteString("/")
			}
		}
	}
	return sb.String()
}
