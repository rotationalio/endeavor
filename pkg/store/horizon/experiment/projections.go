package experiment

import (
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/x/semver"
)

// Converts an Experiment and its loaded associations into Horizon objects.
type Projector struct {
	experiment *models.Experiment
}

// Prepares an Experiment for Horizon projection.
func NewProjector(experiment *models.Experiment) (*Projector, error) {
	if experiment == nil {
		return nil, ErrExperimentNil
	}
	if experiment.Task == nil {
		return nil, ErrTaskNil
	}
	if experiment.Task.Agent == nil {
		return nil, ErrAgentNil
	}

	return &Projector{experiment: experiment}, nil
}

// Converts the fully hydrated Experiment into a runtime-ready Horizon task.
func (p *Projector) Task() (*horizon.Task, error) {
	return p.experiment.Horizon()
}

// Builds the Horizon Agent that owns the Experiment task.
func (p *Projector) Agent() (*horizon.Agent, error) {
	if p.experiment.Task == nil || p.experiment.Task.Agent == nil {
		return nil, ErrAgentNil
	}

	task, err := p.Task()
	if err != nil {
		return nil, err
	}

	agent := p.experiment.Task.Agent
	environment := endpoints.DefaultHorizonEnv()
	version := semver.MustParse("0.0.0")
	return &horizon.Agent{
		ID:          agent.ID,
		Slug:        agent.Slug,
		Name:        agent.Name,
		Description: agent.Description.String,
		Environments: horizon.Environments{
			{
				Slug:    environment,
				Name:    environment,
				Version: version,
				Tasks: []horizon.Release{
					{
						ID:      p.experiment.ID,
						Slug:    task.Slug,
						Version: version,
					},
				},
			},
		},
	}, nil
}
