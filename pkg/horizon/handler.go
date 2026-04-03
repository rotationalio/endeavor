package horizon

import (
	"iter"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/ulid"
)

type Handler struct {
	agent *Agent
	task  Task
}

func Handlers(src Importer) (handlers []Handler, err error) {
	// Load the agents to match the tasks to their agents.
	agentIDs := make(map[ulid.ULID]*Agent)
	agentSlugs := make(map[string]*Agent)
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

func (h Handler) Handle(c *gin.Context) {
	c.JSON(http.StatusOK, h.task)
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
