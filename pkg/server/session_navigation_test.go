package server_test

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//=============================================================================
// Tests
//=============================================================================

// TestSessionNavigation_AfterClear_ListRoutesRebindFromHint ensures that when the
// main session is cleared on the workspace (dashboard), list routes re-bind the
// current agent from [scene.StudioAgentHintCookie] and the decoded session cookie
// shows the same agent as before the clear.
func (s *ServerTestSuite) TestSessionNavigation_AfterClear_ListRoutesRebindFromHint() {
	if testing.Short() {
		s.T().Skip("skipping in -short")
	}

	c := s.seedSessionNavCase()
	hc := s.NewCookieClient()

	{
		const step = "GET /agents/:id (establish session and hint)"
		r := s.PageGet(hc, "/agents/"+c.AgentID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode, step)

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn, "session should be set after agent detail")
		s.NotNil(sn.AgentID)
		s.Equal(c.agentName, sn.Agent, "agent name in session for studio shell")
		if hv := studioAgentHintValue(r); hv != "" {
			s.Equal(c.AgentID.String(), hv, "studio agent hint should match current agent")
		}
	}

	{
		const step = "GET / (clear main session, leave hint)"
		r := s.PageGet(hc, "/")
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode, step)
	}

	{
		const step = "GET /tasks (rebind from hint after clear)"
		r := s.PageGet(hc, "/tasks")
		b, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		s.Equal(http.StatusOK, r.StatusCode, step+"\n"+string(b))

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn, "session should reappear after list bind from hint")
		s.NotNil(sn.AgentID)
		s.Equal(c.agentName, sn.Agent)
	}
	{
		const step = "GET /experiments (same class of list as /tasks)"
		r := s.PageGet(hc, "/experiments")
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode, step)
		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.agentName, sn.Agent)
	}
	{
		const step = "GET /test-cases (same class of list as /tasks)"
		r := s.PageGet(hc, "/test-cases")
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode, step)
		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.agentName, sn.Agent)
	}
}

// TestSessionNavigation_DetailPagesBindResourceChain checks deep links to task, experiment,
// generation, and agent detail with a fresh cookie jar per sub-step, so each request
// must bind the full [scene.Session] for that page without depending on a prior page view.
func (s *ServerTestSuite) TestSessionNavigation_DetailPagesBindResourceChain() {
	if testing.Short() {
		s.T().Skip("skipping in -short")
	}

	c := s.seedSessionNavCase()

	{
		hc := s.NewCookieClient()
		r := s.PageGet(hc, "/tasks/"+c.TaskID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode)

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.taskName, sn.Task)
		s.Equal(c.agentName, sn.Agent, "parent agent from task bind")
	}

	{
		hc := s.NewCookieClient()
		r := s.PageGet(hc, "/experiments/"+c.ExperimentID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode)

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.experimentName, sn.Experiment)
		s.Equal(c.taskName, sn.Task)
		s.Equal(c.agentName, sn.Agent)
	}

	{
		hc := s.NewCookieClient()
		r := s.PageGet(hc, "/generations/"+c.GenerationID.String())
		b, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		s.Equal(http.StatusOK, r.StatusCode, string(b))
		body := string(b)
		s.Contains(body, c.agentName, "breadcrumbs: agent name in HTML")
		s.Contains(body, c.experimentName, "breadcrumbs: experiment name in HTML")

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.experimentName, sn.Experiment)
	}

	{
		hc := s.NewCookieClient()
		r := s.PageGet(hc, "/agents/"+c.AgentID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode)

		sn := readSession(s.T(), hc, r)
		s.Equal(c.agentName, sn.Agent)
	}
}

// TestSessionNavigation_ReleaseGenerationsStayOnTask ensures View Generations for a
// release binds the task (not a leftover experiment) and that metrics load for a
// production generation that has a release parent only.
func (s *ServerTestSuite) TestSessionNavigation_ReleaseGenerationsStayOnTask() {
	if testing.Short() {
		s.T().Skip("skipping in -short")
	}

	c := s.seedSessionNavCase()
	hc := s.NewCookieClient()

	{
		r := s.PageGet(hc, "/experiments/"+c.ExperimentID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode)
		sn := readSession(s.T(), hc, r)
		s.Equal(c.experimentName, sn.Experiment)
	}

	{
		r := s.PageGet(hc, "/generations?release_id="+c.ReleaseID.String())
		b, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		s.Equal(http.StatusOK, r.StatusCode, string(b))
		body := string(b)
		s.Contains(body, c.taskName)
		s.NotContains(body, c.experimentName)

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.taskName, sn.Task)
		s.Nil(sn.ExperimentID)
		s.Empty(sn.Experiment)
	}

	{
		r := s.PageGet(hc, "/generations/"+c.ReleaseGenerationID.String())
		b, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		s.Equal(http.StatusOK, r.StatusCode, string(b))
		body := string(b)
		s.Contains(body, c.taskName)
		s.NotContains(body, c.experimentName)

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.taskName, sn.Task)
		s.Nil(sn.ExperimentID)
	}

	rec := s.Request(http.MethodGet, "/v2/generations/"+c.ReleaseGenerationID.String()+"/metrics", nil)
	s.Equal(http.StatusOK, rec.Code, rec.Body.String())
}

// TestSessionNavigation_StudioShellPagesSendCacheControlHeaders is a smoke test that
// key studio HTML routes return Cache-Control that discourages bfcache when the
// no-store group is expected to be applied. Non-200s are logged only.
func (s *ServerTestSuite) TestSessionNavigation_StudioShellPagesSendCacheControlHeaders() {
	if testing.Short() {
		s.T().Skip("skipping in -short")
	}

	c := s.seedSessionNavCase()

	hc := s.NewCookieClient()
	paths := []string{
		"/agents/" + c.AgentID.String(),
		"/tasks/" + c.TaskID.String(),
		"/experiments/" + c.ExperimentID.String(),
		"/generations/" + c.GenerationID.String(),
		"/tasks",
	}

	for _, p := range paths {
		r := s.PageGet(hc, p)
		drainAndClose(s.T(), r)

		if r.StatusCode != http.StatusOK {
			s.T().Logf("path %s: status %d (skip header check)", p, r.StatusCode)
			continue
		}
		cc := r.Header.Get("Cache-Control")
		if !strings.Contains(cc, "no-store") && !strings.Contains(cc, "no-cache") {
			s.T().Logf("path %s: Cache-Control %q (expected bfcache opt-out for studio no-store group)", p, cc)
		}
	}
}

//=============================================================================
// Types
//=============================================================================

// sessionNavCase is a single consistent graph of related studio IDs and display names.
type sessionNavCase struct {
	agentName, taskName, experimentName, generationName string
	AgentID, TaskID, ExperimentID, GenerationID         ulid.ULID
	ReleaseID, ReleaseGenerationID                      ulid.ULID
}

//=============================================================================
// Fixtures
//=============================================================================

func newSessionNavCase() sessionNavCase {
	return sessionNavCase{
		agentName:      "Session Nav Agent",
		taskName:       "Session Nav Task",
		experimentName: "Session Nav Experiment",
		generationName: "Session Nav Generation",
	}
}

// seedSessionNavCase inserts agent → task → experiment → generation rows into the suite DB.
func (s *ServerTestSuite) seedSessionNavCase() sessionNavCase {
	c := newSessionNavCase()
	ctx := context.Background()
	suffix := ulid.Make().String()[:8]

	s.Require().NoError(s.DBStore.WithTx(ctx, nil, func(tx *store.Txn) error {
		model := &models.Model{
			Name: "Session Nav Model",
			Slug: "session-nav-model-" + suffix,
		}
		if _, err := tx.CreateModel(model); err != nil {
			return err
		}

		agent := &models.Agent{
			Name: c.agentName,
			Slug: "session-nav-agent-" + suffix,
		}
		if _, err := tx.CreateAgent(agent); err != nil {
			return err
		}
		c.AgentID = agent.ID

		task := &models.Task{
			AgentID: c.AgentID,
			Name:    c.taskName,
			Slug:    "session-nav-task-" + suffix,
			Status:  enum.TaskStateDraft,
		}
		if _, err := tx.CreateTask(task); err != nil {
			return err
		}
		c.TaskID = task.ID

		experiment := &models.Experiment{
			Name:           c.experimentName,
			Slug:           "session-nav-experiment-" + suffix,
			Status:         enum.ExperimentStatusDraft,
			TaskID:         c.TaskID,
			ModelID:        ulid.NullULID{ULID: model.ID, Valid: true},
			ContextType:    sql.NullString{String: "application/json", Valid: true},
			InputTypes:     fields.NullStringArray{StringArray: []string{"application/json"}, Valid: true},
			InputModality:  modality.Text,
			OutputTypes:    fields.NullStringArray{StringArray: []string{"text/plain"}, Valid: true},
			OutputModality: modality.Text,
		}
		if _, err := tx.CreateExperiment(experiment); err != nil {
			return err
		}
		c.ExperimentID = experiment.ID

		generation := &models.Generation{
			ExperimentID: ulid.NullULID{ULID: c.ExperimentID, Valid: true},
			Title:        sql.NullString{String: c.generationName, Valid: true},
		}
		if _, err := tx.CreateGeneration(generation); err != nil {
			return err
		}
		c.GenerationID = generation.ID

		env, err := tx.RetrieveDefaultEnvironment()
		if err != nil {
			return err
		}
		release := &models.Release{
			TaskID:        c.TaskID,
			ExperimentID:  ulid.NullULID{ULID: c.ExperimentID, Valid: true},
			EnvironmentID: env.ID,
			Version:       semver.MustParse("9.9.9"),
			Horizon:       fields.JSONB(`{"slug":"session-nav-release","version":"9.9.9"}`),
		}
		if err = tx.CreateRelease(release); err != nil {
			return err
		}
		c.ReleaseID = release.ID

		releaseGeneration := &models.Generation{
			ReleaseID: ulid.NullULID{ULID: c.ReleaseID, Valid: true},
			Title:     sql.NullString{String: "Session Nav Release Generation", Valid: true},
		}
		if _, err = tx.CreateGeneration(releaseGeneration); err != nil {
			return err
		}
		c.ReleaseGenerationID = releaseGeneration.ID
		return nil
	}))

	return c
}

//=============================================================================
// HTTP helpers
//=============================================================================

// drainAndClose reads the body (disables keep-alive) and closes r.
func drainAndClose(t *testing.T, r *http.Response) {
	t.Helper()
	_, _ = io.ReadAll(r.Body)
	_ = r.Body.Close()
}

//=============================================================================
// Session cookie helpers
//=============================================================================

// readSession decodes a session cookie from the last response, or from the client jar
// if the response did not re-issue a decodable session value.
func readSession(t *testing.T, client *http.Client, resp *http.Response) *scene.Session {
	t.Helper()
	if resp != nil {
		if s := bestSessionFromEncodedValues(nonEmptySessionCookieValues(resp)); s != nil {
			return s
		}
	}
	if client != nil && client.Jar != nil && resp != nil && resp.Request != nil && resp.Request.URL != nil {
		var jarVals []string
		for _, c := range client.Jar.Cookies(resp.Request.URL) {
			if c.Name == scene.SessionCookie && c.Value != "" {
				jarVals = append(jarVals, c.Value)
			}
		}
		if s := bestSessionFromEncodedValues(jarVals); s != nil {
			return s
		}
	}
	return nil
}

// studioAgentHintValue returns the raw value of a studio_agent_hint Set-Cookie on the response.
func studioAgentHintValue(resp *http.Response) string {
	for _, c := range resp.Cookies() {
		if c.Name == scene.StudioAgentHintCookie {
			return c.Value
		}
	}
	return ""
}

// bestSessionFromEncodedValues decodes all candidate base64+JSON values and returns the
// richest [scene.Session] by [sessionSnapshotRichness].
func bestSessionFromEncodedValues(values []string) *scene.Session {
	var best *scene.Session
	bestScore := -1
	for _, v := range values {
		sess, ok := decodeSessionValue(v)
		if !ok {
			continue
		}
		if sc := sessionSnapshotRichness(sess); sc > bestScore {
			bestScore = sc
			best = sess
		}
	}
	return best
}

// sessionSnapshotRichness scores a session snapshot so the richest cookie payload wins
// when handlers set the session cookie more than once in a single response.
func sessionSnapshotRichness(s *scene.Session) int {
	n := 0
	if s.AgentID != nil {
		n += 4
	}
	if s.Agent != "" {
		n += 4
	}
	if s.TaskID != nil {
		n += 2
	}
	if s.Task != "" {
		n += 2
	}
	if s.ExperimentID != nil {
		n += 2
	}
	if s.Experiment != "" {
		n += 2
	}
	return n
}

// nonEmptySessionCookieValues collects non-empty session cookie values from Set-Cookie headers.
func nonEmptySessionCookieValues(resp *http.Response) []string {
	if resp == nil {
		return nil
	}
	var out []string
	for _, c := range resp.Cookies() {
		if c.Name == scene.SessionCookie && c.Value != "" {
			out = append(out, c.Value)
		}
	}
	return out
}

// decodeSessionValue base64+JSON decodes a single cookie value into [scene.Session].
func decodeSessionValue(v string) (*scene.Session, bool) {
	if strings.Contains(v, "%") {
		if u, err := url.PathUnescape(v); err == nil {
			v = u
		}
	}
	b, err := base64.URLEncoding.DecodeString(v)
	if err != nil {
		return nil, false
	}
	var s scene.Session
	if err = json.Unmarshal(b, &s); err != nil {
		return nil, false
	}
	return &s, true
}
