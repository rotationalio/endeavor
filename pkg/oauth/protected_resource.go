package oauth

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"go.rtnl.ai/endeavor/pkg/errors"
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
	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	probe := &ProtectedResourceProbe{
		metadata:  client,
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
	for _, challenge := range challenges {
		if !strings.EqualFold(challenge.Scheme, "bearer") {
			continue
		}
		metadataURL := strings.TrimSpace(challenge.Params["resource_metadata"])
		if metadataURL == "" {
			continue
		}

		metadata, err := oauthex.GetProtectedResourceMetadata(ctx, metadataURL, observed.resourceURL, p.metadata)
		if err != nil {
			return nil, false, fmt.Errorf("oauth: load protected-resource metadata: %w", err)
		}
		if len(metadata.AuthorizationServers) == 0 {
			return nil, false, errors.New("oauth: protected resource has no authorization server")
		}
		return &ProtectedResource{
			Issuer:   metadata.AuthorizationServers[0],
			Resource: metadata.Resource,
			Scopes:   strings.Fields(challenge.Params["scope"]),
		}, true, nil
	}
	return nil, false, nil
}
