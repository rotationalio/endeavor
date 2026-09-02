package compass

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"time"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/radish/backoff"
)

// New creates a new Compassv1 client that implements the client interface.
func New(endpoint string, opts ...ClientOption) (_ Client, err error) {
	c := &Compassv1{}
	if c.endpoint, err = url.Parse(endpoint); err != nil {
		return nil, fmt.Errorf("could not parse endpoint: %s", err)
	}

	// Apply options.
	for _, opt := range opts {
		if err = opt(c); err != nil {
			return nil, err
		}
	}

	// Create a default client if an http client isn't specified.
	if c.client == nil {
		c.client = &http.Client{
			Transport:     nil,
			CheckRedirect: nil,
			Timeout:       config.MustGet().Compass.Timeout,
		}

		// Create cookie jar for CSRF
		if c.client.Jar, err = cookiejar.New(nil); err != nil {
			return nil, fmt.Errorf("could not create cookiejar: %w", err)
		}
	}

	return c, nil
}

type Compassv1 struct {
	endpoint   *url.URL
	client     *http.Client
	creds      *credentials.Credentials
	backoff    backoff.BackOff
	maxRetries int
}

// Ensure the Compassv1 implements the client interface
var _ Client = &Compassv1{}

//===========================================================================
// Client Methods
//===========================================================================

const domainExtractionEP = "/api/compass/domain-extraction"

func (c *Compassv1) GenerateDomain(ctx context.Context, in *GenerateDomainRequest) (out *GenerateDomainResponse, err error) {
	if err = c.CreateWithBackoff(ctx, domainExtractionEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

const previewAgentEP = "/api/compass/define-business-objective"

func (c *Compassv1) GenerateAgentPreview(ctx context.Context, in *GenerateAgentPreviewRequest) (out *GenerateAgentPreviewResponse, err error) {
	if err = c.CreateWithBackoff(ctx, previewAgentEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

const createTasksAndMetricsEP = "/api/compass/create-tasks-and-metrics"

func (c *Compassv1) GenerateTasksAndMetrics(ctx context.Context, in *GenerateTasksAndMetricsRequest) (out *GenerateTasksAndMetricsResponse, err error) {
	if err = c.CreateWithBackoff(ctx, createTasksAndMetricsEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

const testCasesEP = "/api/compass/test-case-generation"

func (c *Compassv1) GenerateTestCases(ctx context.Context, in *GenerateTestCasesRequest) (out *GenerateTestCasesResponse, err error) {
	if err = c.CreateWithBackoff(ctx, testCasesEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

const experimentationEP = "/api/compass/experimentation"

func (c *Compassv1) GenerateExperiments(ctx context.Context, in *GenerateExperimentsRequest) (out *GenerateExperimentsResponse, err error) {
	if err = c.CreateWithBackoff(ctx, experimentationEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

//===========================================================================
// REST Resource Methods
//===========================================================================

func (c *Compassv1) Create(ctx context.Context, endpoint string, in, out any) (err error) {
	var req *http.Request
	if req, err = c.NewRequest(ctx, http.MethodPost, endpoint, in, nil); err != nil {
		return err
	}

	if _, err = c.Do(req, &out, true); err != nil {
		return err
	}

	return nil
}

//===========================================================================
// Helper Methods
//===========================================================================

const (
	userAgent    = "Endeavor Compass Client/v1"
	accept       = "application/json"
	acceptLang   = "en-US,en"
	acceptEncode = "gzip, deflate, br"
	contentType  = "application/json; charset=utf-8"
)

func (c *Compassv1) CreateWithBackoff(ctx context.Context, endpoint string, in, out any) (err error) {
	attempts := 0
	for {
		var cerr error
		if cerr = c.Create(ctx, endpoint, in, out); cerr == nil {
			return nil
		}

		err = RequestError(err, cerr)
		if !shouldRetry(cerr) {
			return err
		}

		attempts++
		if attempts > c.maxRetries {
			return RequestError(err, errors.New("max retries exceeded"))
		}

		if c.backoff != nil {
			time.Sleep(c.backoff.Delay(attempts))
		}
	}
}

func (c *Compassv1) NewRequest(ctx context.Context, method, path string, data any, params *url.Values) (req *http.Request, err error) {
	// Resolve the URL reference from the path.
	url := c.endpoint.ResolveReference(&url.URL{Path: path})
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

	// Create the http request.
	if req, err = http.NewRequestWithContext(ctx, method, url.String(), body); err != nil {
		return nil, fmt.Errorf("could not create request: %s", err)
	}

	// Set headers on the request.
	req.Header.Add("User-Agent", userAgent)
	req.Header.Add("Accept", accept)
	req.Header.Add("Accept-Language", acceptLang)
	req.Header.Add("Accept-Encoding", acceptEncode)
	req.Header.Add("Content-Type", contentType)

	// Authorization: per-request bearer from context overrides client credentials.
	if tok, ok := bearerTokenFromContext(ctx); ok {
		req.Header.Set("Authorization", "Bearer "+tok)
	} else if c.creds != nil {
		var token string
		if token, err = c.creds.Token(); err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// Add CSRF protection if its available
	if c.client.Jar != nil {
		// Set cookies from the request context
		if requestCookies, ok := cookiesFromContext(ctx); ok {
			c.client.Jar.SetCookies(url, requestCookies)
		}
		cookies := c.client.Jar.Cookies(url)

		for _, cookie := range cookies {
			if cookie.Name == "endeavor_csrf_token" {
				req.Header.Add("X-Endeavor-CSRF-Token", cookie.Value)
			}
		}
	}

	return req, nil
}

// Do executes an http request against the server, performs error checking, and
// deserializes the response data into the specified struct.
func (c *Compassv1) Do(req *http.Request, data any, checkStatus bool) (rep *http.Response, err error) {
	if rep, err = c.client.Do(req); err != nil {
		return rep, fmt.Errorf("could not execute request: %s", err)
	}
	defer rep.Body.Close()

	body, err := io.ReadAll(rep.Body)
	if err != nil {
		return rep, fmt.Errorf("could not read response body: %w", err)
	}

	// Detect http status errors if they've occurred.
	if checkStatus {
		if rep.StatusCode < 200 || rep.StatusCode >= 300 {
			// Attempt to read the error response from JSON, if available.
			serr := &StatusError{
				StatusCode: rep.StatusCode,
			}

			if err = json.Unmarshal(body, &serr.Reply); err == nil {
				return rep, serr
			}

			// If we can't read a reply from JSON return a generic response.
			serr.Reply = Reply{
				Success: false,
				Error:   http.StatusText(rep.StatusCode),
			}
			return rep, serr
		}
	}

	// Deserialize the JSON data from the body.
	if data != nil && rep.StatusCode >= 200 && rep.StatusCode < 300 && rep.StatusCode != http.StatusNoContent {
		ct := rep.Header.Get("Content-Type")
		if ct != "" {
			mt, _, err := mime.ParseMediaType(ct)
			if err != nil {
				return nil, &ParsingError{err: fmt.Errorf("malformed content-type header: %w", err)}
			}

			if mt != accept {
				return nil, &ParsingError{err: fmt.Errorf("unexpected content type: %q", mt)}
			}
		}

		if err = json.Unmarshal(body, data); err != nil {
			return nil, &ParsingError{err: fmt.Errorf("could not deserialize response data: %w", err)}
		}
	}

	return rep, nil
}

//===========================================================================
// Context Helpers
//===========================================================================

// compassBearerContextKey is the type for [context.Context] values produced by [ContextWithBearer].
type compassBearerContextKey struct{}

// ContextWithBearer returns ctx with a JWT used as Authorization: Bearer on
// Compass HTTP requests. It overrides static client credentials from [WithAccessToken].
func ContextWithBearer(parent context.Context, accessToken string) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithValue(parent, compassBearerContextKey{}, accessToken)
}

// bearerTokenFromContext returns the JWT set by [ContextWithBearer], if any.
func bearerTokenFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	s, ok := ctx.Value(compassBearerContextKey{}).(string)
	return s, ok && s != ""
}

// compassCookiesContextKey is the type for [context.Context] values produced by [ContextWithCookies].
type compassCookiesContextKey struct{}

// ContextWithCookies returns ctx with the cookies set by [SetCookies].
func ContextWithCookies(parent context.Context, cookies []*http.Cookie) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithValue(parent, compassCookiesContextKey{}, cookies)
}

// cookiesFromContext returns the cookies set by [ContextWithCookies], if any.
func cookiesFromContext(ctx context.Context) ([]*http.Cookie, bool) {
	if ctx == nil {
		return nil, false
	}
	cookies, ok := ctx.Value(compassCookiesContextKey{}).([]*http.Cookie)
	return cookies, ok
}
