package horizon

import (
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/region"
	"go.rtnl.ai/x/semver"
)

//============================================================================
// Detailed Agent Definition
//============================================================================

// A collection of [Agent]s.
type Agents []Agent

// A logical grouping of tasks within execution environments.
type Agent struct {
	ID           ulid.ULID    `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`                            // The database-specific ID of the agent
	Slug         string       `json:"slug" yaml:"slug" msg:"slug"`                                                    // The slug of the agent for the URL component
	Name         string       `json:"name" yaml:"name" msg:"name"`                                                    // The name of the agent
	Description  string       `json:"description,omitempty" yaml:"description,omitempty" msg:"description,omitempty"` // The description of the agent
	Environments Environments `json:"environments" yaml:"environments" msg:"environments"`                            // The environments of the agent
}

// A collection of [Environment]s.
type Environments []Environment

// A logical grouping of tasks for a specific execution environment.
type Environment struct {
	ID      ulid.ULID      `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`            // the ID of the environment
	Slug    string         `json:"slug,omitempty" yaml:"slug,omitempty" msg:"slug,omitempty"`      // the slug of the environment
	Name    string         `json:"name" yaml:"name" msg:"name"`                                    // production, staging, development, etc.
	Version semver.Version `json:"version" yaml:"version" msg:"version"`                           // the current, global version of the environment
	Region  region.Info    `json:"region,omitzero" yaml:"region,omitempty" msg:"region,omitempty"` // the region of the environment (only regionID and cluster need be specified)
	Tasks   []Release      `json:"tasks" yaml:"tasks" msg:"tasks"`                                 // the tasks available in the environment and their versions
}

// Release describes a deployable [Task] release.
type Release struct {
	ID      ulid.ULID      `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"` // the ID of the Release
	Slug    string         `json:"slug" yaml:"slug" msg:"slug"`                         // the slug of the Release
	Version semver.Version `json:"version" yaml:"version" msg:"version"`                // the specified version of the task
}
