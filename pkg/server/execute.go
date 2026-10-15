package server

import (
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/horizon/attachments"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

// ReleaseExecutor executes a persisted release and returns its Horizon result.
// The server uses Gyro by default; tests may replace it to isolate HTTP routing
// and request/response handling from inference execution.
type ReleaseExecutor func(context.Context, *task.Input, *models.Release) (*task.Output, error)

// ExecuteRelease resolves a persisted release from a Horizon task path, executes it
// with Gyro, and writes the task result to the response.
func (s *Server) ExecuteRelease(ctx context.Context, c *gin.Context) (herr *endeavorerrors.HTTPError) {
	var (
		route   *endpoints.HorizonRoute
		err     error
		release *models.Release
		input   *task.Input
		result  *task.Output
	)

	if route, err = endpoints.ParseHorizonURL(c.Param("horizonPath")); err != nil {
		return api.Error(http.StatusNotFound, err, "invalid Horizon task path")
	}

	if release, err = s.retrieveTaskRelease(ctx, route); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	if input, err = s.prepareTaskInput(ctx, c); err != nil {
		return s.ReplyHTTPError(err, resource.Release)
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

// prepareTaskInput turns a JSON request context into the Horizon input structure,
// uploading media objects to the blob store as needed.
func (s *Server) prepareTaskInput(ctx context.Context, c *gin.Context) (input *task.Input, err error) {
	var (
		data []byte
	)

	// TODO: Validate context types and JSON schemas before execution.
	// TODO: Validate declared input types for context and attachments.
	input = &task.Input{}
	if c.Request.Method == http.MethodGet {
		data = []byte(c.Query(prompts.DefaultContextKey))
	} else {
		if strings.HasPrefix(c.ContentType(), mime.MultipartFormData.String()) {
			// Multipart form data can contain both text context and attachments.
			var form *multipart.Form
			if form, err = c.MultipartForm(); err != nil {
				return nil, err
			}

			// Upload the media attachments to the blob store
			data = []byte(c.PostForm(prompts.DefaultContextKey))
			atts := make([]*models.Media, 0)
			if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
				for _, headers := range form.File {
					for _, header := range headers {
						var media *models.Media
						if media, err = s.storeMultipartFile(ctx, header); err != nil {
							return err
						}

						// Create media record if it does not exist
						if exists, err := tx.RetrieveMediaByURI(media.URI); err != nil {
							if !endeavorerrors.Is(err, tidal.ErrNotFound) {
								return err
							}

							if _, err = tx.CreateMedia(media); err != nil {
								return err
							}
						} else {
							media = exists
						}
						atts = append(atts, media)
					}
				}
				return nil
			}); err != nil {
				return nil, err
			}

			// Add attachments to the horizon input
			input.Attachments = make([]*attachments.Attachment, 0, len(atts))
			for _, media := range atts {
				attachment := &attachments.Attachment{
					ContentType: media.ContentType.String(),
					Filename:    media.Name,
				}

				// Create the grant URL for external access
				// TODO: Should this be configurable or standardized with the code in
				// the experiment executor?
				req := mediaserve.IssueRequest{
					MediaID: media.ID,
					TTL:     time.Minute * 2,
					MaxUses: 1,
				}
				if attachment.URL, err = mediaserve.Issue(ctx, req); err != nil {
					return nil, err
				}
				input.Attachments = append(input.Attachments, attachment)
			}
		} else {
			if data, err = c.GetRawData(); err != nil {
				return nil, api.Error(http.StatusBadRequest, err, "unable to read task context")
			}
		}
	}

	if len(data) == 0 {
		data = []byte("{}")
	}

	if err = json.Unmarshal(data, &input.Context); err != nil {
		return nil, api.Error(http.StatusBadRequest, err, "task context must be valid JSON")
	}
	return input, nil
}

// writeTaskResult negotiates the two response formats currently emitted by Gyro.
func writeTaskResult(c *gin.Context, result *task.Output) *endeavorerrors.HTTPError {
	switch result.MimeType {
	case mime.TextPlain:
		c.String(http.StatusOK, fmt.Sprint(result.Output))
	case mime.ApplicationJSON:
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
