package compass

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
)

// RefineClient executes the deployed refinement releases (the Go port of the
// Compass2 run_agent helper). It authenticates with an API key against the
// configured auth endpoint and caches the resulting access token.
type RefineClient struct {
	baseURL      *url.URL
	authURL      string
	clientID     string
	clientSecret string
	refreshToken string
	client       *http.Client

	mu          sync.Mutex
	accessToken string
}

// WithUserTokens makes the client use a user's tokens instead of the API key.
func (c *RefineClient) WithUserTokens(access, refresh string) *RefineClient {
	c.accessToken, c.refreshToken = access, refresh
	return c
}

// NewRefineClient creates a client for the releases hosted at baseURL.
func NewRefineClient(baseURL, authURL, clientID, clientSecret string, timeout time.Duration) (*RefineClient, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("could not parse refine url: %w", err)
	}
	if timeout <= 0 {
		timeout = 150 * time.Second
	}
	return &RefineClient{
		baseURL:      u,
		authURL:      authURL,
		clientID:     clientID,
		clientSecret: clientSecret,
		client:       &http.Client{Timeout: timeout},
	}, nil
}

// Run calls the latest release of agent/task, or the direct endpoint when it is
// not empty, with payload as the template
// context and returns the release output as a JSON object. The release may
// return its output either as an object or as a JSON encoded string.
func (c *RefineClient) Run(ctx context.Context, agent, task, direct string, payload any) (out map[string]any, err error) {
	body, err := json.Marshal(map[string]any{"context": payload})
	if err != nil {
		return nil, fmt.Errorf("could not serialize refine request: %w", err)
	}

	endpoint := c.baseURL.ResolveReference(&url.URL{Path: "/api/" + url.PathEscape(agent) + "/" + url.PathEscape(task)}).String()
	if direct != "" {
		endpoint = direct
	}

	// Retry once with a fresh token if the cached token was rejected.
	for attempt := 0; attempt < 2; attempt++ {
		var token string
		if token, err = c.token(ctx, attempt > 0); err != nil {
			return nil, err
		}

		var (
			status int
			data   []byte
		)
		if status, data, err = c.post(ctx, endpoint, token, body); err != nil {
			return nil, err
		}

		if status == http.StatusUnauthorized && attempt == 0 {
			continue
		}
		if status < 200 || status >= 300 {
			return nil, fmt.Errorf("release %s/%s returned %d: %s", agent, task, status, strings.TrimSpace(string(data)))
		}
		return decodeRefineOutput(agent, task, data)
	}
	return nil, errors.New("could not authenticate with the refine release")
}

func decodeRefineOutput(agent, task string, data []byte) (map[string]any, error) {
	var envelope struct {
		Output json.RawMessage `json:"output"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, fmt.Errorf("could not parse release %s/%s response: %w", agent, task, err)
	}

	raw := bytes.TrimSpace(envelope.Output)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, fmt.Errorf("release %s/%s response is missing output", agent, task)
	}

	// A string output holds the JSON document the model produced.
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("could not parse release %s/%s output: %w", agent, task, err)
		}
		raw = []byte(s)
	}

	out := make(map[string]any)
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("release %s/%s output is not a JSON object: %w", agent, task, err)
	}
	return out, nil
}

func (c *RefineClient) post(ctx context.Context, endpoint, token string, body []byte) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rep, err := c.client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("could not execute refine request: %w", err)
	}
	defer rep.Body.Close()

	data, err := io.ReadAll(rep.Body)
	if err != nil {
		return rep.StatusCode, nil, fmt.Errorf("could not read refine response: %w", err)
	}
	return rep.StatusCode, data, nil
}

// token returns the cached access token, authenticating with the API key if
// there is none or refresh is true.
func (c *RefineClient) token(ctx context.Context, refresh bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.accessToken != "" && !refresh {
		return c.accessToken, nil
	}

	authURL, payload := c.authURL, map[string]string{"client_id": c.clientID, "client_secret": c.clientSecret}
	if c.refreshToken != "" {
		// A user token is renewed with its refresh token at the reauthenticate endpoint.
		authURL = strings.TrimSuffix(c.authURL, "/authenticate") + "/reauthenticate"
		payload = map[string]string{"refresh_token": c.refreshToken}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	status, data, err := c.post(ctx, authURL, "", body)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("refine authentication failed with status %d", status)
	}

	var creds struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err = json.Unmarshal(data, &creds); err != nil || creds.AccessToken == "" {
		return "", errors.New("refine authentication response did not contain an access token")
	}

	c.accessToken = creds.AccessToken
	if c.refreshToken != "" && creds.RefreshToken != "" {
		c.refreshToken = creds.RefreshToken
	}
	return c.accessToken, nil
}

// RefineFeatures are the independent parts of an experiment the combined release can change.
const (
	FeaturePrompts     = "prompts"     // refine the system and user prompts
	FeatureDescription = "description" // write a new experiment description
	FeatureModel       = "model"       // select a model from available_models
	FeatureModelParams = "model_params"
)

// refineFeatures builds the features flags the combined release's templates read.
func refineFeatures(on ...string) map[string]bool {
	flags := map[string]bool{FeaturePrompts: false, FeatureDescription: false, FeatureModel: false, FeatureModelParams: false}
	for _, name := range on {
		flags[name] = true
	}
	return flags
}

// RefineFeatureNames lists every valid feature name.
var RefineFeatureNames = []string{FeaturePrompts, FeatureDescription, FeatureModel, FeatureModelParams}

// RefineExperiment runs the combined release for the selected features only. base is
// the release input (agent, task, experiment, metrics). availableModels is sent only
// when the model feature is on. Features that are off are left out of the output.
// Note that model_params is handled by a separate release; the combined release just
// receives the flag.
func (c *RefineClient) RefineExperiment(ctx context.Context, cfg config.RefineConfig, base map[string]any, features []string, availableModels []map[string]any) (map[string]any, error) {
	payload := cloneInput(base)
	payload["features"] = refineFeatures(features...)
	for _, f := range features {
		if f == FeatureModel {
			payload["available_models"] = availableModels
		}
	}
	return c.Run(ctx, cfg.CombinedAgent, cfg.CombinedTask, cfg.CombinedURL, payload)
}

func cloneInput(in map[string]any) map[string]any {
	out := make(map[string]any, len(in)+2)
	for k, v := range in {
		out[k] = v
	}
	return out
}
