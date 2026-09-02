package releases

import (
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/x/semver"
)

// Converts a Release and its loaded associations into Horizon objects.
type Projector struct {
	release *models.Release
}

// Prepares a Release for Horizon projection.
func NewProjector(release *models.Release) (*Projector, error) {
	if release == nil {
		return nil, ErrReleaseNil
	}
	if release.Task == nil {
		return nil, ErrTaskNil
	}
	if release.Task.Agent == nil {
		return nil, ErrAgentNil
	}
	if release.Environment == nil {
		return nil, ErrEnvironmentNil
	}

	return &Projector{release: release}, nil
}

// Reconstructs the immutable Horizon task snapshot stored on the Release.
func (p *Projector) Task() (task *horizon.Task, err error) {
	if err = p.release.Horizon.UnmarshalTo(&task); err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrHorizonSnapshot
	}

	// Override the snapshot version with the Release's version. Take other
	// fields as needed.
	task.Version = p.release.Version
	if task.Slug == "" {
		task.Slug = p.release.Task.Slug
	}
	if task.Name == "" {
		task.Name = p.release.Task.Name
	}
	if task.Description == "" {
		task.Description = p.release.Task.Description.String
	}
	return task, nil
}

// Builds the Horizon Agent and environment-scoped Release representation.
func (p *Projector) Agent() (*horizon.Agent, error) {
	task, err := p.Task()
	if err != nil {
		return nil, err
	}

	agent := p.release.Task.Agent
	release := p.release
	environment := horizon.Environment{
		ID:   release.Environment.ID,
		Slug: release.Environment.Slug,
		Name: release.Environment.Name,
		Tasks: []horizon.Release{
			{
				ID:      release.ID,
				Slug:    task.Slug,
				Version: release.Version,
			},
		},
	}

	if release.Environment.Version.Valid && release.Environment.Version.String != "" {
		version, err := semver.Parse(release.Environment.Version.String)
		if err != nil {
			return nil, ErrEnvironmentVersion
		}
		environment.Version = version
	}

	return &horizon.Agent{
		ID:           agent.ID,
		Slug:         agent.Slug,
		Name:         agent.Name,
		Description:  agent.Description.String,
		Environments: horizon.Environments{environment},
	}, nil
}
