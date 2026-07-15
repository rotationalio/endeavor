package api

import (
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/x/slugify"
)

type Experiment struct {
	DTO
	Name           string                `json:"name"`
	Slug           string                `json:"slug"`
	Description    string                `json:"description"`
	Status         enum.ExperimentStatus `json:"status"`
	InputType      string                `json:"input_type"`
	InputModality  modality.Modality     `json:"input_modality"`
	OutputType     string                `json:"output_type"`
	InputSchema    *Schema               `json:"input_schema,omitzero,omitempty"`
	OutputModality modality.Modality     `json:"output_modality"`
	OutputSchema   *Schema               `json:"output_schema,omitzero,omitempty"`
	Renderer       render.Type           `json:"renderer"`
	Prompts        NestedJSON            `json:"prompts"`
	Parameters     NestedJSON            `json:"parameters"`
	Usage          *Usage                `json:"usage,omitempty"`
}

type ExperimentList struct {
	Page        *paging.Page  `json:"page"`
	Experiments []*Experiment `json:"experiments"`
}

type ExperimentListQuery struct {
	paging.PageQuery
}

func NewExperiment(e *models.Experiment) *Experiment {
	if e == nil {
		return nil
	}

	out := &Experiment{
		DTO:            DTO{ID: e.ID, Created: e.Created.Time(), Modified: e.Modified.Time()},
		Name:           e.Name,
		Slug:           e.Slug,
		Description:    stringValue(e.Description),
		Status:         e.Status,
		InputType:      e.InputType,
		InputModality:  e.InputModality,
		OutputType:     e.OutputType,
		OutputModality: e.OutputModality,
		Renderer:       e.Renderer,
		Prompts:        jsonValue(e.Prompts),
		Parameters:     jsonValue(e.Parameters),
		Usage:          NewUsage(e.Usage),
	}

	// TODO: handle m2m associations
	// TODO: handle nested objects such as schemas

	return out
}

func NewExperimentList(experiments []*models.Experiment, query *paging.PageQuery) *ExperimentList {
	out := &ExperimentList{
		Page:        paging.NewPage(query),
		Experiments: make([]*Experiment, 0, len(experiments)),
	}
	for _, e := range experiments {
		if e == nil {
			continue
		}
		out.Experiments = append(out.Experiments, NewExperiment(e))
	}
	return out
}

func (e *Experiment) URL(deleted bool) string {
	switch {
	case deleted && !e.ID.IsZero():
		return "/v2/experiments/" + e.ID.String()
	case e.Slug != "":
		return "/v2/experiments/" + e.Slug
	case !e.ID.IsZero():
		return "/v2/experiments/" + e.ID.String()
	default:
		return "#undef"
	}
}

func (e *Experiment) Model() (out *models.Experiment, err error) {
	if e == nil {
		return nil, nil
	}

	e.Normalize()

	out = &models.Experiment{
		Name:           e.Name,
		Slug:           e.Slug,
		Description:    nullString(e.Description),
		Status:         e.Status,
		InputType:      e.InputType,
		InputModality:  e.InputModality,
		OutputType:     e.OutputType,
		OutputModality: e.OutputModality,
		Renderer:       e.Renderer,
		Prompts:        nullJSON(e.Prompts),
		Parameters:     nullJSON(e.Parameters),
	}

	// TODO: handle nested objects such as schemas
	// TODO: handle m2m associations
	return out, nil
}

func (e *Experiment) Validate(method string) (err error) {
	e.Normalize()
	err = e.DTO.Validate(method)

	// Name is required
	if e.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	if e.Slug != "" {
		if verr := slugify.Validate(e.Slug); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", verr.Error()))
		}
	}

	// The only status that can be set is "ready" - indicating that the experiment is
	// ready to be run. All other statuses are read-only.
	if e.Status != enum.ExperimentStatusUnknown && e.Status != enum.ExperimentStatusReady {
		err = errors.ValidationError(err, errors.IncorrectField("status", "users may only set the status to 'ready'"))
	}

	if method == http.MethodPost {
		// Required fields on create
		// TODO: these should be validated on update if the experiment is in a draft state.
		if e.InputType == "" {
			err = errors.ValidationError(err, errors.MissingField("input_type"))
		}
		if e.InputModality.IsZero() {
			err = errors.ValidationError(err, errors.MissingField("input_modality"))
		}
		if e.OutputType == "" {
			err = errors.ValidationError(err, errors.MissingField("output_type"))
		}
		if e.OutputModality.IsZero() {
			err = errors.ValidationError(err, errors.MissingField("output_modality"))
		}
		if e.Renderer == render.Unknown {
			err = errors.ValidationError(err, errors.MissingField("renderer"))
		}
	}

	// Usage should be a read-only field.
	if e.Usage != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("usage"))
	}

	return err
}

func (e *Experiment) Normalize() {
	if e == nil {
		return
	}

	e.Name = strings.TrimSpace(e.Name)
	e.Slug = strings.TrimSpace(e.Slug)
	e.Description = strings.TrimSpace(e.Description)
}
