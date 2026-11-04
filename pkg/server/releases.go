package server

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

	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/gyro/tasks"
	httpc "go.rtnl.ai/endeavor/pkg/http"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/semver"
	"go.rtnl.ai/x/validation"
)

const (
	releaseDetailTemplate = "studio/releases/partials/detail.html"
)

// ListReleases returns Releases matching the requested filters.
func (s *Server) ListReleases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		query    *api.ReleaseListQuery
		releases []*models.Release
	)

	query = &api.ReleaseListQuery{}
	if err = c.BindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release list query")
	}

	releaseFilter := query.Filter(DefaultListOrder)

	if releases, err = s.store.ListReleases(ctx, releaseFilter); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	c.JSON(http.StatusOK, api.NewReleaseList(releases, &query.PageQuery))
	return nil
}

// CreateRelease promotes an Experiment into one Release per requested environment.
func (s *Server) CreateRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err                    error
		taskIdentifier         any
		experimentIdentifier   any
		environmentIdentifiers []any
		taskID                 ulid.ULID
		experiment             *models.Experiment
		horizon                []byte
		releases               []*models.Release
	)

	form := &api.ReleaseCreateForm{}
	if err = c.ShouldBindBodyWith(form, binding.JSON); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release data")
	}
	if err = form.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate release data")
	}

	if taskIdentifier, herr = form.TaskID(); herr != nil {
		return herr
	}
	if experimentIdentifier, herr = form.ExperimentID(); herr != nil {
		return herr
	}
	if environmentIdentifiers, herr = form.EnvironmentsIDs(); herr != nil {
		return herr
	}

	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Task, taskIdentifier))

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if taskID, err = tx.TaskExists(taskIdentifier); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		if experiment, err = tx.RetrieveExperiment(experimentIdentifier); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}
		if horizon, err = marshalReleaseHorizon(tx, experiment); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}

		for _, environmentIdentifier := range environmentIdentifiers {
			var environmentID ulid.ULID
			if environmentID, err = tx.EnvironmentExists(environmentIdentifier); err != nil {
				return s.ReplyStoreError(err, resource.Environment)
			}

			release := form.Model(taskID, experiment.ID, environmentID)
			release.Horizon = fields.JSONB(horizon)
			release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}

			if err = tx.CreateRelease(release); err != nil {
				return err
			}

			releases = append(releases, release)
		}
		return nil
	}); err != nil {
		if herr, ok := err.(*errors.HTTPError); ok {
			return herr
		}
		return s.ReplyStoreError(err, resource.Release)
	}

	if err = s.registerDeployedReleaseRoutes(ctx); err != nil {
		refreshErr := err
		rollbackErr := s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
			var updateErrs error
			for _, release := range releases {
				release.DeployedOn = sql.NullTime{}
				updateErrs = errors.Join(updateErrs, tx.UpdateRelease(release))
			}
			return updateErrs
		})
		htmx.SetTriggerEvent(c, resource.Release, htmx.HTMXEventCreated)
		return api.Error(http.StatusInternalServerError, errors.Join(refreshErr, rollbackErr), "release created but routes could not be refreshed")
	}

	c.JSON(http.StatusCreated, api.NewReleaseList(releases, nil))
	return nil
}

// ListReleaseGenerations returns generations associated with a Release.
func (s *Server) ListReleaseGenerations(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		releaseID   ulid.ULID
		generations []*models.Generation
		out         *api.GenerationList
	)

	if releaseID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	query := &api.GenerationListQuery{}
	if err = c.BindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}
	query.ReleaseID = releaseID

	if generations, err = s.store.ListGenerationsForRelease(ctx, releaseID, query.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	out = api.NewGenerationList(generations, query)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/releases/partials/generations_list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// CloneRelease creates one Release per requested destination environment.
func (s *Server) CloneRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err                    error
		releaseID              ulid.ULID
		environmentIdentifiers []any
		source                 *models.Release
		clones                 []*models.Release
	)

	if releaseID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	form := &api.ReleaseCloneForm{}
	if err = c.ShouldBindJSON(form); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release clone data")
	}
	if err = form.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate release clone data")
	}

	if environmentIdentifiers, herr = form.EnvironmentsIDs(); herr != nil {
		return herr
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if source, err = tx.RetrieveRelease(releaseID); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}

		for _, environmentIdentifier := range environmentIdentifiers {
			var environmentID ulid.ULID
			if environmentID, err = tx.EnvironmentExists(environmentIdentifier); err != nil {
				return s.ReplyStoreError(err, resource.Environment)
			}

			var clone *models.Release
			if clone, err = tx.CloneRelease(source, environmentID); err != nil {
				return s.ReplyStoreError(err, resource.Release)
			}
			clones = append(clones, clone)
		}
		return nil
	}); err != nil {
		return err.(*errors.HTTPError)
	}

	c.JSON(http.StatusCreated, api.NewReleaseList(clones, nil))
	return nil
}

// ListTaskReleases lists all Releases associated with the task in the URL.
func (s *Server) ListTaskReleases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		taskID   any
		task     *models.Task
		agent    *models.Agent
		releases []*models.Release
		out      *api.ReleaseList
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in := &api.ReleaseListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release list query")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		if task, err = tx.RetrieveTask(taskID); err != nil {
			return err
		}
		if agent, err = tx.RetrieveAgent(task.AgentID); err != nil {
			return err
		}

		var cursor tidal.Cursor[*models.Release]
		if cursor, err = tx.ListReleasesForTask(taskID, in.Filter(DefaultListOrder)); err != nil {
			return err
		}
		defer cursor.CloseRows()
		if releases, err = cursor.List(); err != nil {
			return err
		}
		if len(in.OrderBy) == 0 {
			models.SortReleasesByLiveVersion(releases)
		}
		for _, release := range releases {
			if err = attachReleaseAssociations(tx, release); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	out = api.NewReleaseList(releases, &in.PageQuery)
	for _, release := range out.Releases {
		setReleaseHorizonEndpoint(release, agent, task)
	}
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/versions.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// ListTaskReleasesOptions lists experiments and environments available for
// creating a Release associated with the task in the URL.
func (s *Server) ListTaskReleasesOptions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		taskID any
		envs   []*models.Environment
		exps   []*models.Experiment
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	out := &api.ReleasesOptions{
		TaskID:       c.Param("id"),
		ExperimentID: strings.TrimSpace(c.Query("experiment_id")),
	}
	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		if envs, err = tx.MaterializeEnvironments(filter.OrderBy("name")); err != nil {
			return s.ReplyStoreError(err, resource.Environment)
		}

		out.Environments = make([]*api.Environment, 0, len(envs))
		for _, env := range envs {
			out.Environments = append(out.Environments, api.NewEnvironment(env))
		}

		if exps, err = tx.NonDeployedExperiments(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}

		out.Experiments = make([]*api.Experiment, 0, len(exps))
		for _, exp := range exps {
			out.Experiments = append(out.Experiments, api.NewExperiment(exp))
		}

		var nextVersion semver.Version
		if nextVersion, err = tx.NextTaskReleaseVersion(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}
		out.NextVersion = nextVersion.String()

		if out.ExperimentID == "" {
			return nil
		}

		var selectedID any
		if uid, perr := ulid.Parse(out.ExperimentID); perr == nil {
			selectedID = uid
		} else {
			selectedID = out.ExperimentID
		}

		var selected *models.Experiment
		if selected, err = tx.RetrieveExperiment(selectedID); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}

		var taskULID ulid.ULID
		if taskULID, err = tx.TaskExists(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}
		if selected.TaskID != taskULID {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "experiment does not belong to this task")
		}

		for _, exp := range out.Experiments {
			if exp.ID == selected.ID {
				return nil
			}
		}
		if selected.Status != enum.ExperimentStatusDraft {
			out.Experiments = append([]*api.Experiment{api.NewExperiment(selected)}, out.Experiments...)
		}
		return nil
	}); err != nil {
		return s.ReplyHTTPError(err, resource.Release)
	}

	c.HTML(http.StatusOK, "studio/tasks/forms/deploy.html", scene.New(c).WithAPIData(out))
	return nil
}

// ListTaskSandboxOptions renders the sandbox tab with live release choices.
// Options are sorted by experiment name, then environment name, so the same
// experiment's deployments appear grouped in the select.
func (s *Server) ListTaskSandboxOptions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		taskID   any
		releases []*models.Release
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if releases, herr = s.listLiveTaskReleases(ctx, taskID); herr != nil {
		return herr
	}

	apiReleases := make([]*api.Release, 0, len(releases))
	for _, release := range releases {
		if release == nil || release.Experiment == nil || release.Environment == nil {
			continue
		}
		apiReleases = append(apiReleases, api.NewRelease(release))
	}

	slices.SortFunc(apiReleases, func(a, b *api.Release) int {
		if cmp := strings.Compare(a.Experiment.Name, b.Experiment.Name); cmp != 0 {
			return cmp
		}
		return strings.Compare(a.Environment.Name, b.Environment.Name)
	})

	c.HTML(http.StatusOK, taskSandboxTemplate, scene.New(c).WithAPIData(&api.TaskSandboxOptions{
		TaskID:   c.Param("id"),
		Releases: apiReleases,
	}))
	return nil
}

func (s *Server) listLiveTaskReleases(ctx context.Context, taskID any) (releases []*models.Release, herr *errors.HTTPError) {
	deployed := true
	retired := false
	query := &api.ReleaseListQuery{
		Deployed: &deployed,
		Retired:  &retired,
	}

	if err := s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		if _, err = tx.TaskExists(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		var cursor tidal.Cursor[*models.Release]
		if cursor, err = tx.ListReleasesForTask(taskID, query.Filter()); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}
		defer cursor.CloseRows()

		if releases, err = cursor.List(); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}

		for _, release := range releases {
			if err = attachReleaseAssociations(tx, release); err != nil {
				return s.ReplyStoreError(err, resource.Release)
			}
		}
		return nil
	}); err != nil {
		return nil, s.ReplyHTTPError(err, resource.Release)
	}
	return releases, nil
}

// CreateTaskRelease creates one environment-scoped Release for each requested
// environment, promoting the selected Experiment for the task in the URL.
func (s *Server) CreateTaskRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err             error
		taskID          any
		experimentID    any
		environmentsIDs []any
		releases        []*models.Release
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Task, taskID))

	in := &api.ReleaseCreateForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release data")
	}
	in.Task = c.Param("id")

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate release data")
	}

	if experimentID, herr = in.ExperimentID(); herr != nil {
		return herr
	}

	if environmentsIDs, herr = in.EnvironmentsIDs(); herr != nil {
		return herr
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		var taskULID ulid.ULID
		if taskULID, err = tx.TaskExists(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		var experiment *models.Experiment
		if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}

		var horizon []byte
		if horizon, err = marshalReleaseHorizon(tx, experiment); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}

		for _, environmentID := range environmentsIDs {
			var envID ulid.ULID
			if envID, err = tx.EnvironmentExists(environmentID); err != nil {
				return s.ReplyStoreError(err, resource.Environment)
			}

			release := in.Model(taskULID, experiment.ID, envID)
			release.Horizon = fields.JSONB(horizon)
			release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}

			if err = tx.CreateRelease(release); err != nil {
				return s.ReplyStoreError(err, resource.Release)
			}
			releases = append(releases, release)
		}

		return nil
	}); err != nil {
		return err.(*errors.HTTPError)
	}

	if err = s.registerDeployedReleaseRoutes(ctx); err != nil {
		refreshErr := err
		rollbackErr := s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
			var updateErrs error
			for _, release := range releases {
				release.DeployedOn = sql.NullTime{}
				updateErrs = errors.Join(updateErrs, tx.UpdateRelease(release))
			}
			return updateErrs
		})
		htmx.SetTriggerEvent(c, resource.Release, htmx.HTMXEventCreated)
		return api.Error(http.StatusInternalServerError, errors.Join(refreshErr, rollbackErr), "release created but routes could not be refreshed")
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.Release)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewReleaseList(releases, nil))
	return nil
}

const (
	testReleaseTemplate   = "studio/tasks/forms/test.html"
	testReleaseOutput     = "studio/tasks/partials/test_output.html"
	taskSandboxTemplate   = "studio/tasks/partials/sandbox.html"
	sandboxInputsTemplate = "studio/tasks/partials/sandbox_inputs.html"
)

// RetrieveRelease returns a Release by ID and optionally renders the supplied
// HTML template for negotiated HTML responses.
func (s *Server) RetrieveRelease(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err     error
			id      ulid.ULID
			release *models.Release
		)

		if id, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}

		if release, err = s.store.RetrieveRelease(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}

		// TODO: Fix NAN error in stats package.
		// This is a temporary workaround to avoid the NAN error.
		if release.Task != nil {
			release.Task.Usage = nil
		}

		out := api.NewRelease(release)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Release, out.Version.String(), out.URL(true)).WithAPIData(out),
		})

		return nil
	}
}

// SandboxReleaseInputs renders the sandbox test form for the release selected in the
// sandbox dropdown. An empty selection renders nothing.
func (s *Server) SandboxReleaseInputs(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err     error
			id      ulid.ULID
			release *models.Release
		)

		selected := strings.TrimSpace(c.Query("release_id"))
		if selected == "" {
			c.Data(http.StatusOK, binding.MIMEHTML, nil)
			return nil
		}

		if id, err = ulid.Parse(selected); err != nil {
			return api.Error(http.StatusBadRequest, err, "invalid release identifier")
		}

		if release, err = s.store.RetrieveRelease(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}

		c.HTML(http.StatusOK, htmlName, scene.New(c).WithAPIData(api.NewRelease(release)))
		return nil
	}
}

// releaseTestMultipart encodes the release test input and its attachments as multipart
// form data for horizon. The input text is a JSON-encoded string in the "context" field,
// which horizon parses as JSON. Each attachment is a file part that keeps the content
// type it was uploaded with.
func releaseTestMultipart(in *api.ReleaseTestForm) (*bytes.Buffer, string, error) {
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)

	if in.Input != "" {
		text, err := json.Marshal(in.Input)
		if err != nil {
			return nil, "", err
		}
		if err = writer.WriteField("context", string(text)); err != nil {
			return nil, "", err
		}
	}

	for _, fh := range in.Attachments {
		src, err := fh.Open()
		if err != nil {
			return nil, "", err
		}

		mediaType := fh.Header.Get("Content-Type")
		if mediaType == "" {
			mediaType = "application/octet-stream"
		}

		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", stdmime.FormatMediaType("form-data", map[string]string{"name": "attachments", "filename": fh.Filename}))
		header.Set("Content-Type", mediaType)

		part, err := writer.CreatePart(header)
		if err == nil {
			_, err = io.Copy(part, src)
		}
		src.Close()
		if err != nil {
			return nil, "", err
		}
	}

	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return buf, writer.FormDataContentType(), nil
}

// Test a deployed release with the provided context.
func (s *Server) TestRelease(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err      error
			id       ulid.ULID
			rep      *http.Response
			in       *api.ReleaseTestForm
			release  *models.Release
			endpoint string
			data     []byte
		)

		if id, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}

		in = &api.ReleaseTestForm{}
		var form *multipart.Form
		if form, err = c.MultipartForm(); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse release test data")
		}
		in.Input = c.PostForm("input")
		in.Attachments = form.File["attachments"]

		if err = in.Validate(); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate release test data")
		}

		if release, err = s.store.RetrieveRelease(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}

		// Make the horizon request to the release endpoint.
		if endpoint, err = release.Endpoint(); err != nil {
			return api.Error(http.StatusNotFound, err, "could not get release endpoint")
		}

		if endpoint == "" {
			return api.Error(http.StatusPreconditionFailed, errors.New("release is not deployed"), "release is not deployed")
		}

		// Ensure the request is authenticated with the request credentials.
		if tok, ok := gimlet.Get(c, gimlet.KeyAccessToken); ok {
			if s, ok := tok.(string); ok && s != "" {
				ctx = httpc.ContextWithBearer(ctx, s)
			}
		}

		// Encode the input and attachments as multipart form data for horizon. The
		// content type includes the boundary, so it must be sent with the body.
		body, contentType, err := releaseTestMultipart(in)
		if err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not encode release test input")
		}

		if rep, err = httpc.PostWithContext(ctx, endpoint, contentType, body); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not test release")
		}
		defer rep.Body.Close()

		out := &api.ReleaseTestResponse{}
		if rep.StatusCode != http.StatusOK {
			out.Error = fmt.Sprintf("endpoint returned unexpected status: %s", rep.Status)
		} else {
			if data, err = io.ReadAll(rep.Body); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not read release test response")
			}

			contentType, mimeErr := mime.Parse(rep.Header.Get("Content-Type"))
			if mimeErr == nil && (contentType.Type == mime.ApplicationJSON || strings.HasSuffix(string(contentType.Type), "+json")) {
				if out.OutputText, err = releaseTestOutput(data); err != nil {
					return api.Error(http.StatusInternalServerError, err, "could not decode release test response")
				}
			} else {
				out.OutputText = string(data)
			}
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})
		return nil
	}
}

// releaseTestOutput extracts the generated output from a Horizon JSON response.
func releaseTestOutput(data []byte) (string, error) {
	// If it's a bare JSON string, return it as-is.
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		return text, nil
	}

	// Otherwise, try to extract the output from the task.Output envelope.
	var response task.Output
	if err := json.Unmarshal(data, &response); err != nil {
		return "", err
	}
	if response.Output == nil {
		return string(data), nil
	}

	if text, ok := response.Output.(string); ok {
		return text, nil
	}

	output, err := json.Marshal(response.Output)
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// UpdateRelease updates mutable Release deployment metadata.
func (s *Server) UpdateRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		id      ulid.ULID
		release *models.Release
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	form := &api.ReleaseUpdateForm{}
	if err = c.ShouldBindJSON(form); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release update data")
	}

	if release, err = s.store.RetrieveRelease(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	if err = form.Update(release); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "invalid release update data")
	}

	if err = s.store.UpdateRelease(ctx, release); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	c.JSON(http.StatusOK, api.NewRelease(release))
	return nil
}

// PatchRelease partially updates mutable Release deployment metadata.
func (s *Server) PatchRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		id      ulid.ULID
		release *models.Release
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	form := &api.ReleasePatchForm{}
	if err = c.ShouldBindJSON(form); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release patch data")
	}

	if !form.HasChanges() {
		return api.Error(http.StatusUnprocessableEntity, validation.Missing("deployed_on, retired_on, or provider_id"), "release patch must include at least one mutable field")
	}

	if release, err = s.store.RetrieveRelease(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	if err = form.Merge(release); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "invalid release patch data")
	}

	if err = s.store.UpdateRelease(ctx, release); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	c.JSON(http.StatusOK, api.NewRelease(release))
	return nil
}

// DeployRelease marks a Release as live using the server clock.
func (s *Server) DeployRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		id      ulid.ULID
		release *models.Release
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if release, err = s.store.RetrieveRelease(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	deployedOn, retiredOn := release.DeployedOn, release.RetiredOn
	release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
	release.RetiredOn = sql.NullTime{}

	if _, err = release.HorizonTask(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not deploy release")
	}

	if err = s.store.UpdateRelease(ctx, release); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	if err = s.registerDeployedReleaseRoutes(ctx); err != nil {
		release.DeployedOn, release.RetiredOn = deployedOn, retiredOn
		rollbackErr := s.store.UpdateRelease(ctx, release)
		return api.Error(http.StatusInternalServerError, errors.Join(err, rollbackErr), "could not deploy release")
	}

	if htmx.TriggerUpdateEvent(c, resource.Release) {
		return nil
	}

	c.JSON(http.StatusOK, api.NewRelease(release))
	return nil
}

// RetireRelease marks a Release as retired using the server clock.
func (s *Server) RetireRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		id      ulid.ULID
		release *models.Release
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if release, err = s.store.RetrieveRelease(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	retiredOn := release.RetiredOn
	release.RetiredOn = sql.NullTime{Time: time.Now(), Valid: true}
	if err = s.store.UpdateRelease(ctx, release); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	if err = s.registerDeployedReleaseRoutes(ctx); err != nil {
		release.RetiredOn = retiredOn
		rollbackErr := s.store.UpdateRelease(ctx, release)
		return api.Error(http.StatusInternalServerError, errors.Join(err, rollbackErr), "could not retire release")
	}

	if htmx.TriggerUpdateEvent(c, resource.Release) {
		return nil
	}

	c.JSON(http.StatusOK, api.NewRelease(release))
	return nil
}

// DeleteRelease deletes a Release by ID.
func (s *Server) DeleteRelease(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if _, err = s.store.RetrieveRelease(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, err, "release not found")
		}
		return s.ReplyStoreError(err, resource.Release)
	}

	if err = s.store.DeleteRelease(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	if err = s.registerDeployedReleaseRoutes(ctx); err != nil {
		// Don't rollback a deletion, because we might have deleted other child
		// resources that are not recoverable.
		htmx.SetTriggerEvent(c, resource.Release, htmx.HTMXEventDeleted)
		return api.Error(http.StatusInternalServerError, err, "release deleted but routes could not be refreshed")
	}

	if htmx.TriggerDeleteEvent(c, resource.Release) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

// registerDeployedReleaseRoutes restores active release routes from the store.
func (s *Server) registerDeployedReleaseRoutes(ctx context.Context) (err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "server.horizon.release_routes.refresh")
	defer func() { spanEnd("deployed release routes refreshed", err) }()

	routes, err := s.deployedReleaseRoutes(ctx)
	if err != nil {
		return err
	}
	span.SetAttributes(attribute.Int("horizon.release_route.count", len(routes)))
	if err = gyro.ReplaceReleaseTasks(routes); err != nil {
		return fmt.Errorf("publish deployed release routes: %w", err)
	}
	teltrace.AddSpanEvent(ctx, "horizon.release_routes.published",
		attribute.Int("horizon.release_route.count", len(routes)),
	)
	return nil
}

// deployedReleaseRoutes builds versioned and latest route paths for active releases.
func (s *Server) deployedReleaseRoutes(ctx context.Context) (map[string]*task.Task, error) {
	active := filter.Where("deployed_on", filter.IsNot, filter.Null).
		And("retired_on", filter.Is, filter.Null)
	listedReleases, err := s.store.ListReleases(ctx, active)
	if err != nil {
		return nil, fmt.Errorf("list deployed releases: %w", err)
	}

	type releaseScope struct {
		taskID        ulid.ULID
		environmentID ulid.ULID
	}

	routes := make(map[string]*task.Task)
	latest := make(map[releaseScope]*models.Release)
	tasks := make(map[ulid.ULID]*task.Task, len(listedReleases))
	for _, listed := range listedReleases {
		release, err := s.store.RetrieveRelease(ctx, listed.ID)
		if err != nil {
			return nil, fmt.Errorf("retrieve deployed release %s: %w", listed.ID, err)
		}
		if !release.IsDeployed() {
			continue
		}

		horizon, err := release.HorizonTask()
		if err != nil {
			return nil, fmt.Errorf("load Horizon task for deployed release %s: %w", release.ID, err)
		}
		routePaths, err := release.EndpointPaths()
		if err != nil {
			return nil, fmt.Errorf("build endpoint paths for deployed release %s: %w", release.ID, err)
		}
		if err := addReleaseRoutes(routes, routePaths, horizon); err != nil {
			return nil, fmt.Errorf("build routes for deployed release %s: %w", release.ID, err)
		}

		tasks[release.ID] = horizon
		scope := releaseScope{taskID: release.TaskID, environmentID: release.EnvironmentID}
		current := latest[scope]
		if current == nil || release.Version.Compare(current.Version) > 0 {
			latest[scope] = release
		}
	}

	for _, release := range latest {
		routePaths, err := release.LatestEndpointPaths()
		if err != nil {
			return nil, fmt.Errorf("build latest endpoint paths for release %s: %w", release.ID, err)
		}
		if err := addReleaseRoutes(routes, routePaths, tasks[release.ID]); err != nil {
			return nil, fmt.Errorf("build latest routes for release %s: %w", release.ID, err)
		}
	}

	return routes, nil
}

// addReleaseRoutes adds endpoint aliases for a release and rejects collisions.
func addReleaseRoutes(routes map[string]*task.Task, routePaths []string, horizon *task.Task) error {
	for _, route := range routePaths {
		if current, exists := routes[route]; exists && current != horizon {
			return fmt.Errorf("duplicate deployed release route %q", route)
		}
		routes[route] = horizon
	}
	return nil
}

// marshalReleaseHorizon loads experiment associations and serializes the
// immutable Horizon snapshot stored on a Release.
func marshalReleaseHorizon(tx *store.Txn, experiment *models.Experiment) ([]byte, error) {
	if err := experiment.AttachHorizon(tx); err != nil {
		return nil, err
	}
	task, err := experiment.Horizon()
	if err != nil {
		return nil, err
	}
	return tasks.MarshalSnapshot(task)
}

// setReleaseHorizonEndpoint fills the versioned Horizon API URL for a release.
func setReleaseHorizonEndpoint(release *api.Release, agent *models.Agent, task *models.Task) {
	if release == nil || agent == nil || task == nil {
		return
	}

	route := endpoints.HorizonRoute{
		AgentSlug: agent.Slug,
		AgentID:   agent.ID,
		TaskSlug:  task.Slug,
		TaskID:    task.ID,
	}
	if !release.Version.IsZero() {
		version := release.Version
		route.Version = &version
	}
	if release.Environment != nil {
		route.Environment = release.Environment.Slug
	}
	release.Endpoint = route.URL()
}

// attachReleaseAssociations loads environment and experiment names for UI tables.
func attachReleaseAssociations(tx *store.Txn, release *models.Release) error {
	if release == nil {
		return nil
	}

	var err error
	if release.Environment, err = tx.RetrieveEnvironment(release.EnvironmentID); err != nil {
		return err
	}
	if release.ExperimentID.Valid && !release.ExperimentID.ULID.IsZero() {
		if release.Experiment, err = tx.RetrieveExperiment(release.ExperimentID.ULID); err != nil {
			if !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, tidal.ErrNotFound) {
				return err
			}
		} else if release.Experiment.ModelID.Valid && !release.Experiment.ModelID.ULID.IsZero() {
			if release.Experiment.Model, err = tx.RetrieveModel(release.Experiment.ModelID.ULID); err != nil {
				if !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, tidal.ErrNotFound) {
					return err
				}
			}
		}
	}
	return nil
}

//=============================================================================
// Horizon Archive
//=============================================================================

type exportReleasesRequest struct {
	ReleaseIDs []string `json:"release_ids"`
}

// Exports the requested Releases as a Horizon ZIP archive.
func (s *Server) ExportReleases(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		req exportReleasesRequest
		err error
	)

	if err := c.ShouldBindJSON(&req); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release export request")
	}
	if len(req.ReleaseIDs) == 0 {
		return api.Error(http.StatusUnprocessableEntity, errors.ErrMissingID, "at least one release ID is required")
	}

	ids := make([]ulid.ULID, 0, len(req.ReleaseIDs))
	for i, value := range req.ReleaseIDs {
		id, err := ulid.Parse(value)
		if err != nil {
			return api.Error(http.StatusUnprocessableEntity, fmt.Errorf("release_ids[%d]: %w", i, err), "could not parse release ID")
		}
		ids = append(ids, id)
	}

	export := &store.ReleaseExporter{}
	if err = export.AddReleaseIDs(ctx, s.store, ids); err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}

	tmpFile := filepath.Join(os.TempDir(), "endeavor-horizon-"+ulid.Make().String()+".zip")
	defer os.Remove(tmpFile)

	output, err := archive.Open(tmpFile, archive.ModeWrite)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not create Horizon archive")
	}

	if err = task.Transfer(export, output); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not export Horizon archive")
	}

	if err = output.Close(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not close Horizon archive")
	}

	input, err := os.Open(tmpFile)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not open Horizon archive")
	}
	defer input.Close()

	filename := path.Base(strings.TrimSpace(c.Param("filename")))
	if filename == "." || filename == "/" || filename == "" {
		filename = fmt.Sprintf("horizon_%s.zip", time.Now().Format("20060102_150405"))
	}
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", contentDispositionAttachment(filename))
	if _, err = io.Copy(c.Writer, input); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not write Horizon archive response")
	}
	return nil
}

const releaseHorizonOptionsTemplate = "studio/releases/partials/horizon_options.html"

type releaseHorizonOption struct {
	ID      ulid.ULID
	Name    string
	Version string
}

// Renders the Releases that match the supplied filters.
func (s *Server) ListReleaseHorizonOptions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	query := &api.ReleaseListQuery{}
	if err := c.ShouldBindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse release export query")
	}

	// In order to filter by agent ID, we need to fetch all agent tasks first
	// and add those task IDs to the query.
	// TODO: when we can add subqueries, remove this and do an agent-task subquery in ReleaseListQuery.Filter
	if !query.AgentID.IsZero() {
		query.AgentIDs = append([]ulid.ULID{query.AgentID}, query.AgentIDs...)
	}
	if len(query.AgentIDs) > 0 {
		tasks, err := s.store.ListTasks(ctx, filter.Where("agent_id", filter.In, query.AgentIDs))
		if err != nil {
			return s.ReplyStoreError(err, resource.Release)
		}
		for _, task := range tasks {
			if task != nil {
				query.TaskIDs = append(query.TaskIDs, task.ID)
			}
		}
	}

	releases, err := s.store.ListReleases(ctx, query.Filter(DefaultListOrder))
	if err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}
	if len(releases) == 0 {
		c.HTML(http.StatusOK, releaseHorizonOptionsTemplate, scene.New(c).WithAPIData([]releaseHorizonOption(nil)))
		return nil
	}

	taskIDs := make([]ulid.ULID, 0, len(releases))
	for _, release := range releases {
		taskIDs = append(taskIDs, release.TaskID)
	}
	tasks, err := s.store.ListTasks(ctx, filter.Where("id", filter.In, taskIDs))
	if err != nil {
		return s.ReplyStoreError(err, resource.Release)
	}
	taskNames := make(map[ulid.ULID]string, len(tasks))
	for _, task := range tasks {
		if task != nil {
			taskNames[task.ID] = task.Name
		}
	}

	data := make([]releaseHorizonOption, 0, len(releases))
	for _, release := range releases {
		if release == nil {
			continue
		}
		option := releaseHorizonOption{
			ID:      release.ID,
			Version: release.Version.String(),
			Name:    taskNames[release.TaskID],
		}
		if option.Name == "" {
			option.Name = release.ID.String()
		}
		data = append(data, option)
	}

	c.HTML(http.StatusOK, releaseHorizonOptionsTemplate, scene.New(c).WithAPIData(data))
	return nil
}
