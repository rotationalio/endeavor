package horizon

import (
	"fmt"
	"iter"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

var (
	tracer = otel.Tracer("go.rtnl.ai/endeavor/horizon")
)

// Task handler for a single task.
type Handler struct {
	agent *horizon.Agent
	task  horizon.Task
}

// Loads the set of task handlers from the source exporter.
func Handlers(src horizon.Exporter) (handlers []Handler, err error) {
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
	// TODO: how do we handle Releases?
	handlers = make([]Handler, 0)
	for task := range src.Tasks() {
		if err := task.Validate(); err != nil {
			return nil, fmt.Errorf("invalid Horizon task %q: %w", taskSlug(task), err)
		}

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

// taskSlug returns a useful identifier for validation errors, including when the
// exporter unexpectedly returns a nil task.
func taskSlug(task *horizon.Task) string {
	if task == nil {
		return "<nil>"
	}
	if task.Slug != "" {
		return task.Slug
	}
	return task.ID.String()
}

// Registers this handler's task routes on the provided [gin.IRouter].
func (h Handler) Route(r gin.IRouter) {
	for path := range h.Routes() {
		r.POST(path, h.Handle)
	}
}

// Returns every API path that can dispatch to this task handler.
func (h Handler) Routes() iter.Seq[string] {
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

// Handles a request to the task handler.
//
// TODO: this is just a simple handler, we need more robust handling that isn't simply
// attached to the gin context for service. This is just a prototype to get us going
// on compass integration.
func (h Handler) Handle(c *gin.Context) {
	var (
		err     error
		context map[string]any
		result  *horizon.Result
	)

	kvs := []attribute.KeyValue{attrs.ULID(resource.Task, h.task.ID)}
	if h.agent != nil {
		kvs = append(kvs, attrs.ULID(resource.Agent, h.agent.ID))
		kvs = append(kvs, attrs.Slug(resource.Agent, h.agent.Slug))
	}
	kvs = append(kvs, attrs.Slug(resource.Task, h.task.Slug))
	kvs = append(kvs, attrs.String("task.version", h.task.Version.String()))
	kvs = append(kvs, attrs.Slug(resource.Model, h.task.Model.Slug))

	ctx, _, spanEnd := teltrace.StartSpan(c.Request.Context(), tracer, "horizon.handler.handle", trace.WithAttributes(kvs...))
	defer func() { spanEnd("horizon handler completed", err) }()

	// Load the JSON payload from the request body
	// TODO: handle other mime types
	// TODO: validate the input using the input schema
	if err = c.BindJSON(&context); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Reply{Success: false, Error: "could not parse input payload"})
		return
	}

	// Execute the task with gyro and no persistence for the generation.
	if result, err = gyro.Execute(ctx, &horizon.Input{Context: context}, &h.task); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Reply{Success: false, Error: "could not execute task"})
		return
	}

	// Return the output based on the MIME type
	// TODO: handle other mime types and better mime handling
	switch {
	case result.MimeType.IsImage():
		out := gin.H{}
		if len(result.Attachments) > 0 && result.Attachments[0] != nil {
			out["url"] = result.Attachments[0].URL
			out["filename"] = result.Attachments[0].Filename
			out["media_type"] = result.Attachments[0].MimeType.String()
		}
		c.JSON(http.StatusOK, out)
	case result.MimeType == media.TextPlain:
		c.String(http.StatusOK, result.Output.(string))
	case result.MimeType == media.ApplicationJSON:
		c.JSON(http.StatusOK, result.Output)
	default:
		c.JSON(http.StatusInternalServerError, api.Reply{Success: false, Error: "unsupported output mime type"})
	}
}

//============================================================================
// Helper Functions
//============================================================================

// Joins a set of URI parts into a single URI string.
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

// Task returns a copy of the handler's Horizon task definition.
func (h Handler) Task() horizon.Task {
	return h.task
}
