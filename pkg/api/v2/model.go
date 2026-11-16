package api

// Model API types and conversions for storev2 LLM models.

import (
	"encoding/json"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/params"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/horizon/provider/catalog"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

//=============================================================================
// Model Types
//=============================================================================

// Model is the API representation of a storev2 LLM model.
type Model struct {
	DTO
	ProviderID     ulid.ULID               `json:"provider_id"`
	ProviderName   string                  `json:"provider_name"`
	Name           string                  `json:"name"`
	Slug           string                  `json:"slug,omitzero"`
	Description    string                  `json:"description,omitzero"`
	Links          NestedJSON              `json:"links,omitempty"`
	HuggingFaceURL *string                 `json:"hugging_face_url,omitempty"`
	Author         string                  `json:"author,omitzero"`
	Published      time.Time               `json:"published,omitzero"`
	LicenseID      ulid.ULID               `json:"license_id,omitzero"`
	InputModality  modality.Modality       `json:"input_modality,omitzero"`
	OutputModality modality.Modality       `json:"output_modality,omitzero"`
	Architecture   NestedJSON              `json:"architecture,omitempty"`
	Size           string                  `json:"size,omitzero"`
	ContextSize    *int32                  `json:"context_size,omitempty"`
	Parameters     NestedJSON              `json:"parameters,omitempty"`
	Capabilities   catalog.ModelCapability `json:"capabilities,omitempty"`
	Pricing        NestedJSON              `json:"pricing,omitempty"`
	InputCost      *float64                `json:"input_cost,omitempty"`
	OutputCost     *float64                `json:"output_cost,omitempty"`
	TPMLimit       *int32                  `json:"tpm_limit,omitempty"`
	RPMLimit       *int32                  `json:"rpm_limit,omitempty"`
	Limits         NestedJSON              `json:"limits,omitempty"`
	IsModerated    *bool                   `json:"is_moderated,omitempty"`
	EnergyUsage    NestedJSON              `json:"energy_usage,omitempty"`
	APIType        provider.APIType        `json:"api_type,omitzero"`
	Endpoint       string                  `json:"endpoint,omitzero"`
	AuthType       auth.Type               `json:"auth_type,omitzero"`
	Credentials    ulid.ULID               `json:"credentials,omitzero"`
	UsageID        ulid.ULID               `json:"usage_id,omitzero"`
}

// ModelUsage summarizes usage data for a model.
type ModelUsage struct {
	Usage         *Usage          `json:"usage"`
	Tasks         *TaskList       `json:"tasks,omitempty"`
	Experiments   *ExperimentList `json:"experiments,omitempty"`
	AgentCount    uint32          `json:"agent_count"`
	DeployedCount uint32          `json:"deployed_count"`
}

// ModelParameter represents a single model parameter returned by the API.
type ModelParameter struct {
	Tag     string      `json:"tag"`
	Display string      `json:"display"`
	Enabled bool        `json:"enabled"`
	Widget  enum.Widget `json:"widget,omitempty"`
	Min     float64     `json:"min,omitempty"`
	Max     float64     `json:"max,omitempty"`
	Step    float64     `json:"step,omitempty"`
	Options []string    `json:"options,omitempty"`
	Value   any         `json:"value,omitempty"`
}

type ModelParameters []*ModelParameter

// ModelList is the paginated list response for models.
type ModelList struct {
	Page   *paging.Page `json:"page"`
	Models []*Model     `json:"models"`
}

// ModelListQuery binds list query parameters for models.
type ModelListQuery struct {
	paging.PageQuery

	Restricted       *bool                   `json:"restricted,omitzero" form:"restricted" jsonschema:"Filter by restricted status; defaults to false."`                                                      // Return models that have the matching Restricted flag (default is false).
	ProviderID       ulid.ULID               `json:"provider_id,omitzero" form:"provider_id" jsonschema:"Filter by provider ULID."`                                                                           // Return models that are associated with this provider ID.
	Author           string                  `json:"author,omitzero" form:"author" jsonschema:"Filter by exact author name."`                                                                                 // Return models that have this author.
	PublishedAfter   time.Time               `json:"published_after,omitzero" form:"published_after" jsonschema:"Return models published on or after this time."`                                             // Return models published after this time.
	PublishedBefore  time.Time               `json:"published_before,omitzero" form:"published_before" jsonschema:"Return models published on or before this time."`                                          // Return models published before this time.
	InputModality    modality.Modality       `json:"input_modality,omitzero" form:"input_modality" jsonschema:"Filter by exact input modality."`                                                              // Return models with this exact input modality.
	OutputModality   modality.Modality       `json:"output_modality,omitzero" form:"output_modality" jsonschema:"Filter by exact output modality."`                                                           // Return models with this exact output modality.
	ContextSizeAbove int32                   `json:"context_size_above,omitzero" form:"context_size_above" jsonschema:"Filter for models with at least this context size."`                                   // Return models with a context size greater than this value.
	Capabilities     catalog.ModelCapability `json:"capabilities,omitzero" form:"capabilities" jsonschema:"Filter by supported model capabilities."`                                                          // Return models that support these capabilities.
	InputCostLimit   float64                 `json:"input_cost_limit,omitzero" form:"input_cost_limit" jsonschema:"Maximum input cost per million tokens."`                                                   // Return models with an input cost less than this value.
	OutputCostLimit  float64                 `json:"output_cost_limit,omitzero" form:"output_cost_limit" jsonschema:"Maximum output cost per million tokens."`                                                // Return models with an output cost less than this value.
	TPMLimit         int32                   `json:"tpm_limit,omitzero" form:"tpm_limit" jsonschema:"Minimum tokens-per-minute limit."`                                                                       // Return models with a TPM limit greater than this value.
	RPMLimit         int32                   `json:"rpm_limit,omitzero" form:"rpm_limit" jsonschema:"Minimum requests-per-minute limit."`                                                                     // Return models with an RPM limit greater than this value.
	IsModerated      *bool                   `json:"is_moderated,omitzero" form:"is_moderated" jsonschema:"Filter by moderation status."`                                                                     // Return models that have the matching IsModerated flag (default returns all models).
	APIType          provider.APIType        `json:"api_type,omitzero" form:"api_type" jsonschema:"Filter by provider API type."`                                                                             // Return models that have this API type.
	AuthType         auth.Type               `json:"auth_type,omitzero" form:"auth_type" jsonschema:"Filter by authentication type."`                                                                         // Return models that have this authentication type.
	SelectedModelID  ulid.ULID               `json:"selected_model_id,omitzero" form:"selected_model_id,parser=encoding.TextUnmarshaler" jsonschema:"Model ULID currently selected in the model options UI."` // Currently selected model ID.

	// TODO: by license slug (can't do it with this filter interface because we need a join or a subquery)
}

func (q *ModelListQuery) Filter(defaultOrder ...string) *filter.Filter {
	// Order, limit, and offset are handled by the PageQuery.Filter method.
	f := q.PageQuery.Filter(defaultOrder...)

	if q.Restricted == nil || !*q.Restricted {
		// default to false if not set
		f = f.And("restricted", filter.Is, filter.False)
	} else if *q.Restricted {
		f = f.And("restricted", filter.Is, filter.True)
	}

	if !q.ProviderID.IsZero() {
		f = f.And("provider_id", filter.Eq, q.ProviderID)
	}

	if q.Author != "" {
		f = f.And("author", filter.Eq, q.Author)
	}

	if !q.PublishedAfter.IsZero() && !q.PublishedBefore.IsZero() {
		f = f.AndGroup(func(fil *filter.WhereGroup) {
			fil.Where("published", filter.Gte, q.PublishedAfter).Or("published", filter.Lte, q.PublishedBefore)
		})
	} else if !q.PublishedAfter.IsZero() {
		f = f.And("published", filter.Gte, q.PublishedAfter)
	} else if !q.PublishedBefore.IsZero() {
		f = f.And("published", filter.Lte, q.PublishedBefore)
	}

	// TODO: Support (a & b) = c inside AND groups in tidal
	if q.InputModality != 0 {
		f = f.And(fmt.Sprintf("input_modality %s %d", filter.BitAnd, q.InputModality), filter.Eq, q.InputModality)
	}

	if q.OutputModality != 0 {
		f = f.And(fmt.Sprintf("output_modality %s %d", filter.BitAnd, q.OutputModality), filter.Eq, q.OutputModality)
	}

	if q.ContextSizeAbove != 0 {
		f = f.And("context_size", filter.Gte, q.ContextSizeAbove)
	}

	if q.Capabilities != 0 {
		f = f.And(fmt.Sprintf("capabilities %s %d", filter.BitAnd, q.Capabilities), filter.Eq, q.Capabilities)
	}

	if q.InputCostLimit != 0 {
		f = f.And("input_cost", filter.Lte, q.InputCostLimit)
	}

	if q.OutputCostLimit != 0 {
		f = f.And("output_cost", filter.Lte, q.OutputCostLimit)
	}

	if q.TPMLimit != 0 {
		f = f.And("tpm_limit", filter.Gte, q.TPMLimit)
	}

	if q.RPMLimit != 0 {
		f = f.And("rpm_limit", filter.Gte, q.RPMLimit)
	}

	if q.IsModerated != nil {
		if *q.IsModerated {
			f = f.And("is_moderated", filter.Is, filter.True)
		} else {
			f = f.And("is_moderated", filter.Is, filter.False)
		}
	}

	if q.APIType != 0 {
		f = f.And("api_type", filter.Eq, q.APIType)
	}

	if q.AuthType != 0 {
		f = f.And("auth_type", filter.Eq, q.AuthType)
	}

	return f
}

type ModelEnvironmentListQuery struct {
	paging.PageQuery

	ModelID ulid.ULID `json:"model_id,omitzero" form:"model_id,parser=encoding.TextUnmarshaler"`
}

func (q *ModelEnvironmentListQuery) Validate() (err error) {
	if q.ModelID.IsZero() {
		err = validation.Error(err, validation.Missing("model_id"))
	}
	return err
}

type ModelEnvironments struct {
	Environments []*Environment `json:"environments"`
	Releases     []*Release     `json:"releases"`
}

//=============================================================================
// Model Constructors
//=============================================================================

// NewModel converts a store model into an API model.
func NewModel(m *models.Model) *Model {
	if m == nil {
		return nil
	}

	out := &Model{
		DTO:            DTO{ID: m.ID, Created: m.Created.Time(), Modified: m.Modified.Time()},
		ProviderID:     ulidValue(m.ProviderID),
		ProviderName:   stringValue(m.ProviderName),
		Name:           m.Name,
		Slug:           m.Slug,
		Description:    stringValue(m.Description),
		Links:          jsonValue(m.Links),
		HuggingFaceURL: huggingFaceURL(jsonValue(m.Links)),
		Author:         stringValue(m.Author),
		Published:      m.Published.Time(),
		LicenseID:      ulidValue(m.LicenseID),
		InputModality:  modalityValue(m.InputModality),
		OutputModality: modalityValue(m.OutputModality),
		Architecture:   jsonValue(m.Architecture),
		Size:           stringValue(m.Size),
		ContextSize:    int32Ptr(m.ContextSize),
		Parameters:     jsonValue(m.Parameters),
		Capabilities:   capabilityValue(m.Capabilities),
		Pricing:        jsonValue(m.Pricing),
		InputCost:      float64Ptr(m.InputCost),
		OutputCost:     float64Ptr(m.OutputCost),
		TPMLimit:       int32Ptr(m.TPMLimit),
		RPMLimit:       int32Ptr(m.RPMLimit),
		Limits:         jsonValue(m.Limits),
		IsModerated:    boolPtr(m.IsModerated),
		EnergyUsage:    jsonValue(m.EnergyUsage),
		APIType:        m.APIType,
		Endpoint:       stringValue(m.Endpoint),
		AuthType:       m.AuthType,
		Credentials:    ulidValue(m.Credentials),
		UsageID:        ulidValue(m.UsageID),
	}

	return out
}

// huggingFaceURL returns the Hugging Face link from the provider catalog links.
func huggingFaceURL(links NestedJSON) *string {
	if links.IsZero() {
		return nil
	}

	var values catalog.Links
	if err := json.Unmarshal(links, &values); err != nil {
		return nil
	}

	for _, link := range values {
		if link.Tag == "hugging_face" && link.URL != "" {
			return &link.URL
		}
	}
	return nil
}

// NewModelList builds a paginated model list response.
func NewModelList(models []*models.Model, query *paging.PageQuery) *ModelList {
	out := &ModelList{
		Page:   paging.NewPage(query),
		Models: make([]*Model, 0, len(models)),
	}

	for _, m := range models {
		if m == nil {
			continue
		}
		out.Models = append(out.Models, NewModel(m))
	}

	return out
}

func NewModelEnvironments(environments []*models.Environment, releases []*models.Release) *ModelEnvironments {
	out := &ModelEnvironments{
		Environments: make([]*Environment, 0, len(environments)),
		Releases:     make([]*Release, 0, len(releases)),
	}

	for _, e := range environments {
		out.Environments = append(out.Environments, NewEnvironment(e))
	}

	for _, r := range releases {
		out.Releases = append(out.Releases, NewRelease(r))
	}

	return out
}

func NewModelParameter(param catalog.Parameter) (out *ModelParameter) {
	value := params.ParameterValue(param.Tag)
	out = &ModelParameter{
		Tag:     param.Tag,
		Display: param.Display,
		Min:     value.Min,
		Max:     value.Max,
		Options: value.Options,
	}

	switch value.Type {
	case params.String:
		if len(value.Options) > 0 {
			out.Widget = enum.WidgetSelect
		} else {
			out.Widget = enum.WidgetText
		}
	case params.JSON:
		out.Widget = enum.WidgetTextArea
	case params.Bool:
		out.Widget = enum.WidgetCheckbox
	case params.Float:
		out.Widget = enum.WidgetNumber
		out.Step = 0.10
	case params.Int:
		out.Widget = enum.WidgetNumber
		out.Step = 1.0
	default:
		out.Widget = enum.WidgetText
	}

	return out
}

// Return a list of model parameters populated with configured values from the experiment.
func NewModelParameters(model *models.Model, experiment *models.Experiment) (out ModelParameters, err error) {
	if model == nil || experiment == nil {
		return out, nil
	}

	var values catalog.Parameters
	if values, err = model.DecodeParameters(); err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return out, nil
	}

	configured := make(map[string]any)
	experimentParams := jsonValue(experiment.Parameters)
	if !experimentParams.IsZero() {
		if err = json.Unmarshal(experimentParams, &configured); err != nil {
			return nil, err
		}
	}

	for _, param := range values {
		// TODO: Returning only a few parameters for now since there are quite a few
		// and it makes the UI very busy.
		if param.Category == "parameter" && (param.Tag == params.Temperature || param.Tag == params.MaxTokens || param.Tag == params.TopP || param.Tag == params.MaxToolTurns) {
			mp := NewModelParameter(param)
			if value, ok := configured[param.Tag]; ok {
				mp.Value = value
				mp.Enabled = true
			}
			out = append(out, mp)
		}
	}
	return out, nil
}
