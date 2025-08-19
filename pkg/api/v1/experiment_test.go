package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func TestExperimentCreate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		// Should return nil for a valid experiment
	})

	t.Run("NoIDOnCreate", func(t *testing.T) {
		// Should return an error if ID is set on create
	})

	t.Run("InvalidStatus", func(t *testing.T) {
		// Status should be draft or ready on creation
	})

	t.Run("MissingName", func(t *testing.T) {
		// Should return an error if the name is missing
	})
}

func TestExperimentUpdate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		// Should return nil for a valid update
		existing := &models.Experiment{
			Name:  "Existing Experiment",
			LLMID: ulid.Make(),
			PromptTemplate: models.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo,
				},
			},
			ModelParams: map[string]any{"max_tokens": 1000},
			Status:      enum.ExperimentStatusDraft,
		}

		req := &api.Experiment{
			Name:  "Updated Experiment",
			LLMID: ulid.Make(),
			PromptTemplate: api.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem.String(),
					Content: "You are a very helpful assistant.",
					Type:    enum.TemplateFormatGo.String(),
				},
			},
			ModelParams: map[string]any{"max_tokens": 1500},
			Status:      enum.ExperimentStatusReady,
		}
		require.NoError(t, req.Update(existing), "should validate experiment update without error")
		require.Equal(t, "Updated Experiment", existing.Name, "should update the name")
		require.Equal(t, req.LLMID, existing.LLMID, "should update the LLM ID")
		require.Equal(t, req.PromptTemplate[0].Content, existing.PromptTemplate[0].Content, "should update the prompt template content")
		require.Equal(t, models.ModelParameters{"max_tokens": 1500}, existing.ModelParams, "should update the model params")
		require.Equal(t, enum.ExperimentStatusReady, existing.Status, "should update the status")
	})

	t.Run("UpdateName", func(t *testing.T) {
		// Should be able to update the name for ready experiments
		existing := &models.Experiment{
			Name:  "Existing Experiment",
			LLMID: ulid.Make(),
			PromptTemplate: models.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo,
				},
			},
			Status: enum.ExperimentStatusReady,
		}
		req := &api.Experiment{
			Name:  "Updated Experiment",
			LLMID: existing.LLMID,
			PromptTemplate: api.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem.String(),
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo.String(),
				},
			},
			Status: enum.ExperimentStatusReady,
		}
		require.NoError(t, req.Update(existing), "should validate name update without error")
		require.Equal(t, "Updated Experiment", existing.Name, "should update the name")
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		// Should be able to update the status to ready
		existing := &models.Experiment{
			Name:  "Existing Experiment",
			LLMID: ulid.Make(),
			PromptTemplate: models.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo,
				},
			},
			Status: enum.ExperimentStatusDraft,
		}
		req := &api.Experiment{
			Name:  "Updated Experiment",
			LLMID: existing.LLMID,
			PromptTemplate: api.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem.String(),
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo.String(),
				},
			},
			Status: enum.ExperimentStatusReady,
		}
		require.NoError(t, req.Update(existing), "should validate status update without error")
		require.Equal(t, enum.ExperimentStatusReady, existing.Status, "should update the status to ready")
	})

	t.Run("MissingName", func(t *testing.T) {
		// Should return an error if the name is missing
		existing := &models.Experiment{
			Name:   "Existing Experiment",
			LLMID:  ulid.Make(),
			Status: enum.ExperimentStatusDraft,
		}
		req := &api.Experiment{
			LLMID:  existing.LLMID,
			Status: enum.ExperimentStatusDraft,
		}
		err := req.Update(existing)
		require.Error(t, err, "should return an error for missing name")
	})

	t.Run("NoLLM", func(t *testing.T) {
		// Experiment update must have an associated LLM
		existing := &models.Experiment{
			Name:   "Existing Experiment",
			Status: enum.ExperimentStatusDraft,
		}
		req := &api.Experiment{
			Name:   "Updated Experiment",
			Status: enum.ExperimentStatusDraft,
		}
		err := req.Update(existing)
		require.Error(t, err, "should return an error for missing LLM ID")
	})

	t.Run("NoPromptTemplate", func(t *testing.T) {
		// Experiment update must have a prompt template for ready status
		existing := &models.Experiment{
			Name:   "Existing Experiment",
			LLMID:  ulid.Make(),
			Status: enum.ExperimentStatusDraft,
		}
		req := &api.Experiment{
			Name:   "Updated Experiment",
			LLMID:  existing.LLMID,
			Status: enum.ExperimentStatusReady,
		}
		err := req.Update(existing)
		require.Error(t, err, "should return an error for missing prompt template")
	})

	t.Run("DraftMode", func(t *testing.T) {
		// Can only change LLM in draft mode
		existing := &models.Experiment{
			Name:  "Existing Experiment",
			LLMID: ulid.Make(),
			PromptTemplate: models.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo,
				},
			},
			ModelParams: map[string]any{"max_tokens": 1000},
			Status:      enum.ExperimentStatusReady,
		}
		req := &api.Experiment{
			Name:  "Updated Experiment",
			LLMID: ulid.Make(),
			PromptTemplate: api.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem.String(),
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo.String(),
				},
			},
			ModelParams: map[string]any{"max_tokens": 1000},
			Status:      enum.ExperimentStatusReady,
		}
		err := req.Update(existing)
		require.Error(t, err, "should return an error for changing LLM in non-draft status")

		// Can only change prompt template in draft mode
		req.LLMID = existing.LLMID
		req.PromptTemplate[0].Content = "You are a very helpful assistant."
		err = req.Update(existing)
		require.Error(t, err, "should return an error for changing prompt template in non-draft status")

		// Can only change model params in draft mode
		req.PromptTemplate[0].Content = "You are a helpful assistant."
		req.ModelParams = map[string]any{"max_tokens": 1500}
		err = req.Update(existing)
		require.Error(t, err, "should return an error for changing model params in non-draft status")
	})

	t.Run("InvalidStateTransition", func(t *testing.T) {
		// Cannot change from anything to draft
		existing := &models.Experiment{
			Name:  "Existing Experiment",
			LLMID: ulid.Make(),
			PromptTemplate: models.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo,
				},
			},
			Status: enum.ExperimentStatusReady,
		}
		req := &api.Experiment{
			Name:  "Updated Experiment",
			LLMID: existing.LLMID,
			PromptTemplate: api.PromptTemplate{
				{
					Role:    enum.RoleTypeSystem.String(),
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatGo.String(),
				},
			},
			Status: enum.ExperimentStatusDraft,
		}
		err := req.Update(existing)
		require.Error(t, err, "should return an error for invalid state transition to draft")

		// Cannot change from active to ready
		existing.Status = enum.ExperimentStatusActive
		req.Status = enum.ExperimentStatusReady
		err = req.Update(existing)
		require.Error(t, err, "should return an error for invalid state transition from active to ready")

		// Cannot change from archived to ready
		existing.Status = enum.ExperimentStatusArchived
		req.Status = enum.ExperimentStatusReady
		err = req.Update(existing)
		require.Error(t, err, "should return an error for invalid state transition from archived to ready")

		// Cannot change from ready to active
		existing.Status = enum.ExperimentStatusReady
		req.Status = enum.ExperimentStatusActive
		err = req.Update(existing)
		require.Error(t, err, "should return an error for invalid state transition from ready to active")

		// Invalid status
		existing.Status = enum.ExperimentStatusDraft
		req.Status = enum.ExperimentStatusUnknown
		err = req.Update(existing)
		require.Error(t, err, "should return an error for invalid status")
	})
}
