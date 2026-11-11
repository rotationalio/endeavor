package operations

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	stdmime "mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"

	api "go.rtnl.ai/endeavor/pkg/api/v2"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/tasks"
	httpc "go.rtnl.ai/endeavor/pkg/http"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

// Returned when a Release routes refresh fails.
var ErrReleaseRouteRefresh = errors.New("release route refresh failed")

// Preserves a store resource or failure message for API-specific error mapping.
type ReleaseError struct {
	Resource resource.Resource // The store resource affected by the error.
	Message  string            // A human-readable error message.
	Err      error             // The underlying error.
}

// Returns a human-readable error message.
func (e *ReleaseError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Err.Error()
}

// Returns the underlying error.
func (e *ReleaseError) Unwrap() error {
	return e.Err
}

// Returns releases matching the supplied filter.
func ListReleases(ctx context.Context, st *store.Store, f *filter.Filter) ([]*api.Release, error) {
	releases, err := st.ListReleases(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list releases: %w", err)
	}

	out := make([]*api.Release, 0, len(releases))
	for _, release := range releases {
		if release != nil {
			out = append(out, api.NewRelease(release))
		}
	}
	return out, nil
}

// Retrieves a release selected by its ULID.
func GetRelease(ctx context.Context, st *store.Store, id ulid.ULID) (*api.Release, error) {
	release, err := retrieveRelease(ctx, st, id)
	if err != nil {
		return nil, err
	}

	return api.NewRelease(release), nil
}

// Creates one release per specified environment. When deploy is false, the
// releases are created without deploying them or refreshing release routes.
// Pass in the refresh callback to refresh release routes after deployment;
// it will usually be [Server.RegisterDeployedReleaseRoutes].
func CreateRelease(ctx context.Context, st *store.Store, in *api.ReleaseCreate, deploy bool, refresh func(context.Context) error) (*api.ReleaseList, error) {
	if in == nil {
		return nil, errors.New("release data is required")
	}
	if deploy && refresh == nil {
		return nil, errors.New("release route refresh callback is required")
	}

	// Validate and resolve selectors before starting the write transaction.
	if err := in.Validate(); err != nil {
		return nil, err
	}
	taskIdentifier, httpErr := in.TaskID()
	if httpErr != nil {
		return nil, httpErr
	}
	experimentIdentifier, httpErr := in.ExperimentID()
	if httpErr != nil {
		return nil, httpErr
	}
	environmentIdentifiers, httpErr := in.EnvironmentsIDs()
	if httpErr != nil {
		return nil, httpErr
	}

	// Snapshot the experiment once and create all requested releases atomically.
	var releases []*models.Release
	err := st.WithTx(ctx, nil, func(tx *store.Txn) error {
		taskID, err := tx.TaskExists(taskIdentifier)
		if err != nil {
			return &ReleaseError{Resource: resource.Task, Err: err}
		}

		experiment, err := tx.RetrieveExperiment(experimentIdentifier)
		if err != nil {
			return &ReleaseError{Resource: resource.Experiment, Err: err}
		}

		horizon, err := snapshotHorizonTask(tx, experiment)
		if err != nil {
			return &ReleaseError{Resource: resource.Release, Err: err}
		}

		// Create a release for each environment.
		for _, environmentIdentifier := range environmentIdentifiers {
			environmentID, err := tx.EnvironmentExists(environmentIdentifier)
			if err != nil {
				return &ReleaseError{Resource: resource.Environment, Err: err}
			}

			// Use the resolved ULIDs to create the release.
			release := in.Model(taskID, experiment.ID, environmentID)
			release.Horizon = fields.JSONB(horizon)
			if deploy {
				release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
			}

			if err := tx.CreateRelease(release); err != nil {
				return &ReleaseError{Resource: resource.Release, Err: err}
			}
			releases = append(releases, release)
		}
		return nil
	})
	if err != nil {
		if _, ok := errors.AsType[*ReleaseError](err); ok {
			return nil, err
		}
		return nil, &ReleaseError{Resource: resource.Release, Err: err}
	}

	// Refresh routes only when the call required deployments; leave them created
	// but undeployed if route refresh fails.
	if deploy {
		if err := refresh(ctx); err != nil {
			rollbackErr := st.WithTx(ctx, nil, func(tx *store.Txn) error {
				var updateErr error
				for _, release := range releases {
					release.DeployedOn = sql.NullTime{}
					updateErr = errors.Join(updateErr, tx.UpdateRelease(release))
				}
				return updateErr
			})
			return nil, errors.Join(ErrReleaseRouteRefresh, fmt.Errorf("refresh deployed release routes: %w", err), rollbackErr)
		}
	}

	return api.NewReleaseList(releases, nil), nil
}

// Marks a release as deployed and refreshes routes, restoring its prior state
// if route refresh fails.
func DeployRelease(ctx context.Context, st *store.Store, id ulid.ULID, refresh func(context.Context) error) (*api.Release, error) {
	if refresh == nil {
		return nil, errors.New("release route refresh callback is required")
	}

	release, err := retrieveRelease(ctx, st, id)
	if err != nil {
		return nil, err
	}

	// Validate that the release's Horizon task is valid before deploying.
	if _, err := release.HorizonTask(); err != nil {
		return nil, &ReleaseError{Message: "could not deploy release", Err: err}
	}

	// Keep the old timestamps in case route refresh fails.
	prevDeployed, prevRetired := release.DeployedOn, release.RetiredOn
	release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
	release.RetiredOn = sql.NullTime{}

	if err := st.UpdateRelease(ctx, release); err != nil {
		return nil, &ReleaseError{Resource: resource.Release, Err: err}
	}

	// Restore timestamps on route refresh failure.
	if err := refresh(ctx); err != nil {
		release.DeployedOn, release.RetiredOn = prevDeployed, prevRetired
		rollbackErr := st.UpdateRelease(ctx, release)
		return nil, errors.Join(ErrReleaseRouteRefresh, fmt.Errorf("refresh deployed release routes: %w", err), rollbackErr)
	}

	return api.NewRelease(release), nil
}

// Retires a release and refreshes routes, restoring its prior state if route
// refresh fails.
func RetireRelease(ctx context.Context, st *store.Store, id ulid.ULID, refresh func(context.Context) error) (*api.Release, error) {
	if refresh == nil {
		return nil, errors.New("release route refresh callback is required")
	}

	release, err := retrieveRelease(ctx, st, id)
	if err != nil {
		return nil, err
	}

	// Preserve the previous retirement timestamp in case route refresh fails.
	prevRetired := release.RetiredOn
	release.RetiredOn = sql.NullTime{Time: time.Now(), Valid: true}

	if err := st.UpdateRelease(ctx, release); err != nil {
		return nil, &ReleaseError{Resource: resource.Release, Err: err}
	}

	// Restore retirement timestamp on route refresh failure.
	if err := refresh(ctx); err != nil {
		release.RetiredOn = prevRetired
		rollbackErr := st.UpdateRelease(ctx, release)
		return nil, errors.Join(ErrReleaseRouteRefresh, fmt.Errorf("refresh deployed release routes: %w", err), rollbackErr)
	}

	return api.NewRelease(release), nil
}

// Retrieves a release by ULID from the store.
func retrieveRelease(ctx context.Context, st *store.Store, id ulid.ULID) (*models.Release, error) {
	release, err := st.RetrieveRelease(ctx, id)
	if err != nil {
		return nil, &ReleaseError{Resource: resource.Release, Err: err}
	}
	return release, nil
}

// Describes an attachment for a deployed release call. Open supplies bytes from
// a reader; Close must be called when the reader is no longer needed.
type ReleaseCallAttachment struct {
	Name        string
	ContentType string
	Open        func(context.Context) (io.ReadCloser, error)
}

// Shares the multipart request and response handling for calling a deployed
// release endpoint.
func CallReleaseEndpoint(ctx context.Context, endpoint, input string, attachments []ReleaseCallAttachment) (*api.ReleaseTestResponse, error) {
	body, contentType, err := encodeReleaseMultipart(ctx, input, attachments)
	if err != nil {
		return nil, &ReleaseError{Message: "could not encode release test input", Err: err}
	}

	response, err := httpc.PostWithContext(ctx, endpoint, contentType, body)
	if err != nil {
		return nil, &ReleaseError{Message: "could not test release", Err: err}
	}
	defer response.Body.Close()

	// Preserve endpoint failures as response data.
	out := &api.ReleaseTestResponse{}
	if response.StatusCode != http.StatusOK {
		out.Error = fmt.Sprintf("endpoint returned unexpected status: %s", response.Status)
		return out, nil
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, &ReleaseError{Message: "could not read release test response", Err: err}
	}

	// Horizon returns a JSON response.
	responseType, mimeErr := mime.Parse(response.Header.Get("Content-Type"))
	if mimeErr == nil && (responseType.Type == mime.ApplicationJSON || strings.HasSuffix(string(responseType.Type), "+json")) {
		out.OutputText, err = extractTaskOutput(data)
		if err != nil {
			return nil, &ReleaseError{Message: "could not decode release test response", Err: err}
		}
	} else {
		out.OutputText = string(data)
	}
	return out, nil
}

// Encodes input and attachments as multipart form data for a deployed release
// call.
func encodeReleaseMultipart(ctx context.Context, input string, attachments []ReleaseCallAttachment) (body *bytes.Buffer, contentType string, err error) {
	body = &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Horizon expects JSON text in "context".
	if input != "" {
		text, err := json.Marshal(input)
		if err != nil {
			return nil, "", err
		}
		if err := writer.WriteField("context", string(text)); err != nil {
			return nil, "", err
		}
	}

	// Retain each attachment's filename and uploaded content type.
	for _, attachment := range attachments {
		var file io.ReadCloser
		if file, err = attachment.Open(ctx); err != nil {
			return nil, "", err
		}

		mediaType := attachment.ContentType
		if mediaType == "" {
			mediaType = "application/octet-stream"
		}

		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", stdmime.FormatMediaType("form-data", map[string]string{
			"name": "attachments", "filename": attachment.Name,
		}))
		header.Set("Content-Type", mediaType)

		part, err := writer.CreatePart(header)
		if err == nil {
			_, err = io.Copy(part, file)
		}

		// Close each source promptly, even when creating or copying its part fails.
		closeErr := file.Close()
		if err != nil {
			return nil, "", err
		}
		if closeErr != nil {
			return nil, "", closeErr
		}
	}

	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return body, writer.FormDataContentType(), nil
}

// Extracts generated output from a Horizon task response.
func extractTaskOutput(data []byte) (string, error) {
	var response task.Output
	if err := json.Unmarshal(data, &response); err != nil {
		return "", err
	}
	if text, ok := response.Output.(string); ok {
		return text, nil
	}

	// Structured model output is displayed as JSON rather than a Go value.
	output, err := json.Marshal(response.Output)
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// Builds the release's Horizon task snapshot from the experiment's current
// configuration.
func snapshotHorizonTask(tx *store.Txn, experiment *models.Experiment) ([]byte, error) {
	if err := experiment.AttachHorizon(tx); err != nil {
		return nil, err
	}
	task, err := experiment.Horizon()
	if err != nil {
		return nil, err
	}
	return tasks.MarshalSnapshot(task)
}
