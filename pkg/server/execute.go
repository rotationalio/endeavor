package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// ReleaseExecutor executes a persisted release and returns its Horizon result.
// The server uses Gyro by default; tests may replace it to isolate HTTP routing
// and request/response handling from inference execution.
type ReleaseExecutor func(context.Context, *horizon.Input, *models.Release) (*horizon.Result, error)

// ExecuteRelease resolves a persisted release from a Horizon task path, executes it
// with Gyro, and writes the task result to the response.
func (s *Server) ExecuteRelease(ctx context.Context, c *gin.Context) (herr *endeavorerrors.HTTPError) {
	var (
		route   *endpoints.HorizonRoute
		err     error
		release *models.Release
		input   *horizon.Input
		result  *horizon.Result
	)

	if route, err = endpoints.ParseHorizonURL(c.Param("horizonPath")); err != nil {
		return api.Error(http.StatusNotFound, err, "invalid Horizon task path")
	}

	if release, err = s.retrieveTaskRelease(ctx, route); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	if input, herr = decodeTaskInput(c); herr != nil {
		return herr
	}

	// Name the persisted generation with the gimlet request ID so it can be
	// linked back to the logging and tracing system for this API call.
	if requestID, ok := logger.RequestID(c); ok && requestID != "" {
		ctx = gyro.WithGenerationTitle(ctx, requestID)
	}

	// TODO: Accept a webhook callback for asynchronous task execution
	executor := s.releaseExecutor
	if executor == nil {
		executor = gyro.ExecuteRelease
	}
	if result, err = executor(ctx, input, release); err != nil {
		return api.Error(http.StatusInternalServerError, err, "task execution failed")
	}

	return writeTaskResult(c, result)
}

// retrieveTaskRelease resolves the deployed release selected by the request path.
func (s *Server) retrieveTaskRelease(ctx context.Context, route *endpoints.HorizonRoute) (release *models.Release, err error) {
	// TODO: Add an LRU cache for Horizon task and release lookups.
	return release, s.store.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
		var (
			agentID       ulid.ULID
			taskID        ulid.ULID
			task          *models.Task
			environmentID ulid.ULID
		)

		if agentID, terr = tx.AgentExists(pathIdentifier(route.AgentID, route.AgentSlug)); terr != nil {
			return terr
		}
		if taskID, terr = tx.TaskExists(pathIdentifier(route.TaskID, route.TaskSlug)); terr != nil {
			return terr
		}

		if task, terr = tx.RetrieveTask(taskID); terr != nil {
			return terr
		}
		if task.AgentID != agentID {
			return tidal.ErrNotFound
		}

		if environmentID, terr = resolveEnvironment(tx, route.Environment); terr != nil {
			return terr
		}

		if route.Version == nil {
			release, terr = tx.LatestRelease(taskID, environmentID)
			return terr
		}

		var cursor tidal.Cursor[*models.Release]
		if cursor, terr = tx.ListReleasesForTask(taskID, &filter.Filter{}); terr != nil {
			return terr
		}
		defer cursor.CloseRows()

		var releases []*models.Release
		if releases, terr = cursor.List(); terr != nil {
			return terr
		}
		for _, candidate := range releases {
			if candidate.EnvironmentID == environmentID &&
				candidate.IsDeployed() &&
				candidate.Version.Compare(*route.Version) == 0 {
				release = candidate
				return nil
			}
		}
		return tidal.ErrNotFound
	})
}

// resolveEnvironment resolves an explicit environment or the conventional default.
func resolveEnvironment(tx *store.Txn, name string) (ulid.ULID, error) {
	if name != "" {
		return tx.EnvironmentExists(name)
	}

	// Releases without an environment segment use the persisted default
	// environment selected during store initialization.
	if environment, err := tx.RetrieveDefaultEnvironment(); err == nil {
		return environment.ID, nil
	}

	return ulid.Zero, tidal.ErrNotFound
}

// decodeTaskInput turns a JSON request context into the Horizon input structure.
func decodeTaskInput(c *gin.Context) (*horizon.Input, *endeavorerrors.HTTPError) {
	var (
		data []byte
		err  error
	)

	// TODO: Support multipart/mime messages for deserializing attachments.
	// TODO: Validate context types and JSON schemas before execution.
	// TODO: Validate declared input types for context and attachments.

	if c.Request.Method == http.MethodGet {
		data = []byte(c.Query(horizon.DefaultKey))
		if len(data) == 0 {
			data = []byte("{}")
		}
	} else {
		data, err = c.GetRawData()
		if err != nil {
			return nil, api.Error(http.StatusBadRequest, err, "unable to read task context")
		}
		if len(data) == 0 {
			data = []byte("{}")
		}
	}

	var context horizon.Context
	if err = json.Unmarshal(data, &context); err != nil {
		return nil, api.Error(http.StatusBadRequest, err, "task context must be valid JSON")
	}
	return &horizon.Input{Context: context}, nil
}

// writeTaskResult negotiates the two response formats currently emitted by Gyro.
func writeTaskResult(c *gin.Context, result *horizon.Result) *endeavorerrors.HTTPError {
	switch result.MimeType {
	case media.TextPlain:
		c.String(http.StatusOK, fmt.Sprint(result.Output))
	case media.ApplicationJSON:
		c.JSON(http.StatusOK, result.Output)
	default:
		return api.Error(http.StatusInternalServerError,
			fmt.Errorf("unsupported task output MIME type %q", result.MimeType),
			"unsupported task output type",
		)
	}
	return nil
}

// Returns the ID if it is not zero, otherwise the slug.
func pathIdentifier(id ulid.ULID, slug string) any {
	if !id.IsZero() {
		return id
	}
	return slug
}
