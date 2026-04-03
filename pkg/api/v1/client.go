package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/credentials"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/query"
)

// New creates a new APIv1 client that implements the Client interface.
func New(endpoint string, opts ...ClientOption) (_ Client, err error) {
	c := &APIv1{}
	if c.endpoint, err = url.Parse(endpoint); err != nil {
		return nil, fmt.Errorf("could not parse endpoint: %s", err)
	}

	// Apply our options
	for _, opt := range opts {
		if err = opt(c); err != nil {
			return nil, err
		}
	}

	// If an http client isn't specified, create a default client.
	if c.client == nil {
		c.client = &http.Client{
			Transport:     nil,
			CheckRedirect: nil,
			Timeout:       30 * time.Second,
		}

		// Create cookie jar for CSRF
		if c.client.Jar, err = cookiejar.New(nil); err != nil {
			return nil, fmt.Errorf("could not create cookiejar: %w", err)
		}
	}

	return c, nil
}

// APIv1 implements the v1 Client interface for making requests to the Endeavor API.
type APIv1 struct {
	endpoint *url.URL                // the base url for all requests
	client   *http.Client            // used to make http requests to the server
	creds    credentials.Credentials // default credentials used to authorize requests
}

// Ensure the APIv1 implements the Client interface
var _ Client = &APIv1{}

//===========================================================================
// Client Methods
//===========================================================================

const statusEP = "/v1/status"

func (s *APIv1) Status(ctx context.Context) (out *StatusReply, err error) {
	// Make the HTTP request
	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodGet, statusEP, nil, nil); err != nil {
		return nil, err
	}

	// NOTE: we cannot use s.Do because we want to parse 503 Unavailable errors
	var rep *http.Response
	if rep, err = s.client.Do(req); err != nil {
		return nil, err
	}
	defer rep.Body.Close()

	// Detect other errors
	if rep.StatusCode != http.StatusOK && rep.StatusCode != http.StatusServiceUnavailable {
		return nil, &StatusError{StatusCode: rep.StatusCode, Reply: Reply{Error: http.StatusText(rep.StatusCode)}}
	}

	// Deserialize the JSON data from the response
	out = &StatusReply{}
	if err = json.NewDecoder(rep.Body).Decode(out); err != nil {
		return nil, fmt.Errorf("could not deserialize status reply: %s", err)
	}
	return out, nil
}

//=============================================================================
// Provider Methods
//=============================================================================

const providerLLMEP = "/v1/providers/llms"

func (s *APIv1) GetProviderLLM(ctx context.Context, in *LLMSearchQuery) (out *LLM, err error) {
	// Parse URL parameters
	var params url.Values
	if params, err = query.Values(in); err != nil {
		return nil, err
	}

	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodGet, providerLLMEP, nil, &params); err != nil {
		return nil, err
	}

	if _, err = s.Do(req, &out, true); err != nil {
		return nil, err
	}

	return out, nil
}

//=========================================================================
// Model Methods
//=========================================================================

const llmEP = "/v1/llms"

func (s *APIv1) ListLLMs(ctx context.Context, in *LLMListQuery) (out *LLMList, err error) {
	if err = s.List(ctx, llmEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateLLM(ctx context.Context, in *LLM) (out *LLM, err error) {
	if err = s.Create(ctx, llmEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetLLM(ctx context.Context, id ulid.ULID) (out *LLM, err error) {
	endpoint, _ := url.JoinPath(llmEP, id.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateLLM(ctx context.Context, in *LLM) (out *LLM, err error) {
	endpoint, _ := url.JoinPath(llmEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteLLM(ctx context.Context, id ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(llmEP, id.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Agent Methods
// ===========================================================================

const agentEP = "/v1/agents"

func (s *APIv1) ListAgents(ctx context.Context, in *AgentListQuery) (out *AgentList, err error) {
	if err = s.List(ctx, agentEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateAgent(ctx context.Context, in *Agent) (out *Agent, err error) {
	if err = s.Create(ctx, agentEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetAgent(ctx context.Context, id ulid.ULID) (out *Agent, err error) {
	endpoint, _ := url.JoinPath(agentEP, id.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateAgent(ctx context.Context, in *Agent) (out *Agent, err error) {
	endpoint, _ := url.JoinPath(agentEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteAgent(ctx context.Context, id ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(agentEP, id.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Experiment Methods
//===========================================================================

const experimentEP = "/v1/experiments"

func (s *APIv1) ListExperiments(ctx context.Context) (out *ExperimentList, err error) {
	if err = s.List(ctx, experimentEP, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateExperiment(ctx context.Context, in *Experiment) (out *Experiment, err error) {
	if err = s.Create(ctx, experimentEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetExperiment(ctx context.Context, id ulid.ULID) (out *Experiment, err error) {
	endpoint, _ := url.JoinPath(experimentEP, id.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateExperiment(ctx context.Context, in *Experiment) (out *Experiment, err error) {
	endpoint, _ := url.JoinPath(experimentEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteExperiment(ctx context.Context, id ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(experimentEP, id.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Task Methods
//===========================================================================

const agentTaskEP = "tasks"
const taskEP = "/v1/tasks"

func (s *APIv1) ListTasks(ctx context.Context, taskID ulid.ULID) (out *TaskList, err error) {
	endpoint, _ := url.JoinPath(agentEP, taskID.String(), agentTaskEP)
	if err = s.List(ctx, endpoint, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateTask(ctx context.Context, agentID ulid.ULID, in *Task) (out *Task, err error) {
	endpoint, _ := url.JoinPath(agentEP, agentID.String(), agentTaskEP)
	if err = s.Create(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetTask(ctx context.Context, taskID ulid.ULID) (out *Task, err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateTask(ctx context.Context, in *Task) (out *Task, err error) {
	endpoint, _ := url.JoinPath(taskEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteTask(ctx context.Context, taskID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Test Case Methods
//===========================================================================

const taskTestCaseEP = "testcases"
const testCaseEP = "/v1/testcases"

func (s *APIv1) ListTestCases(ctx context.Context, taskID ulid.ULID, in *TestCaseListQuery) (out *TestCaseList, err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String(), taskTestCaseEP)
	if err = s.List(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateTestCase(ctx context.Context, taskID ulid.ULID, in *TestCase) (out *TestCase, err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String(), taskTestCaseEP)
	if err = s.Create(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetTestCase(ctx context.Context, testCaseID ulid.ULID) (out *TestCase, err error) {
	endpoint, _ := url.JoinPath(testCaseEP, testCaseID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateTestCase(ctx context.Context, in *TestCase) (out *TestCase, err error) {
	endpoint, _ := url.JoinPath(testCaseEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteTestCase(ctx context.Context, testCaseID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(testCaseEP, testCaseID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

func (s *APIv1) DownloadTestCases(ctx context.Context, taskID ulid.ULID, format, destination string) (err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String(), taskTestCaseEP, "download")
	params := url.Values{}
	params.Set("format", format)

	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodGet, endpoint, nil, &params); err != nil {
		return err
	}

	var rep *http.Response
	var data []byte
	if rep, err = s.client.Do(req); err != nil {
		return err
	}
	defer rep.Body.Close()

	if rep.StatusCode != http.StatusOK {
		return &StatusError{StatusCode: rep.StatusCode, Reply: Reply{Error: http.StatusText(rep.StatusCode)}}
	}

	if data, err = io.ReadAll(rep.Body); err != nil {
		return err
	}

	return os.WriteFile(destination, data, 0600)
}

func (s *APIv1) UploadTestCases(ctx context.Context, taskID ulid.ULID, path string) (out []*TestCase, err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String(), taskTestCaseEP, "upload")
	url := s.endpoint.ResolveReference(&url.URL{Path: endpoint})

	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	var file *os.File
	if file, err = os.Open(path); err != nil {
		return nil, err
	}
	defer file.Close()

	// Get the file extension for setting the content type
	contentType := mime.TypeByExtension(filepath.Ext(file.Name()))

	// Add the content details
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, file.Name()))
	h.Set("Content-Type", contentType)

	var fw io.Writer
	if fw, err = w.CreatePart(h); err != nil {
		return nil, err
	}

	if _, err = io.Copy(fw, file); err != nil {
		return nil, err
	}
	w.Close()

	var req *http.Request
	if req, err = http.NewRequestWithContext(ctx, http.MethodPost, url.String(), &b); err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	// Add authentication and authorization header.
	if s.creds != nil {
		var token string
		if token, err = s.creds.AccessToken(); err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	var rep *http.Response
	if rep, err = s.client.Do(req); err != nil {
		return nil, err
	}
	defer rep.Body.Close()

	if rep.StatusCode != http.StatusCreated {
		return nil, &StatusError{StatusCode: rep.StatusCode, Reply: Reply{Error: http.StatusText(rep.StatusCode)}}
	}

	if err = json.NewDecoder(rep.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

//===========================================================================
// Metric Methods
//===========================================================================

const metricEP = "/v1/metrics"

func (s *APIv1) ListMetrics(ctx context.Context, taskID ulid.ULID, in *MetricListQuery) (out *MetricList, err error) {
	endpoint, _ := url.JoinPath(metricEP, taskID.String())
	if err = s.List(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetMetric(ctx context.Context, metricID ulid.ULID) (out *Metric, err error) {
	endpoint, _ := url.JoinPath(metricEP, metricID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateMetric(ctx context.Context, taskID ulid.ULID, in *Metric) (out *Metric, err error) {
	endpoint, _ := url.JoinPath(metricEP, taskID.String())
	if err = s.Create(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateMetric(ctx context.Context, in *Metric) (out *Metric, err error) {
	endpoint, _ := url.JoinPath(metricEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteMetric(ctx context.Context, metricID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(metricEP, metricID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Run Methods
//===========================================================================

const taskRunEP = "runs"
const runEP = "/v1/runs"

func (s *APIv1) ListRuns(ctx context.Context, taskID ulid.ULID, in *RunListQuery) (out *RunList, err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String(), taskRunEP)
	if err = s.List(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateRun(ctx context.Context, taskID ulid.ULID, in *CreateRunRequest) (out *Run, err error) {
	endpoint, _ := url.JoinPath(taskEP, taskID.String(), taskRunEP)
	if err = s.Create(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetRun(ctx context.Context, runID ulid.ULID) (out *Run, err error) {
	endpoint, _ := url.JoinPath(runEP, runID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateRun(ctx context.Context, in *Run) (out *Run, err error) {
	endpoint, _ := url.JoinPath(runEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteRun(ctx context.Context, runID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(runEP, runID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Model Result Methods
//===========================================================================

const modelResultEP = "results"

func (s *APIv1) ListGenerations(ctx context.Context, runID ulid.ULID, in *GenerationListQuery) (out *GenerationList, err error) {
	endpoint, _ := url.JoinPath("/v1/runs", runID.String(), modelResultEP)
	if err = s.List(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

//===========================================================================
// Review Methods
//===========================================================================

const reviewEP = "/v1/reviews"

func (s *APIv1) ListReviews(ctx context.Context, in *ReviewListQuery) (out *ReviewList, err error) {
	if err = s.List(ctx, reviewEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateReview(ctx context.Context, in *Review) (out *Review, err error) {
	if err = s.Create(ctx, reviewEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetReview(ctx context.Context, reviewID ulid.ULID) (out *Review, err error) {
	endpoint, _ := url.JoinPath(reviewEP, reviewID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateReview(ctx context.Context, in *Review) (out *Review, err error) {
	endpoint, _ := url.JoinPath(reviewEP, in.ID.String())
	in.ID = ulid.ULID{} // ID is passed in the URL path, ignore any value in the body

	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteReview(ctx context.Context, reviewID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(reviewEP, reviewID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Feedback Methods
//===========================================================================

const feedbackEP = "/v1/feedback"

func (s *APIv1) ListFeedback(ctx context.Context, in *FeedbackListQuery) (out *FeedbackList, err error) {
	if err = s.List(ctx, feedbackEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateFeedback(ctx context.Context, in *Feedback) (out *Feedback, err error) {
	if err = s.Create(ctx, feedbackEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetFeedback(ctx context.Context, feedbackID ulid.ULID) (out *Feedback, err error) {
	endpoint, _ := url.JoinPath(feedbackEP, feedbackID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateFeedback(ctx context.Context, in *Feedback) (out *Feedback, err error) {
	endpoint, _ := url.JoinPath(feedbackEP, in.ID.String())
	in.ID = ulid.ULID{} // ID is passed in the URL path, ignore any value in the body

	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteFeedback(ctx context.Context, feedbackID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(feedbackEP, feedbackID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// User Methods
//===========================================================================

const userEP = "/v1/users"

func (s *APIv1) ListUsers(ctx context.Context, in *UserListQuery) (out *UserList, err error) {
	if err = s.List(ctx, userEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateUser(ctx context.Context, in *User) (out *User, err error) {
	if err = s.Create(ctx, userEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetUser(ctx context.Context, userID ulid.ULID) (out *User, err error) {
	endpoint, _ := url.JoinPath(userEP, userID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateUser(ctx context.Context, in *User) (out *User, err error) {
	endpoint, _ := url.JoinPath(userEP, in.ID.String())
	in.ID = ulid.ULID{} // ID is passed in the URL path, ignore any value in the body

	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteUser(ctx context.Context, userID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(userEP, userID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Integration Methods
// ===========================================================================

const integrationEP = "/v1/integrations"

func (s *APIv1) ListIntegrations(ctx context.Context, in *IntegrationListQuery) (out *IntegrationList, err error) {
	if err = s.List(ctx, integrationEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateIntegration(ctx context.Context, in *Integration) (out *Integration, err error) {
	if err = s.Create(ctx, integrationEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetIntegration(ctx context.Context, id ulid.ULID) (out *Integration, err error) {
	endpoint, _ := url.JoinPath(integrationEP, id.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateIntegration(ctx context.Context, in *Integration) (out *Integration, err error) {
	endpoint, _ := url.JoinPath(integrationEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteIntegration(ctx context.Context, id ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(integrationEP, id.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Notification Methods
//===========================================================================

const notificationEP = "/v1/notifications"

func (s *APIv1) ListNotifications(ctx context.Context, in *NotificationListQuery) (out *NotificationList, err error) {
	if err = s.List(ctx, notificationEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) CreateNotification(ctx context.Context, in *Notification) (out *Notification, err error) {
	if err = s.Create(ctx, notificationEP, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) GetNotification(ctx context.Context, notificationID ulid.ULID) (out *Notification, err error) {
	endpoint, _ := url.JoinPath(notificationEP, notificationID.String())
	if err = s.Detail(ctx, endpoint, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) UpdateNotification(ctx context.Context, in *Notification) (out *Notification, err error) {
	endpoint, _ := url.JoinPath(notificationEP, in.ID.String())
	if err = s.Update(ctx, endpoint, in, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *APIv1) DeleteNotification(ctx context.Context, notificationID ulid.ULID) (err error) {
	endpoint, _ := url.JoinPath(notificationEP, notificationID.String())
	if err = s.Delete(ctx, endpoint); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// REST Resource Methods
//===========================================================================

func (s *APIv1) List(ctx context.Context, endpoint string, in interface{}, out interface{}) (err error) {
	var params url.Values
	if params, err = query.Values(in); err != nil {
		return fmt.Errorf("could not encode page query: %w", err)
	}

	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodGet, endpoint, nil, &params); err != nil {
		return err
	}

	if _, err = s.Do(req, &out, true); err != nil {
		return err
	}

	return nil
}

func (s *APIv1) Create(ctx context.Context, endpoint string, in, out interface{}) (err error) {
	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodPost, endpoint, in, nil); err != nil {
		return err
	}

	if _, err = s.Do(req, &out, true); err != nil {
		return err
	}
	return nil
}

func (s *APIv1) Detail(ctx context.Context, endpoint string, out interface{}) (err error) {
	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodGet, endpoint, nil, nil); err != nil {
		return err
	}

	if _, err = s.Do(req, &out, true); err != nil {
		return err
	}
	return nil
}

func (s *APIv1) Update(ctx context.Context, endpoint string, in, out interface{}) (err error) {
	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodPut, endpoint, in, nil); err != nil {
		return err
	}

	if _, err = s.Do(req, &out, true); err != nil {
		return err
	}
	return nil
}

func (s *APIv1) Delete(ctx context.Context, endpoint string) (err error) {
	var req *http.Request
	if req, err = s.NewRequest(ctx, http.MethodDelete, endpoint, nil, nil); err != nil {
		return err
	}

	if _, err = s.Do(req, nil, true); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Helper Methods
//===========================================================================

const (
	userAgent    = "Endeavor API Client/v1"
	accept       = "application/json"
	acceptLang   = "en-US,en"
	acceptEncode = "gzip, deflate, br"
	contentType  = "application/json; charset=utf-8"
)

func (s *APIv1) NewRequest(ctx context.Context, method, path string, data interface{}, params *url.Values) (req *http.Request, err error) {
	// Resolve the URL reference from the path
	url := s.endpoint.ResolveReference(&url.URL{Path: path})
	if params != nil && len(*params) > 0 {
		url.RawQuery = params.Encode()
	}

	var body io.ReadWriter
	switch {
	case data == nil:
		body = nil
	default:
		body = &bytes.Buffer{}
		if err = json.NewEncoder(body).Encode(data); err != nil {
			return nil, fmt.Errorf("could not serialize request data as json: %s", err)
		}
	}

	// Create the http request
	if req, err = http.NewRequestWithContext(ctx, method, url.String(), body); err != nil {
		return nil, fmt.Errorf("could not create request: %s", err)
	}

	// Set the headers on the request
	req.Header.Add("User-Agent", userAgent)
	req.Header.Add("Accept", accept)
	req.Header.Add("Accept-Language", acceptLang)
	req.Header.Add("Accept-Encoding", acceptEncode)
	req.Header.Add("Content-Type", contentType)

	// If there is a request ID on the context, set it on the request, otherwise generate one
	var requestID string
	if requestID, _ = RequestIDFromContext(ctx); requestID == "" {
		requestID = ulid.Make().String()
	}
	req.Header.Add("X-Request-ID", requestID)

	// Add authentication and authorization header.
	if s.creds != nil {
		var token string
		if token, err = s.creds.AccessToken(); err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// Add CSRF protection if its available
	if s.client.Jar != nil {
		cookies := s.client.Jar.Cookies(url)
		for _, cookie := range cookies {
			if cookie.Name == "csrf_token" {
				req.Header.Add("X-CSRF-TOKEN", cookie.Value)
			}
		}
	}

	return req, nil
}

// Do executes an http request against the server, performs error checking, and
// deserializes the response data into the specified struct.
func (s *APIv1) Do(req *http.Request, data interface{}, checkStatus bool) (rep *http.Response, err error) {
	if rep, err = s.client.Do(req); err != nil {
		return rep, fmt.Errorf("could not execute request: %s", err)
	}
	defer rep.Body.Close()

	// Detect http status errors if they've occurred
	if checkStatus {
		if rep.StatusCode < 200 || rep.StatusCode >= 300 {
			// Attempt to read the error response from JSON, if available
			serr := &StatusError{
				StatusCode: rep.StatusCode,
			}

			if err = json.NewDecoder(rep.Body).Decode(&serr.Reply); err == nil {
				return rep, serr
			}

			// If we can't read a reply from JSON return a generic response
			serr.Reply = Reply{
				Success: false,
				Error:   http.StatusText(rep.StatusCode),
			}
			return rep, serr
		}
	}

	// Deserialize the JSON data from the body
	if data != nil && rep.StatusCode >= 200 && rep.StatusCode < 300 && rep.StatusCode != http.StatusNoContent {
		ct := rep.Header.Get("Content-Type")
		if ct != "" {
			mt, _, err := mime.ParseMediaType(ct)
			if err != nil {
				return nil, fmt.Errorf("malformed content-type header: %w", err)
			}

			if mt != accept {
				return nil, fmt.Errorf("unexpected content type: %q", mt)
			}
		}

		if err = json.NewDecoder(rep.Body).Decode(data); err != nil {
			return nil, fmt.Errorf("could not deserialize response data: %s", err)
		}
	}

	return rep, nil
}
