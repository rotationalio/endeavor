package backup

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	v1models "go.rtnl.ai/endeavor/pkg/backup/archivev1"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/slugify"
	v2models "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// V1ArchiveData holds typed v1 rows decoded from a backup archive.
type V1ArchiveData struct {
	Users              []*v1models.User
	LLMs               []*v1models.LLM
	Agents             []*v1models.Agent
	Tasks              []*v1models.Task
	Metrics            []*v1models.Metric
	TestCases          []*v1models.TestCase
	BAOs               []*v1models.BAO
	Experiments        []*v1models.Experiment
	ExperimentRuns     []*v1models.Run
	Generations        []*v1models.Generation
	ExperimentRunTasks []*v1models.RunTask
	Reviews            []*v1models.Review
	Feedback           []*v1models.Feedback
	Integrations       []*v1models.Integration
	MCPPrompts         []*v1models.MCPPrompt
	MCPResources       []*v1models.MCPResource
	MCPTools           []*v1models.MCPTool
	Comments           []*v1models.Comment
	Media              []*v1models.Media
	Notifications      []*v1models.Notification
	CofferSecrets      []*v1models.CofferSecret
	CofferKeys         []*v1models.CofferKey
}

// V2TranslatedData is the translated v2 data bundle ready for insertion.
type V2TranslatedData struct {
	Agents                []*v2models.Agent
	BAOs                  []*v2models.BAO
	CofferKeys            []*v2models.CofferKey
	CofferSecrets         []*v2models.CofferSecret
	Comments              []*v2models.Comment
	Categories            []*v2models.Category
	ExperimentPrompts     []*v2models.ExperimentPrompt
	ExperimentResources   []*v2models.ExperimentResource
	Experiments           []*v2models.Experiment
	ExperimentTestCases   []*v2models.ExperimentTestCase
	ExperimentTools       []*v2models.ExperimentTool
	GenerationMedia       []*v2models.GenerationMedia
	Generations           []*v2models.Generation
	Integrations          []*v2models.Integration
	Licenses              []*v2models.License
	MCPResources          []*v2models.MCPResource
	MCPTools              []*v2models.MCPTool
	MCPPrompts            []*v2models.MCPPrompt
	Media                 []*v2models.Media
	Metrics               []*v2models.Metric
	Models                []*v2models.Model
	Notifications         []*v2models.Notification
	Credentials           []*credentials.Credentials
	ProviderCredentials   []*v2models.ProviderCredential
	Providers             []*v2models.Provider
	IntegrationCategories []*v2models.IntegrationCategory
	Reviews               []*v2models.Review
	Schemas               []*v2models.Schema
	Scores                []*v2models.Score
	TaskTestCases         []*v2models.TaskTestCase
	Tasks                 []*v2models.Task
	TestCases             []*v2models.TestCase
	TestCaseVersions      []*v2models.TestCaseVersion
	Usages                []*v2models.Usage
	Users                 []*v2models.User
}

// TranslatorV1V2 translates v1 store rows into v2 store rows.
type TranslatorV1V2 struct {
	agentBAO                 map[ulid.ULID]ulid.ULID
	taskBAO                  map[ulid.ULID]ulid.ULID
	metricID                 map[ulid.ULID]map[string]int
	provider                 map[types.ProviderType]ulid.ULID
	agentsByID               map[ulid.ULID]struct{}
	taskIDs                  map[ulid.ULID]struct{}
	usersByID                map[ulid.ULID]struct{}
	metricsByID              map[ulid.ULID]struct{}
	reviewsByID              map[ulid.ULID]struct{}
	integrationsByID         map[ulid.ULID]struct{}
	mcpPromptsByID           map[ulid.ULID]struct{}
	mcpResourcesByID         map[ulid.ULID]struct{}
	mcpToolsByID             map[ulid.ULID]struct{}
	mediaByID                map[ulid.ULID]struct{}
	llmToModel               map[ulid.ULID]ulid.ULID
	licenseBySlug            map[string]ulid.ULID
	runToExperiment          map[ulid.ULID]ulid.ULID
	testCaseToVersion        map[ulid.ULID]ulid.ULID
	usageByExperiment        map[ulid.ULID]ulid.ULID
	usageByTask              map[ulid.ULID]ulid.ULID
	experimentsByID          map[ulid.ULID]*v2models.Experiment
	tasksByID                map[ulid.ULID]*v2models.Task
	generationsByID          map[ulid.ULID]*v2models.Generation
	experimentTestCasesByKey map[string]*v2models.ExperimentTestCase
	schemaByDigest           map[string]ulid.ULID
	runRowsByID              map[ulid.ULID]*v1models.Run
	usageRowsByExperiment    map[ulid.ULID]*v2models.Usage
	usageRowsByTask          map[ulid.ULID]*v2models.Usage
	categoryBySlug           map[string]*v2models.Category
	usages                   []*v2models.Usage
	schemas                  []*v2models.Schema
	experimentTestCases      []*v2models.ExperimentTestCase
	categories               []*v2models.Category
	integrationCategories    []*v2models.IntegrationCategory
	taskTypesByID            map[ulid.ULID]taskTypes
}

type taskTypes struct {
	inputType  media.Type
	outputType media.Type
}

var missingLLMSentinelModel = v2models.Model{
	BaseModel: tidal.BaseModel{
		ID:       ulid.Make(),
		Created:  fields.Time(time.Unix(0, 0).UTC()),
		Modified: fields.Time(time.Unix(0, 0).UTC()),
	},
	Name:           "Migrated missing v1 model sentinel",
	Slug:           "migrated-v1-missing-model-sentinel",
	Description:    toNullString("Synthesized during v1 to v2 migration for orphaned experiments.llm_id references."),
	InputModality:  modality.Text.NullModality(),
	OutputModality: modality.Text.NullModality(),
	APIType:        types.APITypeUnknown,
	AuthType:       auth.TypeUnknown,
}

// NewTranslatorV1V2 constructs a reusable translator with mapping context.
func NewTranslatorV1V2() *TranslatorV1V2 {
	t := &TranslatorV1V2{}
	t.resetState()
	return t
}

// Translate translates all decoded v1 rows to v2 rows.
func (t *TranslatorV1V2) Translate(src *V1ArchiveData) (out *V2TranslatedData, err error) {
	t.resetState()

	out = &V2TranslatedData{}
	for _, row := range src.Agents {
		t.agentsByID[row.ID] = struct{}{}
	}
	for _, row := range src.Tasks {
		if _, ok := t.agentsByID[row.AgentID]; ok {
			t.taskIDs[row.ID] = struct{}{}
		}
	}

	// Generate records that don't exist in v1

	if out.Providers, out.ProviderCredentials, out.Credentials, err = t.GenerateDefaultProviders(); err != nil {
		return nil, err
	}

	// Straightforward mappings

	if out.BAOs, err = t.TranslateBAOs(src.BAOs); err != nil {
		return nil, err
	}
	if out.Users, err = t.TranslateUsers(src.Users); err != nil {
		return nil, err
	}
	if out.Agents, err = t.TranslateAgents(src.Agents); err != nil {
		return nil, err
	}
	if out.Tasks, err = t.TranslateTasks(src.Tasks); err != nil {
		return nil, err
	}
	if out.Metrics, err = t.TranslateMetrics(src.Metrics); err != nil {
		return nil, err
	}
	if out.Integrations, err = t.TranslateIntegrations(src.Integrations); err != nil {
		return nil, err
	}
	out.Categories = append(out.Categories, t.categories...)
	out.IntegrationCategories = append(out.IntegrationCategories, t.integrationCategories...)
	if out.MCPPrompts, err = t.TranslateMCPPrompts(src.MCPPrompts); err != nil {
		return nil, err
	}
	if out.MCPResources, err = t.TranslateMCPResources(src.MCPResources); err != nil {
		return nil, err
	}
	if out.MCPTools, err = t.TranslateMCPTools(src.MCPTools); err != nil {
		return nil, err
	}
	if out.Comments, err = t.TranslateComments(src.Comments); err != nil {
		return nil, err
	}
	if out.Media, err = t.TranslateMedia(src.Media); err != nil {
		return nil, err
	}
	if out.Notifications, err = t.TranslateNotifications(src.Notifications); err != nil {
		return nil, err
	}
	if out.CofferSecrets, err = t.TranslateCofferSecrets(src.CofferSecrets); err != nil {
		return nil, err
	}
	if out.CofferKeys, err = t.TranslateCofferKeys(src.CofferKeys); err != nil {
		return nil, err
	}

	// More complex mappings

	if out.Models, out.Licenses, err = t.TranslateLLMs(src.LLMs); err != nil {
		return nil, err
	}
	if out.Experiments, out.ExperimentPrompts, out.ExperimentResources, out.ExperimentTestCases, out.ExperimentTools, err = t.TranslateExperiments(&out.Models, src.Experiments); err != nil {
		return nil, err
	}
	if out.Generations, out.GenerationMedia, err = t.TranslateGenerations(src.Generations); err != nil {
		return nil, err
	}
	if out.TestCases, out.TestCaseVersions, out.TaskTestCases, err = t.TranslateTestCases(src.TestCases); err != nil {
		return nil, err
	}
	if out.Reviews, err = t.TranslateReviews(src.Reviews); err != nil {
		return nil, err
	}
	if err = t.TranslateExperimentRuns(src.ExperimentRuns); err != nil {
		return nil, err
	}
	if err = t.TranslateExperimentRunTasks(src.ExperimentRunTasks); err != nil {
		return nil, err
	}
	if out.Scores, err = t.TranslateFeedbackToScores(src.Feedback); err != nil {
		return nil, err
	}

	// Mappings done while mapping other rows

	out.ExperimentTestCases = append(out.ExperimentTestCases, t.experimentTestCases...)
	out.Schemas = append(out.Schemas, t.schemas...)
	out.Usages = append(out.Usages, t.usages...)

	// Final processing

	t.applyUsageIDs(out.Tasks, out.Experiments)

	return out, nil
}

// GenerateDefaultProviders synthesizes default v2 providers/credentials for OpenRouter
// when an OpenRouter API key is available from the environment.
func (t *TranslatorV1V2) GenerateDefaultProviders() ([]*v2models.Provider, []*v2models.ProviderCredential, []*credentials.Credentials, error) {
	key := openRouterAPIKey()
	if key == "" {
		return nil, nil, nil, nil
	}

	defaults := api.DefaultProviderOptions(types.ProviderTypeOpenRouter)
	if defaults == nil {
		return nil, nil, nil, fmt.Errorf("%w: default openrouter provider missing", ErrTranslationNotImplemented)
	}
	provider := defaults.Model()
	provider.IsDefault = true
	provider.Prepare(tidal.Create)
	t.provider[types.ProviderTypeOpenRouter] = provider.ID

	creds := credentials.APIKey(strings.TrimSpace(key))
	providerCred := &v2models.ProviderCredential{
		ProviderID: provider.ID,
		// Set SecretID when credentials are materialized into coffer during restore.
		Name:      "Default",
		AuthType:  auth.TypeAPIKey,
		IsDefault: true,
		Created:   provider.Created,
		Modified:  provider.Modified,
		Status:    types.StatusInitializing,
	}

	return []*v2models.Provider{provider}, []*v2models.ProviderCredential{providerCred}, []*credentials.Credentials{creds}, nil
}

// openRouterAPIKey returns the configured OpenRouter API key.
func openRouterAPIKey() string {
	return strings.TrimSpace(os.Getenv("ENDEAVOR_OPENROUTER_API_KEY"))
}

// TranslateUsers maps v1 users directly to v2 users.
func (t *TranslatorV1V2) TranslateUsers(rows []*v1models.User) ([]*v2models.User, error) {
	out := make([]*v2models.User, 0, len(rows))
	for _, row := range rows {
		t.usersByID[row.ID] = struct{}{}
		out = append(out, &v2models.User{
			BaseModel: v2Base(row.BaseModel),
			Name:      row.Name,
			Email:     row.Email,
			Avatar:    row.Avatar,
			Cached:    nullTimeToTimestamp(row.Cached),
		})
	}
	return out, nil
}

// TranslateAgents maps v1 agents directly to v2 agents.
func (t *TranslatorV1V2) TranslateAgents(rows []*v1models.Agent) ([]*v2models.Agent, error) {
	out := make([]*v2models.Agent, 0, len(rows))
	for _, row := range rows {
		t.agentsByID[row.ID] = struct{}{}
		baoID := row.BAOID
		if mapped, ok := t.agentBAO[row.ID]; ok {
			baoID = ulid.NullULID{ULID: mapped, Valid: true}
		}

		out = append(out, &v2models.Agent{
			BaseModel:   v2Base(row.BaseModel),
			Name:        row.Name,
			Slug:        row.Slug,
			Description: toNullString(row.Description),
			BAOID:       baoID,
			UsageID:     ulid.NullULID{}, // mapped later
		})
	}
	return out, nil
}

// TranslateTasks maps v1 tasks directly to v2 tasks.
//
// Rows whose agent owner is missing are skipped to avoid broken task->agent FKs.
func (t *TranslatorV1V2) TranslateTasks(rows []*v1models.Task) ([]*v2models.Task, error) {
	out := make([]*v2models.Task, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.agentsByID[row.AgentID]; !ok {
			continue
		}
		baoID := ulid.NullULID{}
		if mapped, ok := t.taskBAO[row.ID]; ok {
			baoID = ulid.NullULID{ULID: mapped, Valid: true}
		}

		task := &v2models.Task{
			BaseModel:   v2Base(row.BaseModel),
			AgentID:     row.AgentID,
			BAOID:       baoID,
			UsageID:     ulid.NullULID{}, // mapped later
			Name:        row.Name,
			Slug:        row.Slug,
			Description: toNullString(row.Description),
			Status:      row.State,
		}
		out = append(out, task)
		t.tasksByID[task.ID] = task
		t.taskTypesByID[task.ID] = taskTypes{
			inputType:  normalizeMIME(string(row.InputType), defaultTextMIME),
			outputType: normalizeMIME(string(row.OutputType), defaultTextMIME),
		}
	}
	return out, nil
}

// TranslateMetrics maps v1 metrics to v2 metrics with deterministic task-local slugs.
//
// Metrics with missing task parents are skipped.
func (t *TranslatorV1V2) TranslateMetrics(rows []*v1models.Metric) ([]*v2models.Metric, error) {
	out := make([]*v2models.Metric, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.tasksByID[row.TaskID]; !ok {
			continue
		}
		metricSlug := strings.TrimSpace(row.Name)
		if row.Name != "" {
			metricSlug = slugify.Slugify(row.Name)
		}
		if metricSlug == "" {
			metricSlug = "metric"
		}
		metricSlug = t.uniqueMetricSlug(row.TaskID, metricSlug)

		var options v2models.Options
		if len(row.Options) > 0 {
			options = make(v2models.Options, 0, len(row.Options))
			for _, opt := range row.Options {
				options = append(options, v2models.Option{
					Label: opt.Label,
					Value: opt.Value,
					Icon:  opt.Icon,
				})
			}
		}

		metric := &v2models.Metric{
			BaseModel:   v2Base(row.BaseModel),
			TaskID:      row.TaskID,
			Name:        row.Name,
			Slug:        metricSlug,
			Description: toNullString(row.Description),
			Scoring:     row.Type,
			Widget:      row.Widget,
			Options:     options,
			MaxScore:    row.MaxScore,
			MinScore:    row.MinScore,
			Step:        row.Step,
		}
		out = append(out, metric)
		t.metricsByID[metric.ID] = struct{}{}
	}
	return out, nil
}

// TranslateBAOs maps v1 BAOs to v2 BAOs and builds owner->bao lookup maps.
//
// v2 enforces exactly one owner per BAO (agent xor task xor workflow). When a v1 row
// has both agent_id and task_id, this translator emits two v2 BAOs so each owner keeps
// a dedicated BAO reference; agent bao gets the original row id, task bao gets a new id.
// Rows with no valid owner after parent checks are skipped.
func (t *TranslatorV1V2) TranslateBAOs(rows []*v1models.BAO) ([]*v2models.BAO, error) {
	out := make([]*v2models.BAO, 0, len(rows))
	for _, row := range rows {
		agentID := row.AgentID
		taskID := row.TaskID
		if agentID.Valid {
			if _, ok := t.agentsByID[agentID.ULID]; !ok {
				agentID = ulid.NullULID{}
			}
		}
		if taskID.Valid {
			if _, ok := t.taskIDs[taskID.ULID]; !ok {
				taskID = ulid.NullULID{}
			}
		}
		if !agentID.Valid && !taskID.Valid {
			continue
		}

		makeBAO := func(id ulid.ULID, agentID, taskID ulid.NullULID) *v2models.BAO {
			base := v2Base(row.BaseModel)
			base.ID = id
			return &v2models.BAO{
				BaseModel:  base,
				AgentID:    agentID,
				TaskID:     taskID,
				WorkflowID: ulid.NullULID{},
				Objectives: row.Objectives,
				KPIs:       toNullJSONB(row.KPIs),
				EndUsers: fields.NullStringArray{
					StringArray: append(fields.StringArray(nil), row.EndUsers...),
					Valid:       len(row.EndUsers) > 0,
				},
				Sponsor: toNullJSONB(row.Sponsor),
			}
		}

		if agentID.Valid && taskID.Valid {
			agentBAOID := row.ID
			taskBAOID := ulid.Make()

			t.agentBAO[agentID.ULID] = agentBAOID
			t.taskBAO[taskID.ULID] = taskBAOID

			out = append(out, makeBAO(agentBAOID, agentID, ulid.NullULID{}))
			out = append(out, makeBAO(taskBAOID, ulid.NullULID{}, taskID))
			continue
		}

		if agentID.Valid {
			t.agentBAO[agentID.ULID] = row.ID
		}
		if taskID.Valid {
			t.taskBAO[taskID.ULID] = row.ID
		}

		out = append(out, makeBAO(row.ID, agentID, taskID))
	}
	return out, nil
}

// TranslateReviews maps v1 reviews directly to v2 reviews.
func (t *TranslatorV1V2) TranslateReviews(rows []*v1models.Review) ([]*v2models.Review, error) {
	out := make([]*v2models.Review, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.experimentsByID[row.ExperimentID]; !ok {
			continue
		}
		if _, ok := t.usersByID[row.UserID]; !ok {
			continue
		}
		review := &v2models.Review{
			BaseModel:    v2Base(row.BaseModel),
			ExperimentID: row.ExperimentID,
			UserID:       row.UserID,
			Status:       row.Status,
		}
		out = append(out, review)
		t.reviewsByID[review.ID] = struct{}{}
	}
	return out, nil
}

// TranslateIntegrations maps v1 integrations directly to v2 integrations.
func (t *TranslatorV1V2) TranslateIntegrations(rows []*v1models.Integration) ([]*v2models.Integration, error) {
	out := make([]*v2models.Integration, 0, len(rows))
	for _, row := range rows {
		t.integrationsByID[row.ID] = struct{}{}
		t.translateIntegrationCategory(row)
		out = append(out, &v2models.Integration{
			BaseModel:       v2Base(row.BaseModel),
			Meta:            toNullJSONB(row.Meta),
			Name:            row.Name,
			Endpoint:        toNullString(row.Endpoint),
			AuthType:        auth.TypeUnknown,
			Credentials:     ulid.NullULID{}, // unused for now
			ProtocolVersion: toNullString(row.ProtocolVersion),
			Capabilities:    mapCapabilities(row.Capabilities),
			ServerInfo:      toNullJSONB(row.ServerInfo),
			Instructions:    row.Instructions,
			Status:          row.Status,
			LastRefresh:     nullTimeToTimestamp(row.LastRefresh),
			UsageID:         ulid.NullULID{}, // unused for now
		})
	}
	return out, nil
}

// translateIntegrationCategory maps the legacy single category string into
// the current category and integration-category association models.
func (t *TranslatorV1V2) translateIntegrationCategory(row *v1models.Integration) {
	name := strings.TrimSpace(row.Category)
	if name == "" {
		return
	}

	slug := slugify.Slugify(name)
	if slug == "" {
		return
	}

	category, ok := t.categoryBySlug[slug]
	if !ok {
		base := v2Base(row.BaseModel)
		base.ID = ulid.Make()
		category = &v2models.Category{
			BaseModel: base,
			Name:      name,
			Slug:      slug,
		}
		t.categoryBySlug[slug] = category
		t.categories = append(t.categories, category)
	}

	t.integrationCategories = append(t.integrationCategories, &v2models.IntegrationCategory{
		IntegrationID: row.ID,
		CategoryID:    category.ID,
		Created:       fields.Time(row.Created),
	})
}

// TranslateMCPPrompts maps v1 MCP prompts directly to v2 MCP prompts.
//
// Prompts with missing integration parents are skipped.
func (t *TranslatorV1V2) TranslateMCPPrompts(rows []*v1models.MCPPrompt) ([]*v2models.MCPPrompt, error) {
	out := make([]*v2models.MCPPrompt, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.integrationsByID[row.IntegrationID]; !ok {
			continue
		}
		var args *v2models.Arguments
		if len(row.Arguments) > 0 {
			translated := make(v2models.Arguments, 0, len(row.Arguments))
			for _, arg := range row.Arguments {
				copied := &v2models.Argument{
					Description: arg.Description,
					Name:        arg.Name,
					Required:    arg.Required,
					Title:       arg.Title,
				}
				translated = append(translated, copied)
			}
			args = &translated
		}

		prompt := &v2models.MCPPrompt{
			BaseModel:     v2Base(row.BaseModel),
			IntegrationID: row.IntegrationID,
			Meta:          toNullJSONB(row.Meta),
			Name:          row.Name,
			Title:         row.Title,
			Description:   toNullString(row.Description),
			Arguments:     args,
		}
		out = append(out, prompt)
		t.mcpPromptsByID[prompt.ID] = struct{}{}
	}
	return out, nil
}

// TranslateComments maps v1 comments directly to v2 comments.
//
// Comments with missing users are skipped. reply_to is fixed in a second pass so it is
// preserved whenever the referenced comment is also translated.
func (t *TranslatorV1V2) TranslateComments(rows []*v1models.Comment) ([]*v2models.Comment, error) {
	out := make([]*v2models.Comment, 0, len(rows))
	translated := make(map[ulid.ULID]struct{}, len(rows))
	for _, row := range rows {
		if _, ok := t.usersByID[row.UserID]; !ok {
			continue
		}
		comment := &v2models.Comment{
			BaseModel:  v2Base(row.BaseModel),
			ObjectID:   row.ObjectID,
			ObjectType: row.ObjectType,
			UserID:     row.UserID,
			Content:    row.Content,
			ReplyTo:    row.ReplyTo,
		}
		out = append(out, comment)
		translated[comment.ID] = struct{}{}
	}

	for _, comment := range out {
		if !comment.ReplyTo.Valid {
			continue
		}
		if _, ok := translated[comment.ReplyTo.ULID]; !ok {
			comment.ReplyTo = ulid.NullULID{}
		}
	}
	return out, nil
}

// TranslateMedia maps v1 media directly to v2 media.
//
// created_by is cleared when user rows are missing. converted_from is fixed in a
// second pass so links are preserved whenever the referenced media is translated.
func (t *TranslatorV1V2) TranslateMedia(rows []*v1models.Media) ([]*v2models.Media, error) {
	out := make([]*v2models.Media, 0, len(rows))
	translated := make(map[ulid.ULID]struct{}, len(rows))
	for _, row := range rows {
		t.mediaByID[row.ID] = struct{}{}
		createdBy := row.CreatedBy
		if createdBy.Valid {
			if _, ok := t.usersByID[createdBy.ULID]; !ok {
				createdBy = ulid.NullULID{}
			}
		}
		media := &v2models.Media{
			BaseModel:     v2Base(row.BaseModel),
			Name:          row.Name,
			Description:   row.Description,
			URI:           row.URI,
			ContentType:   media.Type(row.ContentType),
			FileSize:      row.FileSize,
			Checksum:      append([]byte(nil), row.Checksum...),
			CreatedBy:     createdBy,
			ConvertedFrom: row.ConvertedFrom,
		}
		out = append(out, media)
		translated[media.ID] = struct{}{}
	}
	for _, media := range out {
		if !media.ConvertedFrom.Valid {
			continue
		}
		if _, ok := translated[media.ConvertedFrom.ULID]; !ok {
			media.ConvertedFrom = ulid.NullULID{}
		}
	}
	return out, nil
}

// TranslateNotifications maps v1 notifications directly to v2 notifications.
//
// Notifications are skipped when recipient users are missing; sender is nulled
// when missing.
func (t *TranslatorV1V2) TranslateNotifications(rows []*v1models.Notification) ([]*v2models.Notification, error) {
	out := make([]*v2models.Notification, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.usersByID[row.RecipientID]; !ok {
			continue
		}
		senderID := row.SenderID
		if senderID.Valid {
			if _, ok := t.usersByID[senderID.ULID]; !ok {
				senderID = ulid.NullULID{}
			}
		}
		out = append(out, &v2models.Notification{
			BaseModel:     v2Base(row.BaseModel),
			SenderID:      senderID,
			RecipientID:   row.RecipientID,
			Type:          row.Type,
			Title:         row.Title,
			Message:       row.Message,
			IsRead:        row.IsRead,
			ReferenceType: row.Reference,
			ReferenceID:   row.ReferenceID,
		})
	}
	return out, nil
}

// TranslateCofferSecrets maps v1 coffer secrets directly to v2 coffer secrets.
func (t *TranslatorV1V2) TranslateCofferSecrets(rows []*v1models.CofferSecret) ([]*v2models.CofferSecret, error) {
	out := make([]*v2models.CofferSecret, 0, len(rows))
	for _, row := range rows {
		out = append(out, &v2models.CofferSecret{
			BaseModel: v2Base(v1models.BaseModel{
				ID:       row.ID,
				Created:  row.Created,
				Modified: row.Modified,
			}),
			Namespace:  row.Namespace,
			Ciphertext: append([]byte(nil), row.Ciphertext...),
			KeyID:      append([]byte(nil), row.KeyID...),
		})
	}
	return out, nil
}

// TranslateCofferKeys maps v1 coffer keys directly to v2 coffer keys.
func (t *TranslatorV1V2) TranslateCofferKeys(rows []*v1models.CofferKey) ([]*v2models.CofferKey, error) {
	out := make([]*v2models.CofferKey, 0, len(rows))
	for _, row := range rows {
		retired := fields.Timestamp{}
		active := true
		if row.Retired.Valid {
			retired = fields.Time(row.Retired.Time)
			active = false
		}

		out = append(out, &v2models.CofferKey{
			KeyID:         append([]byte(nil), row.KeyID...),
			Namespace:     row.Namespace,
			LockerEdition: row.LockerEdition,
			Shibboleth:    append([]byte(nil), row.Shibboleth...),
			Active:        active,
			Retired:       retired,
			Created:       fields.Time(row.Created),
		})
	}
	return out, nil
}

// TranslateLLMs maps llms_v1 rows to v2 models and optional deduped license rows.
//
// The translator expects a [types.ProviderTypeOpenRouter] provider from
// GenerateDefaultProviders and maps every LLM to that provider. License rows
// are deduped by slug and reused across models.
func (t *TranslatorV1V2) TranslateLLMs(rows []*v1models.LLM) ([]*v2models.Model, []*v2models.License, error) {
	if len(rows) == 0 {
		return nil, nil, nil
	}

	providerID, ok := t.provider[types.ProviderTypeOpenRouter]
	if !ok || providerID.IsZero() {
		return nil, nil, fmt.Errorf("%w: llms_v1 -> models requires synthesized OpenRouter provider; set ENDEAVOR_OPENROUTER_API_KEY", ErrTranslationNotImplemented)
	}

	models := make([]*v2models.Model, 0, len(rows))
	licenses := make([]*v2models.License, 0, len(rows))
	for _, row := range rows {
		modelID := row.ID
		if modelID.IsZero() {
			modelID = ulid.Make()
		}
		t.llmToModel[row.ID] = modelID

		licenseID := ulid.NullULID{}
		if row.License.Valid {
			name := strings.TrimSpace(row.License.String)
			if name != "" {
				licenseSlug := slugify.Slugify(name)
				if licenseSlug == "" {
					licenseSlug = row.Slug + "-license"
				}
				id, exists := t.licenseBySlug[licenseSlug]
				if !exists {
					id = ulid.Make()
					t.licenseBySlug[licenseSlug] = id
					licenses = append(licenses, &v2models.License{
						BaseModel: tidal.BaseModel{
							ID:       id,
							Created:  fields.Time(row.Created),
							Modified: fields.Time(row.Modified),
						},
						Name:     name,
						Slug:     licenseSlug,
						License:  sql.NullString{String: name, Valid: true},
						Category: "custom",
					})
				}
				licenseID = ulid.NullULID{ULID: id, Valid: true}
			}
		}

		name := strings.TrimSpace(row.Name)
		if name == "" {
			name = strings.TrimSpace(row.Slug)
		}
		slug := strings.TrimSpace(row.Slug)
		if slug == "" && name != "" {
			slug = slugify.Slugify(name)
		}
		if slug == "" {
			slug = "model-" + modelID.String()
		}

		models = append(models, &v2models.Model{
			BaseModel: tidal.BaseModel{
				ID:       modelID,
				Created:  fields.Time(row.Created),
				Modified: fields.Time(row.Modified),
			},
			ProviderID:     ulid.NullULID{ULID: providerID, Valid: true},
			Name:           name,
			Slug:           slug,
			Description:    toNullString(row.Description),
			Author:         row.Author,
			Published:      nullTimeToTimestamp(row.DatePublished),
			LicenseID:      licenseID,
			InputModality:  modality.Text.NullModality(),
			OutputModality: modality.Text.NullModality(),
			Architecture:   llmArchitecture(row),
			Size:           row.Size,
			ContextSize:    parseNullInt32(row.ContextSize),
			Parameters:     marshalNullJSONB(row.GetParameters()),
			Pricing:        llmPricing(row),
			InputCost:      row.InputCost,
			OutputCost:     row.OutputCost,
			TPMLimit:       parseNullInt32FromInt64(row.TokensPerMinute),
			RPMLimit:       parseNullInt32FromInt64(row.RequestsPerMinute),
			Limits:         llmLimits(row),
			APIType:        types.APITypeUnknown,
			Endpoint:       toNullString(row.Endpoint),
			AuthType:       auth.TypeUnknown,
			Credentials:    ulid.NullULID{},
			UsageID:        ulid.NullULID{},
		})
	}

	return models, licenses, nil
}

// TranslateExperiments maps v1 experiments to v2 experiments plus MCP capability joins.
//
// If an experiment references an llm_id that is not present in llms_v1 (possible in
// legacy or manually-edited datasets), the translator links it to a shared sentinel
// v2 model row. Capability join rows are emitted only when their prompt/resource/tool
// rows exist in the translated set.
func (t *TranslatorV1V2) TranslateExperiments(models *[]*v2models.Model, rows []*v1models.Experiment) ([]*v2models.Experiment, []*v2models.ExperimentPrompt, []*v2models.ExperimentResource, []*v2models.ExperimentTestCase, []*v2models.ExperimentTool, error) {
	if len(rows) == 0 {
		return nil, nil, nil, nil, nil, nil
	}

	experiments := make([]*v2models.Experiment, 0, len(rows))
	prompts := make([]*v2models.ExperimentPrompt, 0, len(rows))
	resources := make([]*v2models.ExperimentResource, 0, len(rows))
	tools := make([]*v2models.ExperimentTool, 0, len(rows))

	for _, row := range rows {
		if _, ok := t.tasksByID[row.TaskID]; !ok {
			continue
		}
		modelID, ok := t.llmToModel[row.LLMID]
		if !ok || modelID.IsZero() {
			// If the LLM is missing, use the sentinel model, because in v1,
			// it's possible to have an experiment reference an llm_id that is
			// not present in llms table.
			sentinelID, hasSentinel := t.llmToModel[ulid.Zero]
			if !hasSentinel || sentinelID.IsZero() {
				sentinel := missingLLMSentinelModel
				if providerID, ok := t.provider[types.ProviderTypeOpenRouter]; ok && !providerID.IsZero() {
					sentinel.ProviderID = ulid.NullULID{ULID: providerID, Valid: true}
				}
				*models = append(*models, &sentinel)
				sentinelID = sentinel.ID
				t.llmToModel[ulid.Zero] = sentinelID
			}
			modelID = sentinelID
			t.llmToModel[row.LLMID] = modelID
		}

		inputType := media.Type(defaultTextMIME)
		outputType := media.Type(defaultTextMIME)
		if types, ok := t.taskTypesByID[row.TaskID]; ok {
			inputType = types.inputType
			outputType = types.outputType
		}
		inputModality := mediaTypeToModality(inputType)
		outputModality := mediaTypeToModality(outputType)

		experiment := &v2models.Experiment{
			BaseModel: tidal.BaseModel{
				ID:       row.ID,
				Created:  fields.Time(row.Created),
				Modified: fields.Time(row.Modified),
			},
			Name:           row.Name,
			Slug:           row.Slug,
			Status:         row.Status,
			TaskID:         row.TaskID,
			ModelID:        ulid.NullULID{ULID: modelID, Valid: true},
			ContextType:    sql.NullString{String: string(inputType), Valid: true},
			InputTypes:     fields.NullStringArray{StringArray: []string{string(inputType)}, Valid: true},
			InputModality:  inputModality,
			OutputTypes:    fields.NullStringArray{StringArray: []string{string(outputType)}, Valid: true},
			OutputModality: outputModality,
			Renderer:       render.Go,
			Prompts:        marshalNullJSONB(row.Prompts),
			Parameters:     marshalNullJSONB(row.ModelParams),
		}
		experiments = append(experiments, experiment)
		t.experimentsByID[row.ID] = experiment

		if row.AvailableCapabilities == nil {
			continue
		}
		created := fields.Time(row.Created)
		for _, promptID := range row.AvailableCapabilities.Prompts {
			if promptID.IsZero() {
				continue
			}
			if _, ok := t.mcpPromptsByID[promptID]; !ok {
				continue
			}
			prompts = append(prompts, &v2models.ExperimentPrompt{
				ExperimentID: row.ID,
				PromptID:     promptID,
				Created:      created,
			})
		}
		for _, resourceID := range row.AvailableCapabilities.Resources {
			if resourceID.IsZero() {
				continue
			}
			if _, ok := t.mcpResourcesByID[resourceID]; !ok {
				continue
			}
			resources = append(resources, &v2models.ExperimentResource{
				ExperimentID: row.ID,
				ResourceID:   resourceID,
				Created:      created,
			})
		}
		for _, toolID := range row.AvailableCapabilities.Tools {
			if toolID.IsZero() {
				continue
			}
			if _, ok := t.mcpToolsByID[toolID]; !ok {
				continue
			}
			tools = append(tools, &v2models.ExperimentTool{
				ExperimentID: row.ID,
				ToolID:       toolID,
				Created:      created,
			})
		}
	}

	return experiments, prompts, resources, nil, tools, nil
}

// TranslateGenerations maps v1 generations into v2 experiment-parent generations.
//
// v1 generation fields are copied into nullable v2 fields and a compact v1 context payload
// is preserved so downstream migration passes can keep provenance and model details.
func (t *TranslatorV1V2) TranslateGenerations(rows []*v1models.Generation) ([]*v2models.Generation, []*v2models.GenerationMedia, error) {
	if len(rows) == 0 {
		return nil, nil, nil
	}

	out := make([]*v2models.Generation, 0, len(rows))
	for _, row := range rows {
		experimentID := ulid.NullULID{}
		orphanedExperiment := ulid.ULID{}
		if !row.ExperimentID.IsZero() {
			if _, ok := t.experimentsByID[row.ExperimentID]; ok {
				experimentID = ulid.NullULID{ULID: row.ExperimentID, Valid: true}
			} else {
				orphanedExperiment = row.ExperimentID
			}
		}

		// capture metadata that might be lost in migration (even if these
		// cases are rare); it all goes into the "_migration.v1" Context key.
		v1Context := map[string]any{
			"llm_slug": row.LLMSlug,
		}
		if !orphanedExperiment.IsZero() {
			v1Context["orphaned_experiment_id"] = orphanedExperiment.String()
		}
		if len(row.ModelParams) > 0 {
			v1Context["model_params"] = row.ModelParams
		}
		if len(row.Scores) > 0 {
			v1Context["scores"] = row.Scores
		}
		context := map[string]any{
			"_migration": map[string]any{
				"v1": v1Context,
			},
		}

		generation := &v2models.Generation{
			BaseModel: tidal.BaseModel{
				ID:       row.ID,
				Created:  fields.Time(row.Created),
				Modified: fields.Time(row.Modified),
			},
			ExperimentID:   experimentID,
			Title:          toNullString(row.Name),
			Error:          row.Error,
			Context:        marshalNullJSONB(context),
			Model:          generationModel(row),
			InputModality:  modality.Text.NullModality(),
			OutputModality: mediaTypeToNullModality(row.OutputType),
			OutputText:     toNullString(row.Output),
			Started:        timeToTimestamp(row.InferenceStart),
			Latency:        nullInt64FromDuration(row.Latency),
			InputTokens:    sql.NullInt64{Int64: row.InputTokens, Valid: true},
			OutputTokens:   sql.NullInt64{Int64: row.OutputTokens, Valid: true},
			TotalTokens:    sql.NullInt64{Int64: row.TotalTokens, Valid: true},
			TokenUsage:     fields.NullJSONB{},
			APICost:        sql.NullFloat64{Float64: row.APICost, Valid: true},
			EnergyCost:     sql.NullFloat64{Float64: row.EnergyCost, Valid: true},
		}

		if len(row.RenderedPrompt) > 0 {
			if messages, err := json.Marshal(row.RenderedPrompt); err == nil {
				generation.Prompt = fields.NullJSONB{JSONB: messages, Valid: true}
			}
		}

		out = append(out, generation)
		t.generationsByID[generation.ID] = generation
	}

	return out, nil, nil
}

// TranslateTestCases maps v1 test cases to v2 test cases, versions, and task links.
//
// Golden examples are intentionally not backfilled from run/task history. Expected/
// output_type are preserved in migrated input_data metadata rather than forcing
// synthetic generation links. Task links are emitted only when the referenced task exists.
func (t *TranslatorV1V2) TranslateTestCases(rows []*v1models.TestCase) ([]*v2models.TestCase, []*v2models.TestCaseVersion, []*v2models.TaskTestCase, error) {
	if len(rows) == 0 {
		return nil, nil, nil, nil
	}

	testCases := make([]*v2models.TestCase, 0, len(rows))
	versions := make([]*v2models.TestCaseVersion, 0, len(rows))
	taskLinks := make([]*v2models.TaskTestCase, 0, len(rows))

	for _, row := range rows {
		inputType := normalizeMIME(string(row.InputType), defaultTextMIME)
		inputModality := mediaTypeToModality(inputType)

		testCase := &v2models.TestCase{
			BaseModel: tidal.BaseModel{
				ID:       row.ID,
				Created:  fields.Time(row.Created),
				Modified: fields.Time(row.Modified),
			},
			Title: row.Name,
		}
		versionID := ulid.Make()
		version := &v2models.TestCaseVersion{
			ID:            versionID,
			Version:       1,
			TestCaseID:    row.ID,
			Context:       testcaseInputData(row),
			ContextType:   inputType,
			InputModality: inputModality,
			GenerationID:  ulid.NullULID{},
			Created:       fields.Time(row.Created),
		}
		var taskLink *v2models.TaskTestCase
		if _, ok := t.tasksByID[row.TaskID]; ok {
			taskLink = &v2models.TaskTestCase{
				TaskID:     row.TaskID,
				TestCaseID: row.ID,
				Created:    fields.Time(row.Created),
			}
		}

		testCases = append(testCases, testCase)
		versions = append(versions, version)
		if taskLink != nil {
			taskLinks = append(taskLinks, taskLink)
		}

		t.testCaseToVersion[row.ID] = versionID
	}

	return testCases, versions, taskLinks, nil
}

// TranslateExperimentRuns indexes v1 runs for later run_task and usage translation.
func (t *TranslatorV1V2) TranslateExperimentRuns(rows []*v1models.Run) error {
	if len(rows) == 0 {
		return nil
	}
	for _, row := range rows {
		t.runToExperiment[row.ID] = row.ExperimentID
		t.runRowsByID[row.ID] = row
	}
	return nil
}

// TranslateExperimentRunTasks maps run-task linkages into experiment_test_cases, records
// generation provenance metadata, and then executes hybrid usage aggregation.
func (t *TranslatorV1V2) TranslateExperimentRunTasks(rows []*v1models.RunTask) error {
	for _, row := range rows {
		experimentID, ok := t.runToExperiment[row.RunID]
		if !ok || experimentID.IsZero() {
			continue
		}
		if _, ok := t.experimentsByID[experimentID]; !ok {
			continue
		}
		versionID, ok := t.testCaseToVersion[row.TestCaseID]
		if !ok || versionID.IsZero() {
			continue
		}

		key := experimentTestCaseKey(experimentID, versionID)
		assoc, exists := t.experimentTestCasesByKey[key]
		if !exists {
			assoc = &v2models.ExperimentTestCase{
				ExperimentID:      experimentID,
				TestCaseVersionID: versionID,
				Status:            translateRunTaskStatus(row.Status),
				Created:           fields.Time(row.Created),
				Modified:          fields.Time(row.Modified),
			}
			t.experimentTestCasesByKey[key] = assoc
			t.experimentTestCases = append(t.experimentTestCases, assoc)
		} else if row.Modified.After(assoc.Modified.Time()) {
			assoc.Status = translateRunTaskStatus(row.Status)
			assoc.Modified = fields.Time(row.Modified)
		}

		if row.GenerationID.Valid && !row.GenerationID.ULID.IsZero() {
			if _, ok := t.generationsByID[row.GenerationID.ULID]; !ok {
				continue
			}
			assoc.GenerationID = row.GenerationID
			t.addGenerationProvenance(row)
		}
	}

	t.aggregateUsage(rows)
	return nil
}

// TranslateFeedbackToScores fans out v1 feedback score maps into v2 score rows.
//
// NaN/Inf score values are skipped so invalid numeric payloads do not poison inserts.
func (t *TranslatorV1V2) TranslateFeedbackToScores(rows []*v1models.Feedback) ([]*v2models.Score, error) {
	if len(rows) == 0 {
		return nil, nil
	}

	out := make([]*v2models.Score, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.generationsByID[row.GenerationID]; !ok {
			continue
		}
		if _, ok := t.usersByID[row.UserID]; !ok {
			continue
		}
		reviewID := row.ReviewID
		if reviewID.Valid {
			if _, ok := t.reviewsByID[reviewID.ULID]; !ok {
				reviewID = ulid.NullULID{}
			}
		}
		for metricID, score := range row.Scores {
			if math.IsNaN(score) || math.IsInf(score, 0) {
				continue
			}
			if _, ok := t.metricsByID[metricID]; !ok {
				continue
			}
			out = append(out, &v2models.Score{
				ReviewerID:   row.UserID,
				GenerationID: row.GenerationID,
				MetricID:     metricID,
				ReviewID:     reviewID,
				Score:        score,
				Created:      fields.Time(row.Created),
				Modified:     fields.Time(row.Modified),
			})
		}
	}
	return out, nil
}

// TranslateMCPResources maps v1 MCP resources and converts annotation shape from
// object-style v1 payloads into v2 annotation arrays.
//
// Resources with missing integration parents are skipped.
func (t *TranslatorV1V2) TranslateMCPResources(rows []*v1models.MCPResource) ([]*v2models.MCPResource, error) {
	if len(rows) == 0 {
		return nil, nil
	}

	out := make([]*v2models.MCPResource, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.integrationsByID[row.IntegrationID]; !ok {
			continue
		}
		resource := &v2models.MCPResource{
			BaseModel: tidal.BaseModel{
				ID:       row.ID,
				Created:  fields.Time(row.Created),
				Modified: fields.Time(row.Modified),
			},
			IntegrationID: row.IntegrationID,
			Meta:          toNullJSONB(row.Meta),
			Description:   toNullString(row.Description),
			MimeType:      normalizeMIME(row.MimeType, defaultTextMIME),
			Name:          row.Name,
			Title:         row.Title,
			Size:          row.Size,
			URI:           row.URI,
			Annotations:   convertResourceAnnotations(row.Annotations),
		}
		out = append(out, resource)
		t.mcpResourcesByID[resource.ID] = struct{}{}
	}
	return out, nil
}

// TranslateMCPTools maps v1 MCP tools and rewrites input/output schemas to v2 schema IDs.
//
// Schema rows are content-deduped by normalized JSON digest so repeated blobs point to
// one schema row. Tools with missing integration parents are skipped.
func (t *TranslatorV1V2) TranslateMCPTools(rows []*v1models.MCPTool) ([]*v2models.MCPTool, error) {
	if len(rows) == 0 {
		return nil, nil
	}

	out := make([]*v2models.MCPTool, 0, len(rows))
	for _, row := range rows {
		if _, ok := t.integrationsByID[row.IntegrationID]; !ok {
			continue
		}
		inputSchema, err := t.schemaForToolJSON(row.InputSchema, true, row.Created, row.Modified)
		if err != nil {
			return nil, err
		}
		outputSchema, err := t.schemaForToolJSON(row.OutputSchema, false, row.Created, row.Modified)
		if err != nil {
			return nil, err
		}

		tool := &v2models.MCPTool{
			BaseModel: tidal.BaseModel{
				ID:       row.ID,
				Created:  fields.Time(row.Created),
				Modified: fields.Time(row.Modified),
			},
			IntegrationID:  row.IntegrationID,
			Meta:           toNullJSONB(row.Meta),
			Description:    toNullString(row.Description),
			Name:           row.Name,
			Title:          row.Title,
			InputSchemaID:  inputSchema,
			OutputSchemaID: outputSchema,
			Annotations:    convertToolAnnotations(row.Annotations),
		}
		out = append(out, tool)
		t.mcpToolsByID[tool.ID] = struct{}{}
	}

	return out, nil
}

//=============================================================================
// Translator State & Post-Processing Helpers
//=============================================================================

const defaultTextMIME = string(media.TextPlain)

// resetState clears all translator caches so one translator instance can safely
// translate multiple archives without state bleed between runs.
func (t *TranslatorV1V2) resetState() {
	t.agentBAO = make(map[ulid.ULID]ulid.ULID)
	t.taskBAO = make(map[ulid.ULID]ulid.ULID)
	t.metricID = make(map[ulid.ULID]map[string]int)
	t.provider = make(map[types.ProviderType]ulid.ULID)
	t.agentsByID = make(map[ulid.ULID]struct{})
	t.taskIDs = make(map[ulid.ULID]struct{})
	t.usersByID = make(map[ulid.ULID]struct{})
	t.metricsByID = make(map[ulid.ULID]struct{})
	t.reviewsByID = make(map[ulid.ULID]struct{})
	t.integrationsByID = make(map[ulid.ULID]struct{})
	t.mcpPromptsByID = make(map[ulid.ULID]struct{})
	t.mcpResourcesByID = make(map[ulid.ULID]struct{})
	t.mcpToolsByID = make(map[ulid.ULID]struct{})
	t.mediaByID = make(map[ulid.ULID]struct{})
	t.llmToModel = make(map[ulid.ULID]ulid.ULID)
	t.licenseBySlug = make(map[string]ulid.ULID)
	t.runToExperiment = make(map[ulid.ULID]ulid.ULID)
	t.testCaseToVersion = make(map[ulid.ULID]ulid.ULID)
	t.usageByExperiment = make(map[ulid.ULID]ulid.ULID)
	t.usageByTask = make(map[ulid.ULID]ulid.ULID)
	t.experimentsByID = make(map[ulid.ULID]*v2models.Experiment)
	t.tasksByID = make(map[ulid.ULID]*v2models.Task)
	t.taskTypesByID = make(map[ulid.ULID]taskTypes)
	t.generationsByID = make(map[ulid.ULID]*v2models.Generation)
	t.experimentTestCasesByKey = make(map[string]*v2models.ExperimentTestCase)
	t.schemaByDigest = make(map[string]ulid.ULID)
	t.runRowsByID = make(map[ulid.ULID]*v1models.Run)
	t.usageRowsByExperiment = make(map[ulid.ULID]*v2models.Usage)
	t.usageRowsByTask = make(map[ulid.ULID]*v2models.Usage)
	t.categoryBySlug = make(map[string]*v2models.Category)
	t.usages = nil
	t.schemas = nil
	t.experimentTestCases = nil
	t.categories = nil
	t.integrationCategories = nil
}

// applyUsageIDs attaches translated usage IDs to tasks/experiments after usage aggregation.
func (t *TranslatorV1V2) applyUsageIDs(tasks []*v2models.Task, experiments []*v2models.Experiment) {
	for _, task := range tasks {
		t.tasksByID[task.ID] = task
		if usageID, ok := t.usageByTask[task.ID]; ok && !usageID.IsZero() {
			task.UsageID = ulid.NullULID{ULID: usageID, Valid: true}
		}
	}
	for _, experiment := range experiments {
		if usageID, ok := t.usageByExperiment[experiment.ID]; ok && !usageID.IsZero() {
			experiment.UsageID = ulid.NullULID{ULID: usageID, Valid: true}
		}
	}
}

//=============================================================================
// Usage Aggregation Helpers
//=============================================================================

// aggregateUsage executes the hybrid v1 usage migration strategy.
//
// Order of preference:
//  1. Generation-backed aggregates from run_task links (most granular)
//  2. Run aggregate counters/costs as fallback when linked generations are missing
//  3. Standalone generation fallback for generations not claimed by any run_task
func (t *TranslatorV1V2) aggregateUsage(runTasks []*v1models.RunTask) {
	// Step 1: group run_task rows by run so each run can be resolved once.
	grouped := make(map[ulid.ULID][]*v1models.RunTask, len(runTasks))
	for _, row := range runTasks {
		grouped[row.RunID] = append(grouped[row.RunID], row)
	}
	// Tracks generations already counted via run_task links to avoid double counting.
	usedGeneration := make(map[ulid.ULID]struct{})

	// Step 2: aggregate per-run usage into both experiment and task usage rows.
	for runID, run := range t.runRowsByID {
		experiment, ok := t.experimentsByID[run.ExperimentID]
		if !ok {
			continue
		}
		experimentUsage := t.ensureExperimentUsage(run.ExperimentID, run.Created, run.Modified)
		taskUsage := t.ensureTaskUsage(experiment.TaskID, run.Created, run.Modified)

		runTaskRows := grouped[runID]
		invocations := uint64(len(runTaskRows))
		if invocations == 0 {
			invocations = nonNegativeUint64(run.Completed) + nonNegativeUint64(run.Failed) + nonNegativeUint64(run.Canceled)
		}
		if invocations == 0 && (run.InputTokens != 0 || run.OutputTokens != 0 || run.TotalCost != 0 || run.EnergyCost != 0 || run.InferenceLatency != 0) {
			invocations = 1
		}
		if invocations > 0 {
			experimentUsage.Invocations += invocations
			taskUsage.Invocations += invocations
		}

		// Prefer generation-level counters whenever run_task has valid generation links.
		var (
			totalInput       int64
			totalOutput      int64
			totalTokens      int64
			totalCost        float64
			totalEnergy      float64
			totalLatency     time.Duration
			generationErrors uint64
			hasGenData       bool
		)
		for _, runTask := range runTaskRows {
			if !runTask.GenerationID.Valid || runTask.GenerationID.ULID.IsZero() {
				continue
			}
			generation, ok := t.generationsByID[runTask.GenerationID.ULID]
			if !ok {
				continue
			}
			usedGeneration[generation.ID] = struct{}{}
			hasGenData = true
			if hasLegacyError(generation.Error) {
				generationErrors++
			}
			if generation.InputTokens.Valid {
				totalInput += generation.InputTokens.Int64
			}
			if generation.OutputTokens.Valid {
				totalOutput += generation.OutputTokens.Int64
			}
			if generation.TotalTokens.Valid {
				totalTokens += generation.TotalTokens.Int64
			}
			if generation.APICost.Valid {
				totalCost += generation.APICost.Float64
			}
			if generation.EnergyCost.Valid {
				totalEnergy += generation.EnergyCost.Float64
			}
			if generation.Latency.Valid {
				totalLatency += time.Duration(generation.Latency.Int64)
			}
		}

		errors := countRunTaskErrors(runTaskRows)
		if failed := nonNegativeUint64(run.Failed); failed > errors {
			errors = failed
		}
		if generationErrors > errors {
			errors = generationErrors
		}
		if errors > 0 {
			experimentUsage.Errors += errors
			taskUsage.Errors += errors
		}

		if hasGenData {
			// Generation-backed path: most granular and preferred source.
			experimentUsage.InputTokens.Update(totalInput)
			experimentUsage.OutputTokens.Update(totalOutput)
			experimentUsage.TotalTokens.Update(totalTokens)
			experimentUsage.APICost.Update(totalCost)
			experimentUsage.EnergyCost.Update(totalEnergy)
			taskUsage.InputTokens.Update(totalInput)
			taskUsage.OutputTokens.Update(totalOutput)
			taskUsage.TotalTokens.Update(totalTokens)
			taskUsage.APICost.Update(totalCost)
			taskUsage.EnergyCost.Update(totalEnergy)
			if totalLatency > 0 {
				experimentUsage.Latency.Update(totalLatency)
				taskUsage.Latency.Update(totalLatency)
			}
			continue
		}

		// Run-backed fallback when no linked generations are available for this run.
		total := run.InputTokens + run.OutputTokens
		experimentUsage.InputTokens.Update(run.InputTokens)
		experimentUsage.OutputTokens.Update(run.OutputTokens)
		experimentUsage.TotalTokens.Update(total)
		experimentUsage.APICost.Update(run.TotalCost)
		experimentUsage.EnergyCost.Update(run.EnergyCost)
		taskUsage.InputTokens.Update(run.InputTokens)
		taskUsage.OutputTokens.Update(run.OutputTokens)
		taskUsage.TotalTokens.Update(total)
		taskUsage.APICost.Update(run.TotalCost)
		taskUsage.EnergyCost.Update(run.EnergyCost)
		if run.InferenceLatency > 0 {
			experimentUsage.Latency.Update(run.InferenceLatency)
			taskUsage.Latency.Update(run.InferenceLatency)
		}
	}

	// Step 3: standalone generation fallback for unclaimed generation rows.
	for generationID, generation := range t.generationsByID {
		if _, used := usedGeneration[generationID]; used {
			continue
		}
		if !generation.ExperimentID.Valid || generation.ExperimentID.ULID.IsZero() {
			continue
		}
		experiment, ok := t.experimentsByID[generation.ExperimentID.ULID]
		if !ok {
			continue
		}
		experimentUsage := t.ensureExperimentUsage(generation.ExperimentID.ULID, generation.Created.Time(), generation.Modified.Time())
		taskUsage := t.ensureTaskUsage(experiment.TaskID, generation.Created.Time(), generation.Modified.Time())
		experimentUsage.Invocations += 1
		taskUsage.Invocations += 1
		applyGenerationUsage(experimentUsage, generation)
		applyGenerationUsage(taskUsage, generation)
	}
}

// applyGenerationUsage merges one generation's nullable counters/costs into usage stats.
func applyGenerationUsage(usage *v2models.Usage, generation *v2models.Generation) {
	if hasLegacyError(generation.Error) {
		usage.Errors++
	}
	if generation.Latency.Valid {
		usage.Latency.Update(time.Duration(generation.Latency.Int64))
	}
	if generation.InputTokens.Valid {
		usage.InputTokens.Update(generation.InputTokens.Int64)
	}
	if generation.OutputTokens.Valid {
		usage.OutputTokens.Update(generation.OutputTokens.Int64)
	}
	if generation.TotalTokens.Valid {
		usage.TotalTokens.Update(generation.TotalTokens.Int64)
	}
	if generation.APICost.Valid {
		usage.APICost.Update(generation.APICost.Float64)
	}
	if generation.EnergyCost.Valid {
		usage.EnergyCost.Update(generation.EnergyCost.Float64)
	}
}

// ensureExperimentUsage gets or creates the usage row for one experiment.
func (t *TranslatorV1V2) ensureExperimentUsage(experimentID ulid.ULID, created, modified time.Time) *v2models.Usage {
	if row, ok := t.usageRowsByExperiment[experimentID]; ok {
		return row
	}
	if modified.IsZero() {
		modified = created
	}
	if created.IsZero() {
		created = modified
	}
	row := &v2models.Usage{
		BaseModel: tidal.BaseModel{
			ID:       ulid.Make(),
			Created:  fields.Time(created),
			Modified: fields.Time(modified),
		},
	}
	t.usageRowsByExperiment[experimentID] = row
	t.usageByExperiment[experimentID] = row.ID
	t.usages = append(t.usages, row)
	return row
}

// ensureTaskUsage gets or creates the usage row for one task.
func (t *TranslatorV1V2) ensureTaskUsage(taskID ulid.ULID, created, modified time.Time) *v2models.Usage {
	if row, ok := t.usageRowsByTask[taskID]; ok {
		return row
	}
	if modified.IsZero() {
		modified = created
	}
	if created.IsZero() {
		created = modified
	}
	row := &v2models.Usage{
		BaseModel: tidal.BaseModel{
			ID:       ulid.Make(),
			Created:  fields.Time(created),
			Modified: fields.Time(modified),
		},
	}
	t.usageRowsByTask[taskID] = row
	t.usageByTask[taskID] = row.ID
	t.usages = append(t.usages, row)
	return row
}

//=============================================================================
// Generation Migration Provenance Helpers
//=============================================================================

// addGenerationProvenance appends v1 run/run-task metadata into generation.context.
func (t *TranslatorV1V2) addGenerationProvenance(row *v1models.RunTask) {
	if !row.GenerationID.Valid || row.GenerationID.ULID.IsZero() {
		return
	}
	generation, ok := t.generationsByID[row.GenerationID.ULID]
	if !ok {
		return
	}

	payload := map[string]any{
		"run_id":       row.RunID.String(),
		"test_case_id": row.TestCaseID.String(),
		"status":       row.Status.String(),
		"created":      row.Created.UTC().Format(time.RFC3339Nano),
		"modified":     row.Modified.UTC().Format(time.RFC3339Nano),
	}
	if row.Error.Valid {
		payload["error"] = row.Error.String
	}
	if run, ok := t.runRowsByID[row.RunID]; ok {
		payload["run_status"] = run.Status.String()
	}
	generation.Context = mergeGenerationMigrationV1(generation.Context, payload)
}

// mergeGenerationMigrationV1 merges a single run_task provenance record into the
// generation `_migration.v1.provenance` payload while preserving existing records.
func mergeGenerationMigrationV1(src fields.NullJSONB, runTask map[string]any) fields.NullJSONB {
	root := make(map[string]any)
	if src.Valid {
		_ = json.Unmarshal(src.JSONB, &root)
	}

	migration, _ := root["_migration"].(map[string]any)
	if migration == nil {
		migration = make(map[string]any)
		root["_migration"] = migration
	}
	v1, _ := migration["v1"].(map[string]any)
	if v1 == nil {
		v1 = make(map[string]any)
		migration["v1"] = v1
	}
	provenance, _ := v1["provenance"].(map[string]any)
	if provenance == nil {
		provenance = make(map[string]any)
		v1["provenance"] = provenance
	}

	runID, _ := runTask["run_id"].(string)
	runIDs := make([]string, 0, 4)
	if existing, ok := provenance["run_ids"].([]any); ok {
		for _, item := range existing {
			if s, ok := item.(string); ok {
				runIDs = append(runIDs, s)
			}
		}
	} else if existing, ok := v1["run_ids"].([]any); ok {
		for _, item := range existing {
			if s, ok := item.(string); ok {
				runIDs = append(runIDs, s)
			}
		}
	}
	seen := make(map[string]struct{}, len(runIDs)+1)
	for _, id := range runIDs {
		seen[id] = struct{}{}
	}
	if runID != "" {
		if _, exists := seen[runID]; !exists {
			runIDs = append(runIDs, runID)
		}
	}
	provenance["run_ids"] = runIDs

	runTasks := make([]any, 0, 4)
	if existing, ok := provenance["run_tasks"].([]any); ok {
		runTasks = append(runTasks, existing...)
	} else if existing, ok := v1["run_tasks"].([]any); ok {
		runTasks = append(runTasks, existing...)
	}
	runTasks = append(runTasks, runTask)
	provenance["run_tasks"] = runTasks
	provenance["source_tables"] = []string{"experiment_runs_v1", "experiment_run_tasks_v1"}

	return marshalNullJSONB(root)
}

//=============================================================================
// MCP Schema & TestCase Payload Helpers
//=============================================================================

// schemaForToolJSON resolves schema JSON to a v2 schema FK by content digest.
//
// Empty/null blobs map to null FK. Non-empty blobs dedupe to one schema row by SHA-256.
func (t *TranslatorV1V2) schemaForToolJSON(raw []byte, input bool, created, modified time.Time) (ulid.NullULID, error) {
	normalized := bytes.TrimSpace(raw)
	if len(normalized) == 0 || bytes.Equal(normalized, []byte("null")) {
		return ulid.NullULID{}, nil
	}

	digestBytes := sha256.Sum256(normalized)
	digest := hex.EncodeToString(digestBytes[:])
	if schemaID, ok := t.schemaByDigest[digest]; ok {
		return ulid.NullULID{ULID: schemaID, Valid: true}, nil
	}

	if modified.IsZero() {
		modified = created
	}
	if created.IsZero() {
		created = modified
	}
	schemaID := ulid.Make()
	ioName := "input"
	if !input {
		ioName = "output"
	}
	name := ioName + " tool schema " + digest[:8]
	slug := slugify.Slugify(name)
	if slug == "" {
		slug = "schema-" + digest[:8]
	}

	t.schemaByDigest[digest] = schemaID
	t.schemas = append(t.schemas, &v2models.Schema{
		BaseModel: tidal.BaseModel{
			ID:       schemaID,
			Created:  fields.Time(created),
			Modified: fields.Time(modified),
		},
		Name:        name,
		Slug:        slug,
		Description: sql.NullString{String: "Migrated v1 MCP schema", Valid: true},
		MimeType:    string(media.ApplicationSchemaJSON),
		Version:     "draft-07",
		Data:        sql.NullString{String: string(normalized), Valid: true},
	})
	return ulid.NullULID{ULID: schemaID, Valid: true}, nil
}

// testcaseInputData builds v2 test_case_versions.context from v1 input_context and
// preserves expected/output_type as migration metadata for later inspection.
func testcaseInputData(row *v1models.TestCase) fields.NullJSONB {
	data := marshalNullJSONB(row.InputContext)
	expected := strings.TrimSpace(row.Expected)
	outputType := strings.TrimSpace(string(row.OutputType))
	if expected == "" && outputType == "" {
		return data
	}

	var payload any
	if data.Valid {
		if err := json.Unmarshal(data.JSONB, &payload); err != nil {
			payload = map[string]any{"value": string(data.JSONB)}
		}
	}
	base, ok := payload.(map[string]any)
	if !ok || base == nil {
		base = map[string]any{
			"value": payload,
		}
	}

	migration := map[string]any{}
	if expected != "" {
		migration["expected"] = expected
	}
	if outputType != "" {
		migration["output_type"] = outputType
	}
	base["_migration"] = map[string]any{"v1": migration}
	return marshalNullJSONB(base)
}

//=============================================================================
// Annotation Conversion Helpers
//=============================================================================

// convertResourceAnnotations rewrites v1 resource annotations into the v2 array form.
func convertResourceAnnotations(src *v1models.Annotations) *v2models.ResourceAnnotations {
	if src == nil {
		return nil
	}
	item := &v2models.ResourceAnnotation{
		LastModified: src.LastModified,
		Priority:     src.Priority,
	}
	for _, role := range src.Audience {
		item.Audience = append(item.Audience, v2models.Role(role))
	}
	out := v2models.ResourceAnnotations{item}
	return &out
}

// convertToolAnnotations rewrites v1 tool annotations into the v2 array form.
func convertToolAnnotations(src *v1models.ToolAnnotations) *v2models.ToolAnnotations {
	if src == nil {
		return nil
	}
	item := &v2models.ToolAnnotation{
		DestructiveHint: src.DestructiveHint,
		IdempotentHint:  src.IdempotentHint,
		OpenWorldHint:   src.OpenWorldHint,
		ReadOnlyHint:    src.ReadOnlyHint,
		Title:           src.Title,
	}
	out := v2models.ToolAnnotations{item}
	return &out
}

//=============================================================================
// Primitive Mapping & Conversion Helpers
//=============================================================================

// mediaTypeToModality maps a MIME value to a v2 modality, using text as the
// compatibility fallback for missing or unrecognized legacy values.
func mediaTypeToModality(m media.Type) modality.Modality {
	mode := m.Modality()
	if mode.IsZero() {
		mode = modality.Text
	}
	return mode
}

// mediaTypeToNullModality maps media MIME classes to the closest v2 modality.
func mediaTypeToNullModality(m media.Type) modality.NullModality {
	return mediaTypeToModality(m).NullModality()
}

// generationModel preserves the v1 model selection and parameters in the v2
// generation model payload used by current Horizon integrations.
func generationModel(row *v1models.Generation) fields.NullJSONB {
	data := make(map[string]any, 2)
	if slug := strings.TrimSpace(row.LLMSlug); slug != "" {
		data["slug"] = slug
	}
	if len(row.ModelParams) > 0 {
		data["params"] = row.ModelParams
	}
	if len(data) == 0 {
		return fields.NullJSONB{}
	}
	return marshalNullJSONB(data)
}

// translateRunTaskStatus maps the v1 execution status enum to the v2
// experiment-test-case status enum.
func translateRunTaskStatus(src enum.TaskStatus) status.Status {
	switch src {
	case enum.TaskStatusCreated:
		return status.Pending
	case enum.TaskStatusRunning:
		return status.Running
	case enum.TaskStatusCompleted:
		return status.Succeeded
	case enum.TaskStatusFailed:
		return status.Failed
	case enum.TaskStatusCanceled:
		return status.Cancelled
	default:
		return status.Pending
	}
}

// countRunTaskErrors counts failed v1 execution rows without treating
// operator cancellation as an execution error.
func countRunTaskErrors(rows []*v1models.RunTask) uint64 {
	var count uint64
	for _, row := range rows {
		if row.Status == enum.TaskStatusFailed || (row.Status == enum.TaskStatusUnknown && hasLegacyError(row.Error)) {
			count++
		}
	}
	return count
}

// hasLegacyError ignores legacy nullable text fields that are marked valid but
// contain an empty string.
func hasLegacyError(value sql.NullString) bool {
	return value.Valid && strings.TrimSpace(value.String) != ""
}

// nonNegativeUint64 converts legacy signed counters without allowing malformed
// negative values to wrap into very large v2 usage counts.
func nonNegativeUint64(value int64) uint64 {
	if value < 0 {
		return 0
	}
	return uint64(value)
}

// normalizeMIME trims a MIME value and falls back when missing.
func normalizeMIME(in, fallback string) media.Type {
	in = strings.TrimSpace(in)
	if in == "" {
		return media.Type(fallback)
	}
	return media.Type(in)
}

// parseNullInt32 parses a nullable numeric string into sql.NullInt32.
func parseNullInt32(v sql.NullString) sql.NullInt32 {
	if !v.Valid {
		return sql.NullInt32{}
	}
	n, err := strconv.ParseInt(strings.TrimSpace(v.String), 10, 32)
	if err != nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(n), Valid: true}
}

// parseNullInt32FromInt64 converts nullable int64 limits to nullable int32 limits.
func parseNullInt32FromInt64(v sql.NullInt64) sql.NullInt32 {
	if !v.Valid {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(v.Int64), Valid: true}
}

// llmArchitecture materializes minimal architecture metadata from v1 LLM fields.
func llmArchitecture(row *v1models.LLM) fields.NullJSONB {
	data := map[string]any{}
	if row.VocabSize.Valid {
		data["vocab_size"] = row.VocabSize.String
	}
	return marshalNullJSONB(data)
}

// llmPricing materializes v1 pricing metadata into v2 JSON payload shape.
func llmPricing(row *v1models.LLM) fields.NullJSONB {
	data := map[string]any{}
	if row.InputCost.Valid {
		data["input_cost"] = row.InputCost.Float64
	}
	if row.OutputCost.Valid {
		data["output_cost"] = row.OutputCost.Float64
	}
	return marshalNullJSONB(data)
}

// llmLimits materializes v1 rate-limit metadata into v2 JSON payload shape.
func llmLimits(row *v1models.LLM) fields.NullJSONB {
	data := map[string]any{}
	if row.TokensPerMinute.Valid {
		data["tokens_per_minute"] = row.TokensPerMinute.Int64
	}
	if row.RequestsPerMinute.Valid {
		data["requests_per_minute"] = row.RequestsPerMinute.Int64
	}
	return marshalNullJSONB(data)
}

// marshalNullJSONB marshals any value into nullable JSONB, returning null on marshal error.
func marshalNullJSONB(v any) fields.NullJSONB {
	if v == nil {
		return fields.NullJSONB{}
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fields.NullJSONB{}
	}
	return toNullJSONB(raw)
}

// nullInt64FromDuration converts non-zero durations to nullable int64 nanoseconds.
func nullInt64FromDuration(v time.Duration) sql.NullInt64 {
	if v == 0 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(v), Valid: true}
}

// timeToTimestamp converts non-zero times to fields.Timestamp.
func timeToTimestamp(v time.Time) fields.Timestamp {
	if v.IsZero() {
		return fields.Timestamp{}
	}
	return fields.Time(v)
}

// experimentTestCaseKey creates a stable in-memory map key for experiment/testcase-version joins.
func experimentTestCaseKey(experimentID, versionID ulid.ULID) string {
	return experimentID.String() + ":" + versionID.String()
}

//=============================================================================
// Deterministic Naming Helpers
//=============================================================================

// uniqueMetricSlug creates deterministic metric slugs scoped by task.
func (t *TranslatorV1V2) uniqueMetricSlug(taskID ulid.ULID, base string) string {
	if _, ok := t.metricID[taskID]; !ok {
		t.metricID[taskID] = make(map[string]int)
	}
	next := t.metricID[taskID][base]
	t.metricID[taskID][base] = next + 1
	if next == 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, next+1)
}

//=============================================================================
// Base Model / SQL Field Conversion Helpers
//=============================================================================

// v2Base converts v1 base model timestamps and ID into v2 base model fields.
func v2Base(src v1models.BaseModel) tidal.BaseModel {
	return tidal.BaseModel{
		ID:       src.ID,
		Created:  fields.Time(src.Created),
		Modified: fields.Time(src.Modified),
	}
}

// toNullString maps non-empty strings to valid sql.NullString.
func toNullString(s string) sql.NullString {
	s = strings.TrimSpace(s)
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// nullTimeToTimestamp maps sql.NullTime to fields.Timestamp.
func nullTimeToTimestamp(v sql.NullTime) fields.Timestamp {
	if !v.Valid {
		return fields.Timestamp{}
	}
	return fields.Time(v.Time)
}

// toNullJSONB maps v1 JSONB bytes into v2 nullable JSONB.
func toNullJSONB(src []byte) fields.NullJSONB {
	dst := bytes.TrimSpace(src)
	if len(dst) == 0 || bytes.Equal(dst, []byte("null")) {
		return fields.NullJSONB{}
	}
	return fields.NullJSONB{
		JSONB: append(fields.JSONB(nil), dst...),
		Valid: true,
	}
}

// mapCapabilities converts v1 integration capabilities into v2 capability shape.
func mapCapabilities(src *v1models.Capabilities) *v2models.Capabilities {
	if src == nil {
		return nil
	}
	out := &v2models.Capabilities{
		Completions:  toNullJSONB(src.Completions),
		Experimental: toNullJSONB(src.Experimental),
		Logging:      toNullJSONB(src.Logging),
	}
	if src.Prompts != nil {
		out.Prompts = &v2models.PromptCapability{
			ListChanged: src.Prompts.ListChanged,
		}
	}
	if src.Resources != nil {
		out.Resources = &v2models.ResourceCapability{
			ListChanged: src.Resources.ListChanged,
			Subscribe:   src.Resources.Subscribe,
		}
	}
	if src.Tools != nil {
		out.Tools = &v2models.ToolCapability{
			ListChanged: src.Tools.ListChanged,
		}
	}
	return out
}
