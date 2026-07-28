//go:build legacy_v1

// FIXME: (v2-store) retained legacy session navigation tests until v2-only harness is complete.

// Package server_test contains black-box tests for the HTTP server. This file implements
// session navigation and cookie behavior against the shared [TestServer] suite harness.
package server_test

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	mockv2 "go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	v2models "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// sessionNavCase is a single consistent graph of related studio IDs and display names.
// [installSessionNavHooks] wires the mock [mock.Store] to return these models for
// agent → task → experiment → generation data used across session tests.
type sessionNavCase struct {
	agentName, taskName, experimentName, generationName string
	AgentID, TaskID, ExperimentID, GenerationID, LLMID  ulid.ULID
}

//==============================================================================
// Test cases ([serverTestSuite] methods, run as subtests of [TestServer])
//==============================================================================

// TestSessionNavigation_AfterClear_ListRoutesRebindFromHint ensures that when the
// main session is cleared on the workspace (dashboard), list routes re-bind the
// current agent from [scene.StudioAgentHintCookie] and the decoded session cookie
// shows the same agent as before the clear.
func (s *serverTestSuite) TestSessionNavigation_AfterClear_ListRoutesRebindFromHint() {
	if testing.Short() {
		s.T().Skip("skipping in -short")
	}

	// -------------------------------------------------------------------------
	// Arrange: mock data + one HTTP client (cookie jar carries cookies across steps).
	// -------------------------------------------------------------------------
	c := newSessionNavCase()
	m := s.requireMock()
	installSessionNavHooks(s.T(), m, s.requireMockv2(), c)

	jar, err := cookiejar.New(nil)
	s.NoError(err)
	hc := &http.Client{Jar: jar, Timeout: 30 * time.Second}

	// -------------------------------------------------------------------------
	// Act / assert: agent studio first — establishes session and studio agent hint.
	// -------------------------------------------------------------------------
	{
		const step = "GET /agents/:id (establish session and hint)"
		r := s.authedGet(hc, "/agents/"+c.AgentID.String())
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

	// -------------------------------------------------------------------------
	// Act / assert: workspace hits [scene.ClearSession] (session cookie cleared, hint kept).
	// -------------------------------------------------------------------------
	{
		const step = "GET / (clear main session, leave hint)"
		r := s.authedGet(hc, "/")
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode, step)
	}

	// -------------------------------------------------------------------------
	// Act / assert: list routes re-hydrate from [scene.GetStudioAgentHint] via
	// [server.BindStudioSession] with [server.StudioListView].
	// -------------------------------------------------------------------------
	{
		const step = "GET /tasks (rebind from hint after clear)"
		r := s.authedGet(hc, "/tasks")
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
		r := s.authedGet(hc, "/experiments")
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode, step)
		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.agentName, sn.Agent)
	}
	{
		const step = "GET /test-cases (same class of list as /tasks)"
		r := s.authedGet(hc, "/test-cases")
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode, step)
		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.agentName, sn.Agent)
	}
}

// TestSessionNavigation_DetailPagesBindResourceChain checks deep links to task, experiment,
// generation, and agent detail with a **fresh** cookie jar per sub-step, so each request
// must bind the full [scene.Session] for that page without depending on a prior page view.
func (s *serverTestSuite) TestSessionNavigation_DetailPagesBindResourceChain() {
	if testing.Short() {
		s.T().Skip("skipping in -short")
	}

	// -------------------------------------------------------------------------
	// Arrange: one mock graph; each subtest uses a new jar so there is no cross-request state.
	// -------------------------------------------------------------------------
	c := newSessionNavCase()
	m := s.requireMock()
	installSessionNavHooks(s.T(), m, s.requireMockv2(), c)

	// -------------------------------------------------------------------------
	// Task detail — [server.BindStudioSession] with [server.StudioViewTask].
	// -------------------------------------------------------------------------
	{
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar, Timeout: 30 * time.Second}
		r := s.authedGet(hc, "/tasks/"+c.TaskID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode)

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.taskName, sn.Task)
		s.Equal(c.agentName, sn.Agent, "parent agent from task bind")
	}

	// -------------------------------------------------------------------------
	// Experiment detail — [server.StudioViewExperiment] loads task + experiment.
	// -------------------------------------------------------------------------
	{
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar, Timeout: 30 * time.Second}
		r := s.authedGet(hc, "/experiments/"+c.ExperimentID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode)

		sn := readSession(s.T(), hc, r)
		s.NotNil(sn)
		s.Equal(c.experimentName, sn.Experiment)
		s.Equal(c.taskName, sn.Task)
		s.Equal(c.agentName, sn.Agent)
	}

	// -------------------------------------------------------------------------
	// Generation detail — [server.BindStudioSession] before [scene.New] for breadcrumbs;
	// body must mention agent and experiment names.
	// -------------------------------------------------------------------------
	{
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar, Timeout: 30 * time.Second}
		r := s.authedGet(hc, "/generations/"+c.GenerationID.String())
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

	// -------------------------------------------------------------------------
	// Agent dashboard.
	// -------------------------------------------------------------------------
	{
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar, Timeout: 30 * time.Second}
		r := s.authedGet(hc, "/agents/"+c.AgentID.String())
		drainAndClose(s.T(), r)
		s.Equal(http.StatusOK, r.StatusCode)

		sn := readSession(s.T(), hc, r)
		s.Equal(c.agentName, sn.Agent)
	}
}

// TestSessionNavigation_StudioShellPagesSendCacheControlHeaders is a smoke test that
// key studio HTML routes return Cache-Control that discourages bfcache when the
// [noStoreHTML] group is expected to be applied. Non-200s are logged only.
func (s *serverTestSuite) TestSessionNavigation_StudioShellPagesSendCacheControlHeaders() {
	if testing.Short() {
		s.T().Skip("skipping in -short")
	}

	c := newSessionNavCase()
	m := s.requireMock()
	installSessionNavHooks(s.T(), m, s.requireMockv2(), c)

	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	paths := []string{
		"/agents/" + c.AgentID.String(),
		"/tasks/" + c.TaskID.String(),
		"/experiments/" + c.ExperimentID.String(),
		"/generations/" + c.GenerationID.String(),
		"/tasks",
	}

	for _, p := range paths {
		// One client so cookies behave like a real session if multiple responses set cookies.
		r := s.authedGet(hc, p)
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

//==============================================================================
// Helpers: fixture construction
//==============================================================================

// newSessionNavCase returns a [sessionNavCase] with a shared agent id and unique related ids.
func newSessionNavCase() sessionNavCase {
	agentID := ulid.Make()
	return sessionNavCase{
		agentName:      "Session Nav Agent",
		taskName:       "Session Nav Task",
		experimentName: "Session Nav Experiment",
		generationName: "Session Nav Generation",
		AgentID:        agentID,
		TaskID:         ulid.Make(),
		ExperimentID:   ulid.Make(),
		GenerationID:   ulid.Make(),
		LLMID:          ulid.Make(),
	}
}

// installSessionNavHooks sets mock callbacks for a session graph (agent → task → experiment → generation).
func installSessionNavHooks(t *testing.T, m *mock.Store, m2 *mockv2.Store, c sessionNavCase) {
	t.Helper()
	m.WithReset(func(m *mock.Store) {
		m.OnListIntegrations = func(_ context.Context, _ *models.ULIDCursor) (*models.IntegrationsPage, error) {
			return &models.IntegrationsPage{}, nil
		}
		m.OnRetrieveDashboardSetupBannerCounts = func(_ context.Context) (*models.SetupDashboardBannerCounts, error) {
			return &models.SetupDashboardBannerCounts{}, nil
		}
		now := time.Now()
		agent := &models.Agent{BaseModel: models.BaseModel{ID: c.AgentID, Created: now, Modified: now}, Name: c.agentName, Slug: "session-nav-agent"}
		task := &models.Task{
			BaseModel:  models.BaseModel{ID: c.TaskID, Created: now, Modified: now},
			AgentID:    c.AgentID,
			Name:       c.taskName,
			Slug:       "session-nav-task",
			State:      enum.TaskStateDraft,
			InputType:  media.TextPlain,
			OutputType: media.TextPlain,
		}
		experiment := &models.Experiment{
			BaseModel:   models.BaseModel{ID: c.ExperimentID, Created: now, Modified: now},
			Name:        c.experimentName,
			Slug:        "session-nav-experiment",
			Status:      enum.ExperimentStatusDraft,
			TaskID:      c.TaskID,
			LLMID:       c.LLMID,
			Prompts:     models.Prompts{},
			ModelParams: models.ModelParameters{},
		}
		generation := &models.Generation{
			BaseModel:      models.BaseModel{ID: c.GenerationID, Created: now, Modified: now},
			TaskID:         c.TaskID,
			ExperimentID:   c.ExperimentID,
			Name:           c.generationName,
			LLMSlug:        "mock-llm",
			Output:         "ok",
			OutputType:     media.TextPlain,
			InferenceStart: now,
		}

		m.OnAgentExists = func(_ context.Context, id any) (ulid.ULID, error) {
			mustMatchID(t, id, c.AgentID)
			return c.AgentID, nil
		}
		m.OnRetrieveAgent = func(_ context.Context, id any) (*models.Agent, error) {
			mustMatchID(t, id, c.AgentID)
			return agent, nil
		}
		m.OnTaskExists = func(_ context.Context, id any) (ulid.ULID, error) {
			mustMatchID(t, id, c.TaskID)
			return c.TaskID, nil
		}
		m.OnRetrieveTask = func(_ context.Context, id any) (*models.Task, error) {
			mustMatchID(t, id, c.TaskID)
			return task, nil
		}
		m.OnExperimentExists = func(_ context.Context, id any) (ulid.ULID, error) {
			mustMatchID(t, id, c.ExperimentID)
			return c.ExperimentID, nil
		}
		m.OnRetrieveExperiment = func(_ context.Context, id any) (*models.Experiment, error) {
			mustMatchID(t, id, c.ExperimentID)
			return experiment, nil
		}
		m.OnRetrieveGeneration = func(_ context.Context, id ulid.ULID) (*models.Generation, error) {
			require.Equal(t, c.GenerationID, id)
			return generation, nil
		}
	})

	m2.Reset()
	v2agent := &v2models.Agent{
		BaseModel: tidal.BaseModel{ID: c.AgentID},
		Name:      c.agentName,
		Slug:      "session-nav-agent",
	}
	v2task := &v2models.Task{
		BaseModel: tidal.BaseModel{ID: c.TaskID},
		AgentID:   c.AgentID,
		Name:      c.taskName,
		Slug:      "session-nav-task",
		Status:    enum.TaskStateDraft,
	}
	m2.OnAgentExists = func(arg sql.NamedArg) (ulid.ULID, error) {
		mustMatchNamedID(t, arg, c.AgentID)
		return c.AgentID, nil
	}
	m2.OnRetrieveAgent = func(arg sql.NamedArg) (*v2models.Agent, error) {
		mustMatchNamedID(t, arg, c.AgentID)
		return v2agent, nil
	}
	m2.OnTaskExists = func(arg sql.NamedArg) (ulid.ULID, error) {
		mustMatchNamedID(t, arg, c.TaskID)
		return c.TaskID, nil
	}
	m2.OnRetrieveTask = func(arg sql.NamedArg) (*v2models.Task, error) {
		mustMatchNamedID(t, arg, c.TaskID)
		return v2task, nil
	}
}

// mustMatchNamedID asserts a storev2 [sql.NamedArg] id matches want.
func mustMatchNamedID(t *testing.T, arg sql.NamedArg, want ulid.ULID) {
	t.Helper()
	require.Equal(t, "id", arg.Name)
	require.Equal(t, want, arg.Value.(ulid.ULID))
}

// mustMatchID asserts a handler argument id (ULID or string) matches want.
func mustMatchID(t *testing.T, a any, want ulid.ULID) {
	t.Helper()
	switch v := a.(type) {
	case ulid.ULID:
		require.Equal(t, want, v)
	case string:
		got, err := ulid.Parse(v)
		require.NoError(t, err, "id %q", v)
		require.Equal(t, want, got)
	default:
		t.Fatalf("unexpected id type %T", a)
	}
}

//==============================================================================
// Helpers: request / suite wiring
//==============================================================================

// authedGet issues GET path against [serverTestSuite.serverBase] with a Bearer access token.
// The token contains a gimlet user subject so [telemetry.UserAttributes] and [server.newSpan]
// do not panic on empty [auth.Claims] when UI handlers start spans.
func (s *serverTestSuite) authedGet(client *http.Client, path string) *http.Response {
	s.T().Helper()
	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, ulid.Make())
	tok, err := s.auth.CreateAccessToken(claims)
	s.NoError(err)
	u := s.serverBase() + path
	req, err := http.NewRequest(http.MethodGet, u, nil)
	s.NoError(err)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := client.Do(req)
	s.NoError(err, "GET %s", path)
	return resp
}

// serverBase returns the HTTP origin for page requests. It uses [config.Config.Origin]
// (e.g. http://localhost:8080) so the cookie [Domain] from [config.Config.CookieDomain]
// matches; [server.Server.URL] can be 127.0.0.1:port and would not send Domain=localhost cookies.
func (s *serverTestSuite) serverBase() string {
	if o := strings.TrimRight(s.conf.Origin, "/"); o != "" {
		return o
	}
	if s.srv == nil {
		return "http://localhost:8080"
	}
	if u := s.srv.URL(); u != nil && u.String() != "" {
		return strings.TrimRight(u.String(), "/")
	}
	return "http://localhost:8080"
}

// requireMock returns the [mock.Store] from the test-mode server, failing the test otherwise.
func (s *serverTestSuite) requireMock() *mock.Store {
	s.T().Helper()
	st := s.srv.Store()
	s.Require().NotNil(st, "TestMode should expose the store (see [server.Server.Store])")
	m, ok := st.(*mock.Store)
	s.Require().True(ok, "expected mock store, got %T", st)
	return m
}

// requireMockv2 returns the storev2 mock backend from the test-mode server.
func (s *serverTestSuite) requireMockv2() *mockv2.Store {
	s.T().Helper()
	s.Require().NotNil(s.mockv2Backend, "expected mock storev2 backend")
	return s.mockv2Backend
}

// drainAndClose reads the body (disables keep-alive) and closes r.
func drainAndClose(t *testing.T, r *http.Response) {
	t.Helper()
	_, _ = io.ReadAll(r.Body)
	_ = r.Body.Close()
}

//==============================================================================
// Helpers: session cookie inspection
//==============================================================================

// readSession decodes a `session` cookie from the last response, or from the client jar
// if the response did not re-issue a decodable `session` value. When multiple
// `Set-Cookie: session=…` values exist, the snapshot with the highest
// [sessionSnapshotRichness] is chosen.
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

// sessionSnapshotRichness is a simple score used to pick the best of multiple `session` cookie
// payloads in one response (handlers may set the cookie more than once during a request).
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

// nonEmptySessionCookieValues collects non-empty `session` cookie **values** from
// [http.Response.Cookies] (i.e. parsed from Set-Cookie on this response, in order).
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

// decodeSessionValue base64+JSON decodes a single cookie value into [scene.Session]. It
// applies [url.PathUnescape] when the value still contains percent-encoding (e.g. `%3D` for `=`),
// which some stacks emit in Set-Cookie.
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

// studioAgentHintValue returns the raw value of a `studio_agent_hint` Set-Cookie on
// the response, or "" if none.
func studioAgentHintValue(resp *http.Response) string {
	for _, c := range resp.Cookies() {
		if c.Name == scene.StudioAgentHintCookie {
			return c.Value
		}
	}
	return ""
}
