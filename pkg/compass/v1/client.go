package compass

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/cookiejar"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/api/v1/credentials"
	"go.rtnl.ai/endeavor/pkg/config"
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
			Timeout:       config.MustGet().Compass.GetTimeout(),
		}

		// Create cookie jar for CSRF
		if c.client.Jar, err = cookiejar.New(nil); err != nil {
			return nil, fmt.Errorf("could not create cookiejar: %w", err)
		}
	}

	return c, nil
}

type Compassv1 struct {
	endpoint *url.URL
	client   *http.Client
	creds    credentials.Credentials
}

// Ensure the Compassv1 implements the client interface
var _ Client = &Compassv1{}

//===========================================================================
// Client Methods
//===========================================================================

const domainExtractionEP = "/api/compass/domain-extraction"

func (c *Compassv1) GenerateDomain(ctx context.Context, in *GenerateDomainRequest) (out *GenerateDomainResponse, err error) {
	if err = c.Create(ctx, domainExtractionEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

const previewAgentEP = "/api/compass/define-business-objective"

func (c *Compassv1) GenerateAgentPreview(ctx context.Context, in *GenerateAgentPreviewRequest) (out *GenerateAgentPreviewResponse, err error) {
	if err = c.Create(ctx, previewAgentEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

const createTasksAndMetricsEP = "/api/compass/create-tasks-and-metrics"

func (c *Compassv1) GenerateTasksAndMetrics(ctx context.Context, in *GenerateTasksAndMetricsRequest) (out *GenerateTasksAndMetricsResponse, err error) {
	if err = c.Create(ctx, createTasksAndMetricsEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

const testCasesEP = "/api/compass/test-case-generation"

func (c *Compassv1) GenerateTestCases(ctx context.Context, in *GenerateTestCasesRequest) (out *GenerateTestCasesResponse, err error) {
	if err = c.Create(ctx, testCasesEP, in, &out); err != nil {
		return nil, err
	}
	if err = out.Validate(); err != nil {
		return nil, err
	}

	return out, nil
}

const experimentationEP = "/api/compass/experimentation"

func (c *Compassv1) GenerateExperiments(ctx context.Context, in *GenerateExperimentsRequest) (out *GenerateExperimentsResponse, err error) {
	if err = c.Create(ctx, experimentationEP, in, &out); err != nil {
		return nil, err
	}

	return out, nil
}

//===========================================================================
// REST Resource Methods
//===========================================================================

func (c *Compassv1) Create(ctx context.Context, endpoint string, in, out interface{}) (err error) {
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

func (c *Compassv1) NewRequest(ctx context.Context, method, path string, data interface{}, params *url.Values) (req *http.Request, err error) {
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
		if token, err = c.creds.AccessToken(); err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// Add CSRF protection if its available
	if c.client.Jar != nil {
		cookies := c.client.Jar.Cookies(url)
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
func (c *Compassv1) Do(req *http.Request, data interface{}, checkStatus bool) (rep *http.Response, err error) {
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

			prep := compassPrepareJSONBody(body)

			if err = json.Unmarshal(prep, &serr.Reply); err == nil {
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
				return nil, fmt.Errorf("malformed content-type header: %w", err)
			}

			if mt != accept {
				return nil, fmt.Errorf("unexpected content type: %q", mt)
			}
		}

		prep := compassPrepareJSONBody(body)
		if len(prep) == 0 {
			return nil, fmt.Errorf("no response body: (%d raw bytes)", len(body))
		}

		if err = json.Unmarshal(prep, data); err != nil {
			return nil, fmt.Errorf("could not deserialize response data: %w", err)
		}
	}

	return rep, nil
}

//===========================================================================
// JSON Body Normalization
//===========================================================================

// compassStripMarkdownCodeFences removes a leading/trailing ``` or ```json wrapper
// sometimes returned by LLMs despite instructions to emit raw JSON only.
func compassStripMarkdownCodeFences(b []byte) []byte {
	b = bytes.TrimSpace(b)

	// Remove leading ``` or ```json wrappers (may repeat). Do not split on the
	// first newline inside the JSON object; only strip the optional "json"
	// label immediately after the opening fence.
	for bytes.HasPrefix(bytes.TrimSpace(b), []byte("```")) {
		b = bytes.TrimSpace(b)
		b = bytes.TrimPrefix(b, []byte("```"))
		if bytes.HasPrefix(b, []byte("json")) {
			b = b[len("json"):]
		}
		b = bytes.TrimSpace(b)
	}

	// Remove trailing ``` or ```json wrappers.
	b = bytes.TrimSpace(b)
	for {
		before, ok := bytes.CutSuffix(b, []byte("```"))
		if !ok {
			break
		}
		b = bytes.TrimSpace(before)
	}
	return b
}

// compassBraceBlockLooksLikeTemplateToken reports whether obj is a balanced {...}
// segment that cannot be a JSON object with keys (e.g. LLM "{domain}" placeholders).
// Empty objects `{}` / `{ }` are not treated as templates.
func compassBraceBlockLooksLikeTemplateToken(obj []byte) bool {
	if len(obj) < 2 || obj[0] != '{' || obj[len(obj)-1] != '}' {
		return false
	}
	if bytes.Contains(obj, []byte{'"'}) {
		return false
	}
	inner := bytes.TrimSpace(obj[1 : len(obj)-1])
	return len(inner) > 0
}

// compassExtractJSONObjectFromOpen returns the exclusive end index of the object
// starting at open (which must point at '{'). If the object is not closed, it returns
// len(b) and complete==false.
func compassExtractJSONObjectFromOpen(b []byte, open int) (end int, complete bool) {
	depth := 0
	inString := false
	escape := false

	for i := open; i < len(b); i++ {
		c := b[i]
		if escape {
			escape = false
			continue
		}
		if inString {
			if c == '\\' {
				escape = true
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}

		switch c {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i + 1, true
			}
		}
	}
	return len(b), false
}

// compassExtractJSONObject returns the first top-level JSON object slice in b,
// respecting string literals so braces inside strings do not end the object early.
// Scanning begins at each candidate '{' so stray '}' in preamble text cannot throw off
// depth tracking; shallow "{token}" blocks without JSON strings (e.g. "{domain}") are
// skipped so the following JSON object can be selected.
func compassExtractJSONObject(b []byte) []byte {
	search := 0
	for search < len(b) {
		idx := bytes.IndexByte(b[search:], '{')
		if idx < 0 {
			return b
		}
		open := search + idx

		end, complete := compassExtractJSONObjectFromOpen(b, open)
		if !complete {
			return b[open:]
		}

		obj := b[open:end]
		if compassBraceBlockLooksLikeTemplateToken(obj) {
			search = end
			continue
		}
		return obj
	}
	return b
}

// compassEscapeLiteralNewlinesInStrings replaces bare newline (\n) and carriage-return
// (\r) bytes that appear inside JSON string literals with their two-character JSON escape
// sequences. LLMs occasionally emit multi-line string values with literal line breaks,
// and cause json.Unmarshal to fail with  "invalid character '\n' in string literal".
func compassEscapeLiteralNewlinesInStrings(b []byte) []byte {
	var out []byte
	inString := false
	escape := false

	for i := range len(b) {
		c := b[i]

		if escape {
			escape = false
			if out != nil {
				out = append(out, c)
			}
			continue
		}

		if inString {
			switch c {
			case '\\':
				escape = true
				if out != nil {
					out = append(out, c)
				}
			case '"':
				inString = false
				if out != nil {
					out = append(out, c)
				}
			case '\n':
				if out == nil {
					out = make([]byte, i, len(b)+16)
					copy(out, b[:i])
				}
				out = append(out, '\\', 'n')
			case '\r':
				if out == nil {
					out = make([]byte, i, len(b)+16)
					copy(out, b[:i])
				}
				out = append(out, '\\', 'r')
			default:
				if out != nil {
					out = append(out, c)
				}
			}
		} else {
			if c == '"' {
				inString = true
			}
			if out != nil {
				out = append(out, c)
			}
		}
	}

	if out == nil {
		return b
	}
	return out
}

// compassPrepareJSONBody normalizes common LLM formatting issues before json.Unmarshal.
func compassPrepareJSONBody(b []byte) []byte {
	b = compassStripMarkdownCodeFences(b)
	b = compassExtractJSONObject(b)
	return compassEscapeLiteralNewlinesInStrings(b)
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
