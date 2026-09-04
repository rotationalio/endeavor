package oauth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"go.rtnl.ai/endeavor/pkg/errors"
	oauthhttp "go.rtnl.ai/endeavor/pkg/oauth/http"
)

// Describes the OAuth server and scopes advertised by a protected resource.
type ProtectedResource struct {
	Issuer   string
	Resource string
	Scopes   []string
}

// Observes one anonymous HTTP client without changing its responses.
type ProtectedResourceProbe struct {
	client    *http.Client
	metadata  *http.Client
	transport http.RoundTripper
	mu        sync.Mutex
	seen      *protectedResourceResponse
}

// Captures the request URL and challenge headers needed for metadata
// validation after an anonymous request fails.
type protectedResourceResponse struct {
	resourceURL string
	headers     http.Header
}

var _ http.RoundTripper = (*ProtectedResourceProbe)(nil)

// Creates an isolated client that records the first 401 unauthorized response.
func NewProtectedResourceProbe(client *http.Client) *ProtectedResourceProbe {
	if client == nil {
		client = http.DefaultClient
	}
	return newProtectedResourceProbe(client, client)
}

// Applies the manager's outbound policy to both the anonymous MCP request and
// protected-resource metadata discovery.
func (m *FlowManager) NewProtectedResourceProbe(client *http.Client) *ProtectedResourceProbe {
	if client == nil {
		client = http.DefaultClient
	}
	observed := *client
	observed.Transport = m.policy.ResourceTransport(client.Transport)
	observed.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return oauthhttp.ErrRedirect
	}
	return newProtectedResourceProbe(&observed, m.oauthClient)
}

// Creates a probe with distinct clients for the protected request and metadata
// retrieval.
func newProtectedResourceProbe(client, metadata *http.Client) *ProtectedResourceProbe {
	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	probe := &ProtectedResourceProbe{
		metadata:  metadata,
		transport: transport,
	}
	observed := *client
	observed.Transport = probe
	probe.client = &observed
	return probe
}

// Returns the isolated client used for the anonymous request.
func (p *ProtectedResourceProbe) Client() *http.Client {
	return p.client
}

// Records the first 401 unauthorized response and otherwise passes-through.
func (p *ProtectedResourceProbe) RoundTrip(request *http.Request) (*http.Response, error) {
	if request == nil || request.URL == nil {
		return nil, errors.New("oauth: protected-resource request is required")
	}
	response, err := p.transport.RoundTrip(request)
	if err != nil ||
		response == nil ||
		response.StatusCode != http.StatusUnauthorized {
		return response, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.seen == nil {
		p.seen = &protectedResourceResponse{
			resourceURL: request.URL.String(),
			headers:     response.Header.Clone(),
		}
	}
	return response, nil
}

// Returns the validated Bearer challenge from the observed response.
func (p *ProtectedResourceProbe) Challenge(ctx context.Context) (*ProtectedResource, bool, error) {
	p.mu.Lock()
	if p.seen == nil {
		p.mu.Unlock()
		return nil, false, nil
	}
	observed := protectedResourceResponse{
		resourceURL: p.seen.resourceURL,
		headers:     p.seen.headers.Clone(),
	}
	p.mu.Unlock()

	challenges, err := oauthex.ParseWWWAuthenticate(observed.headers.Values("WWW-Authenticate"))
	if err != nil {
		return nil, false, fmt.Errorf("oauth: parse protected-resource challenge: %w", err)
	}

	var fallback bool
	var scopes []string
	for _, challenge := range challenges {
		if !strings.EqualFold(challenge.Scheme, "bearer") {
			continue
		}
		metadataURL := strings.TrimSpace(challenge.Params["resource_metadata"])
		if metadataURL == "" {
			// Capture information for fallback to RFC 9728 well-known URI
			// discovery in the case that the metadata URL is not provided.
			if !fallback {
				scopes = strings.Fields(challenge.Params["scope"])
			}
			fallback = true
			continue
		}

		// Get the protected-resource metadata from the header-advertised metadata URL.
		metadata, err := oauthex.GetProtectedResourceMetadata(ctx, metadataURL, observed.resourceURL, p.metadata)
		if err != nil {
			return nil, false, fmt.Errorf("oauth: load protected-resource metadata: %w", err)
		}
		if len(metadata.AuthorizationServers) == 0 {
			return nil, false, errors.New("oauth: protected resource has no authorization server")
		}
		scopes := strings.Fields(challenge.Params["scope"])
		return &ProtectedResource{
			Issuer:   metadata.AuthorizationServers[0],
			Resource: metadata.Resource,
			Scopes:   normalizeScopes(scopes),
		}, true, nil
	}

	if !fallback {
		// No valid challenge was found.
		return nil, false, nil
	}

	// We found a valid challenge, but no metadata URL was found, so we need to
	// fallback to RFC 9728 well-known URI discovery.
	metadata, err := discoverProtectedResourceMetadata(ctx, observed.resourceURL, p.metadata)
	if err != nil {
		return nil, false, fmt.Errorf("oauth: discover protected-resource metadata: %w", err)
	}
	if len(metadata.AuthorizationServers) == 0 {
		return nil, false, errors.New("oauth: protected resource has no authorization server")
	}
	return &ProtectedResource{
		Issuer:   metadata.AuthorizationServers[0],
		Resource: metadata.Resource,
		Scopes:   normalizeScopes(scopes),
	}, true, nil
}

// Discovers protected-resource metadata using the RFC 9728 well-known URI
// fallback.
func discoverProtectedResourceMetadata(ctx context.Context, resourceURL string, client *http.Client) (*oauthex.ProtectedResourceMetadata, error) {
	resource, err := url.Parse(resourceURL)
	if err != nil || resource.Scheme == "" || resource.Host == "" {
		if err == nil {
			err = errors.New("resource URL must be absolute")
		}
		return nil, fmt.Errorf("invalid resource URL: %w", err)
	}

	base := *resource
	base.RawQuery = ""
	base.Fragment = ""
	base.RawPath = ""
	pathURL := base
	pathURL.Path = "/.well-known/oauth-protected-resource" + resource.EscapedPath()
	rootURL := base
	rootURL.Path = "/.well-known/oauth-protected-resource"

	candidates := []string{pathURL.String()}
	if rootURL.String() != pathURL.String() {
		candidates = append(candidates, rootURL.String())
	}

	var lastErr error
	for _, metadataURL := range candidates {
		metadata, metadataErr := oauthex.GetProtectedResourceMetadata(ctx, metadataURL, resourceURL, client)
		if metadataErr == nil {
			return metadata, nil
		}
		lastErr = metadataErr
	}
	return nil, lastErr
}
