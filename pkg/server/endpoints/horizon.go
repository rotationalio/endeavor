package endpoints

import (
	"fmt"
	"net/url"
	"strings"
	"sync"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

var (
	defaultHorizonEnvMu sync.RWMutex
	defaultHorizonEnv   = "production"
)

// SetDefaultHorizonEnv sets the environment treated as default for Horizon routes.
// The default environment omits the env segment from canonical URLs and includes both
// env-less and env-prefixed variants in [Endpoint.List].
func SetDefaultHorizonEnv(env string) {
	defaultHorizonEnvMu.Lock()
	defer defaultHorizonEnvMu.Unlock()

	defaultHorizonEnv = strings.TrimSpace(env)
}

// DefaultHorizonEnv returns the environment currently treated as default for Horizon
// routes.
func DefaultHorizonEnv() string {
	defaultHorizonEnvMu.RLock()
	defer defaultHorizonEnvMu.RUnlock()

	return defaultHorizonEnv
}

func isDefaultHorizonEnv(name string) bool {
	return name != "" && name == DefaultHorizonEnv()
}

// HorizonRoute holds the parts of a Horizon task URL path: optional environment, agent,
// task, and optional version. Agent and task segments populate Slug or ID depending on
// whether the segment is a ULID.
type HorizonRoute struct {
	Environment string
	AgentSlug   string
	AgentID     ulid.ULID
	TaskSlug    string
	TaskID      ulid.ULID
	Version     *semver.Version
}

// Agent returns the agent as a [PathComponent].
func (r HorizonRoute) Agent() PathComponent {
	return pathComponentFromSegment(r.AgentSlug, r.AgentID)
}

// Task returns the task as a [PathComponent].
func (r HorizonRoute) Task() PathComponent {
	return pathComponentFromSegment(r.TaskSlug, r.TaskID)
}

// EnvironmentConfig returns an [Environment] for [NewHorizon], or nil when the path
// had no environment segment.
func (r HorizonRoute) EnvironmentConfig() *Environment {
	if r.Environment == "" {
		return nil
	}
	isDefault := isDefaultHorizonEnv(r.Environment)
	return &Environment{Name: r.Environment, Default: isDefault}
}

// URL returns the canonical Horizon API URL for this route, or the empty string
// if the endpoint cannot be constructed (for example when the base URL is unset).
func (r HorizonRoute) URL() string {
	ep, err := NewHorizon(r)
	if err != nil {
		return ""
	}
	return ep.String()
}

// NewHorizon builds an [Endpoint] from a [HorizonRoute] for Horizon task routes
// (POST /api/:agent/:task and POST /api/:environment/:agent/:task). Default-environment
// detection uses the name configured by [SetDefaultHorizonEnv].
func NewHorizon(r HorizonRoute) (*Endpoint, error) {
	var env *Environment
	if r.Environment != "" {
		env = &Environment{Name: r.Environment}
		env.Default = isDefaultHorizonEnv(r.Environment)
	}
	return New(
		env,
		r.Version,
		PathComponent{Slug: r.AgentSlug, ID: r.AgentID},
		PathComponent{Slug: r.TaskSlug, ID: r.TaskID},
	)
}

// ParseHorizonURL parses raw into a [HorizonRoute]. raw may be a full URL, an absolute
// path, or a path relative to the configured [BaseURL] prefix. When [BaseURL] is set,
// its path prefix is stripped before interpreting segments.
//
// Supported shapes (after the base path prefix):
//
//   - /:agent/:task
//   - /:agent/:task/:version
//   - /:environment/:agent/:task
//   - /:environment/:agent/:task/:version
//
// When exactly three segments remain before the optional version and the first is not a
// ULID, that segment is treated as the environment name.
//
// Each agent and task segment is stored as a slug unless it parses as a ULID, in which
// case the ID field is set instead.
func ParseHorizonURL(raw string) (*HorizonRoute, error) {
	segments, err := horizonPathSegments(raw)
	if err != nil {
		return nil, err
	}

	var version *semver.Version
	if len(segments) > 2 {
		if v, verr := semver.Parse(segments[len(segments)-1]); verr == nil {
			version = &v
			segments = segments[:len(segments)-1]
		}
	}

	if len(segments) < 2 {
		return nil, fmt.Errorf("endpoints: %w: expected agent and task segments", ErrInvalidHorizonPath)
	}

	var env string
	if len(segments) == 3 {
		if _, err := ulid.Parse(segments[0]); err != nil {
			env = segments[0]
			segments = segments[1:]
		}
	}

	if len(segments) != 2 {
		return nil, fmt.Errorf("endpoints: %w: unexpected segment count", ErrInvalidHorizonPath)
	}

	agent := pathComponentFromString(segments[0])
	task := pathComponentFromString(segments[1])

	return &HorizonRoute{
		Environment: env,
		AgentSlug:   agent.Slug,
		AgentID:     agent.ID,
		TaskSlug:    task.Slug,
		TaskID:      task.ID,
		Version:     version,
	}, nil
}

func horizonPathSegments(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("endpoints: %w: empty input", ErrInvalidHorizonPath)
	}

	path := raw
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("endpoints: parse url: %w", err)
		}
		path = u.Path
	}

	path = strings.Trim(path, "/")
	if path == "" {
		return nil, fmt.Errorf("endpoints: %w: empty path", ErrInvalidHorizonPath)
	}

	if base, err := BaseURL(); err == nil && base.Path != "" {
		prefix := strings.Trim(base.Path, "/")
		if prefix != "" {
			if path == prefix {
				return nil, fmt.Errorf("endpoints: %w: missing task segments", ErrInvalidHorizonPath)
			}
			path = strings.TrimPrefix(path, prefix+"/")
		}
	}

	segments := strings.Split(path, "/")
	if len(segments) < 2 {
		return nil, fmt.Errorf("endpoints: %w: path too short", ErrInvalidHorizonPath)
	}
	return segments, nil
}

func pathComponentFromString(seg string) PathComponent {
	if id, err := ulid.Parse(seg); err == nil {
		return PathComponent{ID: id}
	}
	return PathComponent{Slug: seg}
}

func pathComponentFromSegment(slug string, id ulid.ULID) PathComponent {
	if !id.IsZero() {
		return PathComponent{Slug: slug, ID: id}
	}
	return PathComponent{Slug: slug}
}
