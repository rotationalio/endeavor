// Package endpoints builds absolute Horizon task API URLs from a configured base,
// environment, optional version, and ordered path components (agent, task, and so on).
//
// # Base URL
//
// Call [SetBaseURL] once before [New] with the scheme, host, and path prefix you
// want endpoint segments joined onto (for example https://example.com/api).
// [New] snapshots [BaseURL] and precomputes every routable URL for the endpoint.
//
// Alternately, wrap any [New] or [NewHorizon] calls with [WithBaseURL] to create a
// new endpoint with a custom base URL for that block only.
//
// # Construction
//
// Use [New] with an optional [Environment], an optional release version, and one or more
// [PathComponent] values. Omit environment (pass nil) to exclude it from every URL.
// Omit version (pass nil) to exclude the version path segment. Each component may set
// Slug, ID, or both; [List] expands every routable combination but never mixes slugs
// and IDs within a single path.
//
// Horizon tasks are the common two-component case. Pass a [HorizonRoute] to
// [NewHorizon], or use [New] directly for other path shapes:
//
//	ep, err := endpoints.NewHorizon(endpoints.HorizonRoute{
//	    Environment: "production",
//	    AgentSlug:   "agent-slug",
//	    AgentID:     agentID,
//	    TaskSlug:    "task-slug",
//	    TaskID:      taskID,
//	    Version:     &version,
//	})
//
// Use [ParseHorizonURL] to extract environment, agent, task, and version segments from
// an existing URL or path.
//
// # Canonical URLs
//
// [Endpoint.SlugURL] returns the human-friendly path (all slugs). [Endpoint.IdentifierURL]
// returns the stable path (all ULIDs). For default environments, the environment name
// is omitted from these canonical URLs. When Version is set, it is appended as the
// final path segment.
//
// # All URLs
//
// [Endpoint.List] returns every valid path: all-slug and/or all-ID variants (never mixed
// within a path). When Version is set, only versioned paths are returned; otherwise
// only unversioned paths. For default environments, both env-less and env-prefixed
// forms are included, otherwise only env-prefixed forms are included.
package endpoints

import (
	"fmt"
	"net/url"
	"strings"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Environment names a deployment target. Pass nil to [New] when no environment segment
// should appear in any URL. When Default is true, [Endpoint.SlugURL] and
// [Endpoint.IdentifierURL] omit the environment from the path, and [Endpoint.List] also
// emits env-prefixed variants (e.g. /api/production/... in addition to /api/...).
type Environment struct {
	Name    string // Environment slug, e.g. "production" or "staging".
	Default bool   // When true, canonical URLs omit Name; List includes both forms.
}

// PathComponent is one URL path segment. Set Slug and/or ID; [Endpoint.List] uses every
// combination that stays consistently slug-based or ID-based across all components.
type PathComponent struct {
	Slug string    // Human-readable segment, e.g. agent or task slug.
	ID   ulid.ULID // Stable ULID segment.
}

// Endpoint holds precomputed URLs for an endpoint configuration.
type Endpoint struct {
	slugPath    string
	idPath      string
	basePath    string
	environment *Environment
	version     *semver.Version
	urls        urlSet
}

// urlSet holds every routable URL variant for an endpoint. Unused slots remain nil.
type urlSet struct {
	slugNoEnvNoVer *url.URL
	slugNoEnvVer   *url.URL
	slugEnvNoVer   *url.URL
	slugEnvVer     *url.URL
	idNoEnvNoVer   *url.URL
	idNoEnvVer     *url.URL
	idEnvNoVer     *url.URL
	idEnvVer       *url.URL
}

// New builds an [Endpoint] from an optional environment, optional version, and path
// components. components must be non-empty; each [PathComponent] must have Slug and/or
// ID set; and the set must form at least one complete all-slug or all-ID path. Pass
// nil for environment or version to omit those path segments.
//
// Example:
//
//	err := endpoints.SetBaseURL("https://example.com/api")
//	ver := semver.MustParse("1.0.0")
//	ep, err := endpoints.New(
//	    &endpoints.Environment{Name: "production", Default: true},
//	    &ver,
//	    endpoints.PathComponent{Slug: "agent-slug", ID: agentID},
//	    endpoints.PathComponent{Slug: "task-slug", ID: taskID},
//	)
func New(environment *Environment, version *semver.Version, components ...PathComponent) (*Endpoint, error) {
	if len(components) == 0 {
		return nil, ErrNoComponents
	}
	for i, pc := range components {
		if pc.Slug == "" && pc.ID.IsZero() {
			return nil, fmt.Errorf("endpoints: component %d: %w", i, ErrEmptyPathComponent)
		}
	}

	slugPath, slugOK := componentPath(components, true)
	idPath, idOK := componentPath(components, false)
	if !slugOK && !idOK {
		return nil, ErrNoCompletePath
	}

	base, err := BaseURL()
	if err != nil {
		return nil, err
	}

	ep := &Endpoint{
		slugPath:    slugPath,
		idPath:      idPath,
		basePath:    base.Path,
		environment: environment,
		version:     version,
	}
	ep.urls = buildURLSet(base, environment, version, slugPath, idPath)
	return ep, nil
}

// SlugURL returns the canonical human-friendly URL using every component's Slug.
// The environment segment is omitted when no environment is set or when
// [Environment.Default] is true. When Version is set, it is appended as the final
// path segment. Returns nil if any component is missing a slug.
//
// Example (default production environment):
//
//	https://example.com/api/agent-slug/task-slug/1.0.0
func (e *Endpoint) SlugURL() *url.URL {
	if e.slugPath == "" {
		return nil
	}
	if e.version != nil {
		return firstURL(e.urls.slugNoEnvVer, e.urls.slugEnvVer)
	}
	return firstURL(e.urls.slugNoEnvNoVer, e.urls.slugEnvNoVer)
}

// IdentifierURL returns the canonical stable URL using every component's ULID.
// The environment segment is omitted when no environment is set or when
// [Environment.Default] is true. When Version is set, it is appended as the final
// path segment. Returns nil if any component is missing an ID.
//
// Example (default production environment):
//
//	https://example.com/api/01JAGENT.../01JTASK.../1.0.0
func (e *Endpoint) IdentifierURL() *url.URL {
	if e.idPath == "" {
		return nil
	}
	if e.version != nil {
		return firstURL(e.urls.idNoEnvVer, e.urls.idEnvVer)
	}
	return firstURL(e.urls.idNoEnvNoVer, e.urls.idEnvNoVer)
}

// List returns every routable URL for this endpoint. Paths are either all-slug or
// all-ID (never mixed). Only modes with complete identifier sets are included.
// For default environments, both env-less and env-prefixed paths are included.
// When Version is set, only versioned paths are returned; otherwise only unversioned
// paths are returned.
//
// Example output for a default production task with slugs, IDs, and version 1.0.0:
//
//   - https://example.com/api/agent-slug/task-slug/1.0.0
//   - https://example.com/api/production/agent-slug/task-slug/1.0.0
//   - https://example.com/api/<agentID>/<taskID>/1.0.0
//   - https://example.com/api/production/<agentID>/<taskID>/1.0.0
func (e *Endpoint) List() []*url.URL {
	return e.urls.list()
}

// RoutePaths returns handler-relative paths for every routable endpoint variant.
func (e *Endpoint) RoutePaths() []string {
	if e == nil {
		return nil
	}

	prefix := strings.TrimRight(e.basePath, "/")
	urls := e.List()
	routes := make([]string, 0, len(urls))
	for _, endpoint := range urls {
		path := strings.TrimLeft(endpoint.Path, "/")
		if prefix != "" {
			base := strings.TrimLeft(prefix, "/") + "/"
			path = strings.TrimPrefix(path, base)
		}
		if path != "" {
			routes = append(routes, path)
		}
	}
	return routes
}

// String returns [Endpoint.SlugURL] as a string, or [Endpoint.IdentifierURL] when SlugURL
// is nil, or the empty string when neither is available.
func (e *Endpoint) String() string {
	if u := e.SlugURL(); u != nil {
		return u.String()
	}
	if u := e.IdentifierURL(); u != nil {
		return u.String()
	}
	return ""
}

func componentPath(components []PathComponent, useSlug bool) (string, bool) {
	segments := make([]string, 0, len(components))
	for _, pc := range components {
		if useSlug {
			if pc.Slug == "" {
				return "", false
			}
			segments = append(segments, pc.Slug)
		} else {
			if pc.ID.IsZero() {
				return "", false
			}
			segments = append(segments, pc.ID.String())
		}
	}
	path, err := joinPathSegments(segments...)
	if err != nil {
		return "", false
	}
	return path, true
}

func buildURLSet(base *url.URL, environment *Environment, version *semver.Version, slugPath, idPath string) urlSet {
	var (
		envName      string
		includeNoEnv = true
		includeEnv   = false
	)
	if environment != nil && environment.Name != "" {
		envName = environment.Name
		if environment.Default {
			includeEnv = true
		} else {
			includeNoEnv = false
			includeEnv = true
		}
	}

	withVersion := version != nil
	verSeg := ""
	if withVersion {
		verSeg = version.String()
	}

	var cache urlSet
	if slugPath != "" {
		if withVersion {
			if includeNoEnv {
				cache.slugNoEnvVer = makeAbsoluteURL(base, envName, slugPath, verSeg, false)
			}
			if includeEnv {
				cache.slugEnvVer = makeAbsoluteURL(base, envName, slugPath, verSeg, true)
			}
		} else {
			if includeNoEnv {
				cache.slugNoEnvNoVer = makeAbsoluteURL(base, envName, slugPath, "", false)
			}
			if includeEnv {
				cache.slugEnvNoVer = makeAbsoluteURL(base, envName, slugPath, "", true)
			}
		}
	}

	if idPath != "" {
		if withVersion {
			if includeNoEnv {
				cache.idNoEnvVer = makeAbsoluteURL(base, envName, idPath, verSeg, false)
			}
			if includeEnv {
				cache.idEnvVer = makeAbsoluteURL(base, envName, idPath, verSeg, true)
			}
		} else {
			if includeNoEnv {
				cache.idNoEnvNoVer = makeAbsoluteURL(base, envName, idPath, "", false)
			}
			if includeEnv {
				cache.idEnvNoVer = makeAbsoluteURL(base, envName, idPath, "", true)
			}
		}
	}

	return cache
}

// makeAbsoluteURL builds an absolute URL under base. When withEnv is false the
// environment segment is omitted; when true envName is included when non-empty.
func makeAbsoluteURL(base *url.URL, envName, componentPath, versionSeg string, withEnv bool) *url.URL {
	segments := make([]string, 0, 4)
	if withEnv && envName != "" {
		segments = append(segments, envName)
	}
	if componentPath != "" {
		segments = append(segments, strings.Split(componentPath, "/")...)
	}
	if versionSeg != "" {
		segments = append(segments, versionSeg)
	}

	out := &url.URL{
		Scheme: base.Scheme,
		Host:   base.Host,
	}
	path, err := joinPathSegments(append([]string{base.Path}, segments...)...)
	if err != nil {
		return nil
	}
	out.Path = path
	return out
}

func joinPathSegments(segments ...string) (string, error) {
	if len(segments) == 0 {
		return "", nil
	}
	return url.JoinPath(segments[0], segments[1:]...)
}

func firstURL(urls ...*url.URL) *url.URL {
	for _, u := range urls {
		if u != nil {
			return u
		}
	}
	return nil
}

func (c urlSet) list() []*url.URL {
	out := make([]*url.URL, 0, 8)
	for _, u := range []*url.URL{
		c.slugNoEnvNoVer,
		c.slugNoEnvVer,
		c.slugEnvNoVer,
		c.slugEnvVer,
		c.idNoEnvNoVer,
		c.idNoEnvVer,
		c.idEnvNoVer,
		c.idEnvVer,
	} {
		if u != nil {
			out = append(out, u)
		}
	}
	return out
}
