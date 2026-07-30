/*
Package endpoints constructs URLs on demand for the API and the server and cal also
extract route information to provide to the Gin router.
*/
package endpoints

import (
	"net/url"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Default environments are considered to be "production" environments that do not need
// environment prefixing in the constructed URL. E.g. urls with these environments
// exclude the environment name from the constructed URL path.
var defaultEnvironments = map[string]struct{}{
	"production": {},
	"prod":       {},
	"live":       {},
}

// TODO: this is just a stub to get us through this PR.
func New(uri string, agentID any, taskID any, version *semver.Version) *Endpoint {
	ep := &Endpoint{}
	ep.base, _ = url.Parse(uri)
	ep.Version = version

	switch v := agentID.(type) {
	case string:
		ep.Parent = &Endpoint{ResourceSlug: v}
	case ulid.ULID:
		ep.Parent = &Endpoint{ResourceID: v}
	}

	switch v := taskID.(type) {
	case string:
		ep.ResourceSlug = v
	case ulid.ULID:
		ep.ResourceID = v
	}

	return ep
}

// Constructs a URL on demand based on the provided route information. It is used to
// dynamically construct URLs for tasks and workflows using the origin information
// provided by the endpoint factory. By default the endpoint will be constructed using
// the slug values if available, falling back to the ULID values if not. The endpoint
// also smartely uses the environment name. If the environment name is "production" or
// "prod", the endpoint will omit the environment name from the constructed URL.
//
// Consider the following example
type Endpoint struct {
	base         *url.URL        // This should contain the scheme and host of the API or server as well as any path prefix.
	Environment  string          // The name of the environment to construct the endpoint for.
	Parent       *Endpoint       // The parent endpoint to construct the endpoint against (e.g. the agent ID and slug)
	ResourceID   ulid.ULID       // The ULID of the task or workflow to construct the endpoint for.
	ResourceSlug string          // The slug of the task or workflow to construct the endpoint for.
	Version      *semver.Version // The version of the task or workflow to construct the endpoint for.
}

// Returns a URL constructed based on the endpoint information, prioritizes slugs over
// IDs but falls back to the IDs if the slugs are not available.
func (e *Endpoint) URL() *url.URL {
	pathComponents := make([]string, 0, 3)

	// Only add the environment name if it is not a default environment.
	if e.Environment != "" {
		if _, ok := defaultEnvironments[e.Environment]; !ok {
			pathComponents = append(pathComponents, e.Environment)
		}
	}

	// Add the parent endpoint information if it is set.
	if e.Parent != nil {
		if pc := e.Parent.pathComponent(); pc != "" {
			pathComponents = append(pathComponents, pc)
		}
	}

	// Add the resource ID or slug.
	if pc := e.pathComponent(); pc != "" {
		pathComponents = append(pathComponents, pc)
	}

	out := &url.URL{
		Scheme: e.base.Scheme,
		Host:   e.base.Host,
	}

	// TODO: deal with errors?
	out.Path, _ = url.JoinPath(e.base.Path, pathComponents...)

	// Add the version as a query string
	// TODO: should this be a path component?
	if e.Version != nil {
		out.RawQuery = url.Values{
			"version": []string{e.Version.String()},
		}.Encode()
	}

	return out
}

// Returns a string representation of the endpoint URL.
func (e *Endpoint) String() string {
	return e.URL().String()
}

// Returns a URL constructed based on the endpoint information prioritizing the ULID
// values over the slugs to find a URL that cannot change.
func (e *Endpoint) IdentityURL() *url.URL {
	return nil
}

// Returns all possible URLs.
func (e *Endpoint) List() []*url.URL {
	return nil
}

func (e *Endpoint) pathComponent() string {
	if e.ResourceSlug != "" {
		return e.ResourceSlug
	}

	if !e.ResourceID.IsZero() {
		return e.ResourceID.String()
	}

	return ""
}
